package middleware_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/middleware"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestAuthenticate(t *testing.T) {
	tests := []struct {
		name           string
		authHeader     string
		mockSetup      func(*mocks.MockTokenService)
		expectedStatus int
	}{
		{
			name:       "success",
			authHeader: "Bearer valid-token",
			mockSetup: func(m *mocks.MockTokenService) {
				m.EXPECT().Validate("valid-token").Return(&domain.Claims{UserID: "1"}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing header",
			authHeader:     "",
			mockSetup:      func(m *mocks.MockTokenService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "malformed header",
			authHeader:     "Basic 123",
			mockSetup:      func(m *mocks.MockTokenService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid token",
			authHeader: "Bearer bad-token",
			mockSetup: func(m *mocks.MockTokenService) {
				m.EXPECT().Validate("bad-token").Return(nil, domain.ErrUnauthorized).Once()
			},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenSvc := mocks.NewMockTokenService(t)
			tt.mockSetup(tokenSvc)

			mw := middleware.Authenticate(tokenSvc)
			handler := mw(okHandler)

			req := httptest.NewRequest("GET", "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name           string
		allowedRoles   []domain.Role
		userClaims     *domain.Claims
		expectedStatus int
	}{
		{
			name:           "admin accessing admin route",
			allowedRoles:   []domain.Role{domain.RoleAdmin},
			userClaims:     &domain.Claims{Role: domain.RoleAdmin},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "viewer accessing admin route",
			allowedRoles:   []domain.Role{domain.RoleAdmin},
			userClaims:     &domain.Claims{Role: domain.RoleViewer},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "viewer accessing mixed route",
			allowedRoles:   []domain.Role{domain.RoleAdmin, domain.RoleViewer},
			userClaims:     &domain.Claims{Role: domain.RoleViewer},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "no claims in context",
			allowedRoles:   []domain.Role{domain.RoleAdmin},
			userClaims:     nil,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mw := middleware.RequireRole(tt.allowedRoles...)
			handler := mw(okHandler)

			req := httptest.NewRequest("GET", "/", nil)
			if tt.userClaims != nil {
				ctx := domain.ContextWithClaims(req.Context(), tt.userClaims)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestTenantGuard(t *testing.T) {
	tests := []struct {
		name           string
		urlTenantID    string
		userClaims     *domain.Claims
		expectedStatus int
	}{
		{
			name:           "matching tenant",
			urlTenantID:    "tenant-1",
			userClaims:     &domain.Claims{TenantID: "tenant-1"},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "wrong tenant",
			urlTenantID:    "tenant-2",
			userClaims:     &domain.Claims{TenantID: "tenant-1"},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "no claims",
			urlTenantID:    "tenant-1",
			userClaims:     nil,
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := middleware.TenantGuard(okHandler)

			req := httptest.NewRequest("GET", "/tenants/"+tt.urlTenantID, nil)

			// add tenant param
			chiCtx := chi.NewRouteContext()
			chiCtx.URLParams.Add("tenantId", tt.urlTenantID)
			ctx := context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx)

			// add Domain Claims
			if tt.userClaims != nil {
				ctx = domain.ContextWithClaims(ctx, tt.userClaims)
			}
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestRequestLogger(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	mw := middleware.RequestLogger(logger)

	// Test successful request logging
	handler := mw(okHandler)
	req := httptest.NewRequest("GET", "/test-log", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)

	// Test error status code capturing
	errHandler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	req2 := httptest.NewRequest("GET", "/test-err", nil)
	rr2 := httptest.NewRecorder()

	errHandler.ServeHTTP(rr2, req2)
	assert.Equal(t, http.StatusBadRequest, rr2.Code)
}

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
})

package router_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gharsallahmoez/multi-tenant-api/internal/auth"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/gharsallahmoez/multi-tenant-api/internal/router"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestRouter_PublicRoutes(t *testing.T) {
	r := setupTestRouter(t)
	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{
			name:           "health check",
			method:         http.MethodGet,
			path:           "/health",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "login route exists (fails with 400 due to no body)",
			method:         http.MethodPost,
			path:           "/auth/login",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown route",
			method:         http.MethodGet,
			path:           "/unknown-garbage-path",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()

			r.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestRouter_ProtectedRoutes(t *testing.T) {
	r := setupTestRouter(t)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{
			name:           "list projects - unauthenticated",
			method:         http.MethodGet,
			path:           "/tenants/tenant1/projects",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "get project - unauthenticated",
			method:         http.MethodGet,
			path:           "/tenants/tenant1/projects/p1",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "create project - unauthenticated",
			method:         http.MethodPost,
			path:           "/tenants/tenant1/projects",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "delete project - unauthenticated",
			method:         http.MethodDelete,
			path:           "/tenants/tenant1/projects/p1",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// send requests without an Authorization header
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()

			r.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func setupTestRouter(t *testing.T) http.Handler {
	// Initialize dependencies
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	jwtSvc := auth.NewJWTService("secret", 1)

	mockUserRepo := mocks.NewMockUserRepository(t)
	mockProjectRepo := mocks.NewMockProjectRepository(t)
	authSvc := service.NewAuthService(mockUserRepo, jwtSvc, logger)
	projectSvc := service.NewProjectService(mockProjectRepo, logger)

	return router.New(authSvc, projectSvc, jwtSvc, logger)
}

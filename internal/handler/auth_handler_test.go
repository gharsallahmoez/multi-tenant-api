package handler_test

import (
	"bytes"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gharsallahmoez/multi-tenant-api/internal/auth"
	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/handler"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthHandler_Login(t *testing.T) {
	jwtSvc := auth.NewJWTService("secret", 1)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	mockUser := &domain.User{
		ID:       "u-1",
		Email:    "test@example.com",
		Password: string(hashedPassword),
		TenantID: "t-1",
		Role:     domain.RoleAdmin,
	}

	tests := []struct {
		name           string
		reqBody        handler.LoginRequest
		mockSetup      func(*mocks.MockUserRepository)
		expectedStatus int
	}{
		{
			name: "success",
			reqBody: handler.LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(m *mocks.MockUserRepository) {
				m.EXPECT().
					FindByEmail(mock.Anything, "test@example.com").
					Return(mockUser, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "invalid credentials - wrong password",
			reqBody: handler.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			mockSetup: func(m *mocks.MockUserRepository) {
				m.EXPECT().
					FindByEmail(mock.Anything, "test@example.com").
					Return(mockUser, nil).
					Once()
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "missing fields",
			reqBody: handler.LoginRequest{
				Email: "",
			},
			mockSetup:      func(m *mocks.MockUserRepository) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := mocks.NewMockUserRepository(t)
			tt.mockSetup(mockUserRepo)

			authSvc := service.NewAuthService(mockUserRepo, jwtSvc, logger)
			h := handler.NewAuthHandler(authSvc)

			body, _ := json.Marshal(tt.reqBody)
			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rr := httptest.NewRecorder()

			h.Login(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

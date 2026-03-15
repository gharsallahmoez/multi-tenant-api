package service_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthService_Login(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correct_password"), bcrypt.DefaultCost)
	mockUser := &domain.User{
		ID:       "u-1",
		Email:    "test@example.com",
		Password: string(hashedPassword),
		TenantID: "t-1",
		Role:     domain.RoleAdmin,
	}

	tests := []struct {
		name          string
		email         string
		password      string
		mockSetup     func(*mocks.MockUserRepository, *mocks.MockTokenService)
		expectedToken string
		expectedError error
	}{
		{
			name:     "success",
			email:    "test@example.com",
			password: "correct_password",
			mockSetup: func(userRepo *mocks.MockUserRepository, tokenSvc *mocks.MockTokenService) {
				userRepo.EXPECT().FindByEmail(mock.Anything, "test@example.com").Return(mockUser, nil).Once()
				tokenSvc.EXPECT().Generate(domain.Claims{
					UserID:   "u-1",
					TenantID: "t-1",
					Role:     domain.RoleAdmin,
				}).Return("valid.jwt.token", nil).Once()
			},
			expectedToken: "valid.jwt.token",
			expectedError: nil,
		},
		{
			name:     "user not found",
			email:    "unknown@example.com",
			password: "any_password",
			mockSetup: func(userRepo *mocks.MockUserRepository, tokenSvc *mocks.MockTokenService) {
				userRepo.EXPECT().FindByEmail(mock.Anything, "unknown@example.com").Return(nil, domain.ErrNotFound).Once()
			},
			expectedToken: "",
			expectedError: domain.ErrInvalidCredentials,
		},
		{
			name:     "wrong password",
			email:    "test@example.com",
			password: "wrong_password",
			mockSetup: func(userRepo *mocks.MockUserRepository, tokenSvc *mocks.MockTokenService) {
				// bcrypt.CompareHashAndPassword fails naturally — no mock needed
				userRepo.EXPECT().FindByEmail(mock.Anything, "test@example.com").Return(mockUser, nil).Once()
			},
			expectedToken: "",
			expectedError: domain.ErrInvalidCredentials,
		},
		{
			name:     "token generation fails",
			email:    "test@example.com",
			password: "correct_password",
			mockSetup: func(userRepo *mocks.MockUserRepository, tokenSvc *mocks.MockTokenService) {
				userRepo.EXPECT().FindByEmail(mock.Anything, "test@example.com").Return(mockUser, nil).Once()
				tokenSvc.EXPECT().Generate(mock.AnythingOfType("domain.Claims")).Return("", errors.New("signing error")).Once()
			},
			expectedToken: "",
			expectedError: errors.New("signing error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := mocks.NewMockUserRepository(t)
			tokenSvc := mocks.NewMockTokenService(t)

			tt.mockSetup(userRepo, tokenSvc)

			authSvc := service.NewAuthService(userRepo, tokenSvc, logger)
			token, err := authSvc.Login(context.Background(), tt.email, tt.password)

			if tt.expectedError != nil {
				if errors.Is(tt.expectedError, domain.ErrInvalidCredentials) {
					assert.ErrorIs(t, err, tt.expectedError)
				} else {
					assert.ErrorContains(t, err, tt.expectedError.Error())
				}
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedToken, token)
			}
		})
	}
}

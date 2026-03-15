package service

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"log/slog"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

type AuthService struct {
	users    domain.UserRepository
	tokenSvc domain.TokenService
	log      *slog.Logger
}

func NewAuthService(
	users domain.UserRepository,
	tokenSvc domain.TokenService,
	log *slog.Logger,
) *AuthService {
	return &AuthService{users: users, tokenSvc: tokenSvc, log: log}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		s.log.Warn("login failed: user not found", "email", email)
		return "", domain.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		s.log.Warn("login failed: wrong password", "email", email)
		return "", domain.ErrInvalidCredentials
	}

	token, err := s.tokenSvc.Generate(domain.Claims{
		UserID:   user.ID,
		TenantID: user.TenantID,
		Role:     user.Role,
	})
	if err != nil {
		s.log.Error("failed to generate token", "error", err)
		return "", err
	}

	s.log.Info("user logged in", "user_id", user.ID, "tenant_id", user.TenantID)
	return token, nil
}

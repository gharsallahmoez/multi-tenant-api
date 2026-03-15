package auth

import (
	"fmt"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secret      []byte
	expiryHours int
}

func NewJWTService(secret string, expiryHours int) *JWTService {
	return &JWTService{secret: []byte(secret), expiryHours: expiryHours}
}

type customClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (s *JWTService) Generate(claims domain.Claims) (string, error) {
	if !claims.Role.IsValid() {
		return "", fmt.Errorf("invalid role: %s", claims.Role)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, customClaims{
		UserID:   claims.UserID,
		TenantID: claims.TenantID,
		Role:     string(claims.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.expiryHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	return token.SignedString(s.secret)
}

func (s *JWTService) Validate(tokenStr string) (*domain.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &customClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, domain.ErrUnauthorized
	}

	c, ok := token.Claims.(*customClaims)
	if !ok || !token.Valid {
		return nil, domain.ErrUnauthorized
	}

	role := domain.Role(c.Role)
	if !role.IsValid() {
		return nil, domain.ErrUnauthorized
	}

	return &domain.Claims{
		UserID:   c.UserID,
		TenantID: c.TenantID,
		Role:     role,
	}, nil
}

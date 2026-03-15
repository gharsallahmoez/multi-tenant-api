package auth

import (
	"testing"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewJWTService(t *testing.T) {
	svc := NewJWTService("secret", 24)
	assert.NotNil(t, svc)
	assert.Equal(t, []byte("secret"), svc.secret)
	assert.Equal(t, 24, svc.expiryHours)
}

func TestJWTService_GenerateAndValidate(t *testing.T) {
	svc := NewJWTService("test-secret", 1)

	expectedClaims := domain.Claims{
		UserID:   "u-123",
		TenantID: "t-456",
		Role:     domain.RoleAdmin,
	}

	token, err := svc.Generate(expectedClaims)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	parsedClaims, err := svc.Validate(token)
	require.NoError(t, err)
	require.NotNil(t, parsedClaims)

	assert.Equal(t, expectedClaims.UserID, parsedClaims.UserID)
	assert.Equal(t, expectedClaims.TenantID, parsedClaims.TenantID)
	assert.Equal(t, expectedClaims.Role, parsedClaims.Role)
}

func TestJWTService_Generate_InvalidRole(t *testing.T) {
	svc := NewJWTService("test-secret", 1)

	claims := domain.Claims{
		UserID:   "u-123",
		TenantID: "t-456",
		Role:     "invalid-role",
	}

	token, err := svc.Generate(claims)
	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Contains(t, err.Error(), "invalid role")
}

func TestJWTService_Validate_Errors(t *testing.T) {
	validSvc := NewJWTService("test-secret", 1)
	validClaims := domain.Claims{
		UserID:   "u-1",
		TenantID: "t-1",
		Role:     domain.RoleViewer,
	}

	// generate a token with a different secret
	wrongSecretSvc := NewJWTService("wrong-secret", 1)
	wrongSecretToken, _ := wrongSecretSvc.Generate(validClaims)

	// generate an expired token
	expiredSvc := NewJWTService("test-secret", -1)
	expiredToken, _ := expiredSvc.Generate(validClaims)

	// generate a token with an invalid role
	invalidRoleToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, customClaims{
		UserID:   "u-1",
		TenantID: "t-1",
		Role:     "hacker",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}).SignedString([]byte("test-secret"))

	tests := []struct {
		name        string
		tokenString string
	}{
		{
			name:        "malformed token",
			tokenString: "not.a.valid.jwt",
		},
		{
			name:        "empty token",
			tokenString: "",
		},
		{
			name:        "wrong signature",
			tokenString: wrongSecretToken,
		},
		{
			name:        "expired token",
			tokenString: expiredToken,
		},
		{
			name:        "invalid role in token",
			tokenString: invalidRoleToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := validSvc.Validate(tt.tokenString)
			assert.Error(t, err)
			assert.Nil(t, claims)
			assert.ErrorIs(t, err, domain.ErrUnauthorized)
		})
	}
}

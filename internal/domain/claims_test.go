package domain_test

import (
	"context"
	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextWithClaimsAndFromContext(t *testing.T) {
	tests := []struct {
		name        string
		setupCtx    func() context.Context
		expectNil   bool
		expectedVal *domain.Claims
	}{
		{
			name: "valid claims in context",
			setupCtx: func() context.Context {
				claims := &domain.Claims{
					UserID:   "u-1",
					TenantID: "t-1",
					Role:     domain.RoleAdmin,
				}
				return domain.ContextWithClaims(context.Background(), claims)
			},
			expectNil: false,
			expectedVal: &domain.Claims{
				UserID:   "u-1",
				TenantID: "t-1",
				Role:     domain.RoleAdmin,
			},
		},
		{
			name: "empty context",
			setupCtx: func() context.Context {
				return context.Background()
			},
			expectNil:   true,
			expectedVal: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.setupCtx()
			actual := domain.ClaimsFromContext(ctx)

			if tt.expectNil {
				assert.Nil(t, actual)
			} else {
				assert.NotNil(t, actual)
				assert.Equal(t, tt.expectedVal, actual)
			}
		})
	}
}

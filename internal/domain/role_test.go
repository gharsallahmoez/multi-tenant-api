package domain_test

import (
	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRole_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		role     domain.Role
		expected bool
	}{
		{
			name:     "valid admin",
			role:     domain.RoleAdmin,
			expected: true,
		},
		{
			name:     "valid viewer",
			role:     domain.RoleViewer,
			expected: true,
		},
		{
			name:     "invalid role editor",
			role:     domain.Role("editor"),
			expected: false,
		},
		{
			name:     "invalid empty string",
			role:     domain.Role(""),
			expected: false,
		},
		{
			name:     "invalid case sensitive",
			role:     domain.Role("Admin"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.role.IsValid())
		})
	}
}

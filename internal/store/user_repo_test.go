package store_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_FindByEmail(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := store.NewUserRepository(db)
	ctx := context.Background()
	query := "SELECT id, email, password, tenant_id, role FROM users WHERE email = ?"

	tests := []struct {
		name          string
		email         string
		mockSetup     func()
		expectedError error
		expectedID    string
	}{
		{
			name:  "success",
			email: "admin@tenant1.com",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "email", "password", "tenant_id", "role"}).
					AddRow("u-1", "admin@tenant1.com", "hashed_pw", "t-1", "admin")
				mock.ExpectQuery(query).WithArgs("admin@tenant1.com").WillReturnRows(rows)
			},
			expectedError: nil,
			expectedID:    "u-1",
		},
		{
			name:  "not found",
			email: "unknown@tenant1.com",
			mockSetup: func() {
				mock.ExpectQuery(query).WithArgs("unknown@tenant1.com").WillReturnError(sql.ErrNoRows)
			},
			expectedError: domain.ErrNotFound,
			expectedID:    "",
		},
		{
			name:  "invalid role",
			email: "bad@tenant1.com",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "email", "password", "tenant_id", "role"}).
					AddRow("u-99", "bad@tenant1.com", "hashed_pw", "t-1", "test")
				mock.ExpectQuery(query).WithArgs("bad@tenant1.com").WillReturnRows(rows)
			},
			expectedError: nil,
			expectedID:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			user, err := repo.FindByEmail(ctx, tt.email)

			if tt.name == "invalid role" {
				assert.ErrorContains(t, err, "has invalid role: test")
				assert.Nil(t, user)
			} else if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, user.ID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

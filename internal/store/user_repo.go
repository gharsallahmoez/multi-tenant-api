package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	var role string

	err := r.db.QueryRowContext(ctx,
		"SELECT id, email, password, tenant_id, role FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Email, &u.Password, &u.TenantID, &role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	u.Role = domain.Role(role)
	if !u.Role.IsValid() {
		return nil, fmt.Errorf("user %s has invalid role: %s", u.Email, role)
	}

	return &u, nil
}

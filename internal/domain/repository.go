package domain

import "context"

// UserRepository represents an interface for interacting with the user repository.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
}

// ProjectRepository represents an interface for interacting with the project repository.
type ProjectRepository interface {
	Create(ctx context.Context, project Project) (*Project, error)
	GetByID(ctx context.Context, tenantID string, id string) (*Project, error)
	List(ctx context.Context, tenantID string) ([]Project, error)
	Delete(ctx context.Context, tenantID string, id string) error
}

// TokenService represents an interface for interacting with the token service.
type TokenService interface {
	Generate(claims Claims) (string, error)
	Validate(token string) (*Claims, error)
}

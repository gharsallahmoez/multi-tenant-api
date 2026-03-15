package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// Create inserts a new project.
func (r *ProjectRepository) Create(ctx context.Context, project domain.Project) (*domain.Project, error) {
	if err := requireTenantID(project.TenantID); err != nil {
		return nil, err
	}

	_, err := r.db.ExecContext(ctx,
		"INSERT INTO projects (id, name, tenant_id, created_at) VALUES (?, ?, ?, ?)",
		project.ID, project.Name, project.TenantID, project.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// Delete removes a project.
func (r *ProjectRepository) Delete(ctx context.Context, tenantID, id string) error {
	if err := requireTenantID(tenantID); err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx,
		"DELETE FROM projects WHERE id = ? AND tenant_id = ?",
		id, tenantID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// List returns all projects for a specific tenant.
func (r *ProjectRepository) List(ctx context.Context, tenantID string) ([]domain.Project, error) {
	if err := requireTenantID(tenantID); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx,
		"SELECT id, name, tenant_id, created_at FROM projects WHERE tenant_id = ? ORDER BY created_at DESC",
		tenantID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var projects []domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.TenantID, &p.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	if projects == nil {
		projects = []domain.Project{}
	}
	return projects, rows.Err()
}

// GetByID returns a single project.
func (r *ProjectRepository) GetByID(ctx context.Context, tenantID, id string) (*domain.Project, error) {
	if err := requireTenantID(tenantID); err != nil {
		return nil, err
	}

	var p domain.Project
	err := r.db.QueryRowContext(ctx,
		"SELECT id, name, tenant_id, created_at FROM projects WHERE id = ? AND tenant_id = ?",
		id, tenantID,
	).Scan(&p.ID, &p.Name, &p.TenantID, &p.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// requireTenantID validates that tenantID is not empty.
func requireTenantID(tenantID string) error {
	if tenantID == "" {
		return domain.ErrMissingTenantID
	}
	return nil
}

package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/google/uuid"
)

type ProjectService struct {
	repo domain.ProjectRepository
	log  *slog.Logger
}

func NewProjectService(repo domain.ProjectRepository, log *slog.Logger) *ProjectService {
	return &ProjectService{repo: repo, log: log}
}

func (s *ProjectService) List(ctx context.Context, tenantID string) ([]domain.Project, error) {
	s.log.Debug("listing projects", "tenant_id", tenantID)
	return s.repo.List(ctx, tenantID)
}

func (s *ProjectService) GetByID(ctx context.Context, tenantID, id string) (*domain.Project, error) {
	s.log.Debug("getting project", "tenant_id", tenantID, "project_id", id)
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *ProjectService) Create(ctx context.Context, tenantID, name string) (*domain.Project, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 {
		return nil, domain.ErrValidation
	}

	if tenantID == "" {
		return nil, domain.ErrMissingTenantID
	}

	project := domain.Project{
		ID:        uuid.New().String(),
		Name:      name,
		TenantID:  tenantID,
		CreatedAt: time.Now().UTC(),
	}

	created, err := s.repo.Create(ctx, project)
	if err != nil {
		s.log.Error("failed to create project", "tenant_id", tenantID, "error", err)
		return nil, err
	}

	s.log.Info("project created", "project_id", created.ID, "tenant_id", tenantID)
	return created, nil
}

func (s *ProjectService) Delete(ctx context.Context, tenantID, id string) error {
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		s.log.Error("failed to delete project", "tenant_id", tenantID, "project_id", id, "error", err)
		return err
	}

	s.log.Info("project deleted", "project_id", id, "tenant_id", tenantID)
	return nil
}

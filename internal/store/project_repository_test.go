package store_test

import (
	"context"
	"database/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"testing"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := store.NewProjectRepository(db)
	ctx := context.Background()
	query := "INSERT INTO projects (id, name, tenant_id, created_at) VALUES (?, ?, ?, ?)"
	now := time.Now()

	project := domain.Project{
		ID:        "p-1",
		Name:      "Test",
		TenantID:  "t-1",
		CreatedAt: now,
	}

	tests := []struct {
		name          string
		project       domain.Project
		mockSetup     func()
		expectedError error
	}{
		{
			name:    "success",
			project: project,
			mockSetup: func() {
				mock.ExpectExec(query).
					WithArgs(project.ID, project.Name, project.TenantID, project.CreatedAt).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectedError: nil,
		},
		{
			name:          "missing tenant id",
			project:       domain.Project{ID: "p-1", TenantID: ""},
			mockSetup:     func() {},
			expectedError: domain.ErrMissingTenantID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			res, err := repo.Create(ctx, tt.project)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.project.ID, res.ID)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestProjectRepository_Delete(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := store.NewProjectRepository(db)
	ctx := context.Background()
	query := "DELETE FROM projects WHERE id = ? AND tenant_id = ?"

	tests := []struct {
		name          string
		tenantID      string
		id            string
		mockSetup     func()
		expectedError error
	}{
		{
			name:     "success",
			tenantID: "t-1",
			id:       "p-1",
			mockSetup: func() {
				mock.ExpectExec(query).WithArgs("p-1", "t-1").WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: nil,
		},
		{
			name:          "missing tenant id",
			tenantID:      "",
			id:            "p-1",
			mockSetup:     func() {},
			expectedError: domain.ErrMissingTenantID,
		},
		{
			name:     "not found",
			tenantID: "t-1",
			id:       "p-99",
			mockSetup: func() {
				mock.ExpectExec(query).WithArgs("p-99", "t-1").WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedError: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			err := repo.Delete(ctx, tt.tenantID, tt.id)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestProjectRepository_List(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := store.NewProjectRepository(db)
	ctx := context.Background()
	query := "SELECT id, name, tenant_id, created_at FROM projects WHERE tenant_id = ? ORDER BY created_at DESC"
	now := time.Now()

	tests := []struct {
		name          string
		tenantID      string
		mockSetup     func()
		expectedError error
		expectedCount int
	}{
		{
			name:     "success",
			tenantID: "t-1",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "name", "tenant_id", "created_at"}).
					AddRow("p-1", "Proj 1", "t-1", now).
					AddRow("p-2", "Proj 2", "t-1", now)
				mock.ExpectQuery(query).WithArgs("t-1").WillReturnRows(rows)
			},
			expectedError: nil,
			expectedCount: 2,
		},
		{
			name:          "missing tenant id",
			tenantID:      "",
			mockSetup:     func() {},
			expectedError: domain.ErrMissingTenantID,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			projects, err := repo.List(ctx, tt.tenantID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Len(t, projects, tt.expectedCount)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestProjectRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := store.NewProjectRepository(db)
	ctx := context.Background()
	query := "SELECT id, name, tenant_id, created_at FROM projects WHERE id = ? AND tenant_id = ?"
	now := time.Now()

	tests := []struct {
		name          string
		tenantID      string
		id            string
		mockSetup     func()
		expectedError error
	}{
		{
			name:     "success",
			tenantID: "t-1",
			id:       "p-1",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "name", "tenant_id", "created_at"}).
					AddRow("p-1", "Proj 1", "t-1", now)
				mock.ExpectQuery(query).WithArgs("p-1", "t-1").WillReturnRows(rows)
			},
			expectedError: nil,
		},
		{
			name:          "missing tenant id",
			tenantID:      "",
			id:            "p-1",
			mockSetup:     func() {},
			expectedError: domain.ErrMissingTenantID,
		},
		{
			name:     "not found",
			tenantID: "t-1",
			id:       "p-99",
			mockSetup: func() {
				mock.ExpectQuery(query).WithArgs("p-99", "t-1").WillReturnError(sql.ErrNoRows)
			},
			expectedError: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			p, err := repo.GetByID(ctx, tt.tenantID, tt.id)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, p)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.id, p.ID)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

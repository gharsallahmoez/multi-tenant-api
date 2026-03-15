package service_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProjectService_GetByID(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	expectedProject := &domain.Project{ID: "p-1", Name: "Test Proj", TenantID: "t-1"}

	tests := []struct {
		name          string
		tenantID      string
		projectID     string
		mockSetup     func(*mocks.MockProjectRepository)
		expectedError error
	}{
		{
			name:      "success",
			tenantID:  "t-1",
			projectID: "p-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().GetByID(mock.Anything, "t-1", "p-1").Return(expectedProject, nil).Once()
			},
			expectedError: nil,
		},
		{
			name:      "not found",
			tenantID:  "t-1",
			projectID: "p-99",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().GetByID(mock.Anything, "t-1", "p-99").Return(nil, domain.ErrNotFound).Once()
			},
			expectedError: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(repo)

			svc := service.NewProjectService(repo, logger)
			result, err := svc.GetByID(context.Background(), tt.tenantID, tt.projectID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, expectedProject.ID, result.ID)
			}
		})
	}
}

func TestProjectService_List(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	expectedProjects := []domain.Project{
		{ID: "p-1", Name: "Proj 1", TenantID: "t-1"},
	}

	tests := []struct {
		name          string
		tenantID      string
		mockSetup     func(*mocks.MockProjectRepository)
		expectedCount int
		expectedError error
	}{
		{
			name:     "success",
			tenantID: "t-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().List(mock.Anything, "t-1").Return(expectedProjects, nil).Once()
			},
			expectedCount: 1,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(repo)

			svc := service.NewProjectService(repo, logger)
			result, err := svc.List(context.Background(), tt.tenantID)

			assert.NoError(t, err)
			assert.Len(t, result, tt.expectedCount)
		})
	}
}

func TestProjectService_Create(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name          string
		tenantID      string
		projectName   string
		mockSetup     func(*mocks.MockProjectRepository)
		expectedError error
	}{
		{
			name:        "success",
			tenantID:    "t-1",
			projectName: "New Project",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					Create(mock.Anything, mock.MatchedBy(func(p domain.Project) bool {
						return p.Name == "New Project" && p.TenantID == "t-1" && p.ID != "" && !p.CreatedAt.IsZero()
					})).
					Return(&domain.Project{ID: "new-uuid", Name: "New Project", TenantID: "t-1", CreatedAt: time.Now()}, nil).
					Once()
			},
			expectedError: nil,
		},
		{
			name:          "validation error empty name",
			tenantID:      "t-1",
			projectName:   "",
			mockSetup:     func(m *mocks.MockProjectRepository) {},
			expectedError: domain.ErrValidation,
		},
		{
			name:        "repo failure",
			tenantID:    "t-1",
			projectName: "New Project",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().Create(mock.Anything, mock.AnythingOfType("domain.Project")).Return(nil, errors.New("db error")).Once()
			},
			expectedError: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(repo)

			svc := service.NewProjectService(repo, logger)
			result, err := svc.Create(context.Background(), tt.tenantID, tt.projectName)

			if tt.expectedError != nil {
				if errors.Is(tt.expectedError, domain.ErrValidation) {
					assert.ErrorIs(t, err, tt.expectedError)
				} else {
					assert.ErrorContains(t, err, tt.expectedError.Error())
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.projectName, result.Name)
			}
		})
	}
}

func TestProjectService_Delete(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name          string
		tenantID      string
		projectID     string
		mockSetup     func(*mocks.MockProjectRepository)
		expectedError error
	}{
		{
			name:      "success",
			tenantID:  "t-1",
			projectID: "p-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().Delete(mock.Anything, "t-1", "p-1").Return(nil).Once()
			},
			expectedError: nil,
		},
		{
			name:      "repo failure",
			tenantID:  "t-1",
			projectID: "p-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().Delete(mock.Anything, "t-1", "p-1").Return(domain.ErrNotFound).Once()
			},
			expectedError: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(repo)

			svc := service.NewProjectService(repo, logger)
			err := svc.Delete(context.Background(), tt.tenantID, tt.projectID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

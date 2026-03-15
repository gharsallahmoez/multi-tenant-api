package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/handler"
	"github.com/gharsallahmoez/multi-tenant-api/internal/mocks"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProjectHandler_Get(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	expectedProject := &domain.Project{
		ID:        "p-1",
		Name:      "Test Project",
		TenantID:  "t-1",
		CreatedAt: time.Now(),
	}

	tests := []struct {
		name           string
		tenantID       string
		projectID      string
		mockSetup      func(*mocks.MockProjectRepository)
		expectedStatus int
	}{
		{
			name:      "success",
			tenantID:  "t-1",
			projectID: "p-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					GetByID(mock.Anything, "t-1", "p-1").
					Return(expectedProject, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "not found",
			tenantID:  "t-1",
			projectID: "p-99",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					GetByID(mock.Anything, "t-1", "p-99").
					Return(nil, domain.ErrNotFound).
					Once()
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(mockRepo)

			projectSvc := service.NewProjectService(mockRepo, logger)
			h := handler.NewProjectHandler(projectSvc)

			req := httptest.NewRequest(http.MethodGet, "/tenants/{tenantId}/projects/{id}", nil)
			req = addChiURLParams(req, map[string]string{
				"tenantId": tt.tenantID,
				"id":       tt.projectID,
			})

			rr := httptest.NewRecorder()
			h.Get(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestProjectHandler_Create(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name           string
		tenantID       string
		reqBody        handler.CreateProjectRequest
		mockSetup      func(*mocks.MockProjectRepository)
		expectedStatus int
	}{
		{
			name:     "success",
			tenantID: "t-1",
			reqBody:  handler.CreateProjectRequest{Name: "New Project"},
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					Create(mock.Anything, mock.AnythingOfType("domain.Project")).
					Return(&domain.Project{ID: "p-1", Name: "New Project", TenantID: "t-1"}, nil).
					Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "empty name validation error",
			tenantID:       "t-1",
			reqBody:        handler.CreateProjectRequest{Name: ""},
			mockSetup:      func(m *mocks.MockProjectRepository) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid json body",
			tenantID:       "t-1",
			reqBody:        handler.CreateProjectRequest{},
			mockSetup:      func(m *mocks.MockProjectRepository) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(mockRepo)

			projectSvc := service.NewProjectService(mockRepo, logger)
			h := handler.NewProjectHandler(projectSvc)

			var bodyReader *bytes.Reader
			if tt.name == "invalid json body" {
				bodyReader = bytes.NewReader([]byte(`{bad-json}`))
			} else {
				body, _ := json.Marshal(tt.reqBody)
				bodyReader = bytes.NewReader(body)
			}

			req := httptest.NewRequest(http.MethodPost, "/tenants/{tenantId}/projects", bodyReader)
			req = addChiURLParams(req, map[string]string{"tenantId": tt.tenantID})

			rr := httptest.NewRecorder()
			h.Create(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

func TestProjectHandler_List(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	expectedProjects := []domain.Project{
		{ID: "p-1", Name: "Proj 1", TenantID: "t-1", CreatedAt: time.Now()},
		{ID: "p-2", Name: "Proj 2", TenantID: "t-1", CreatedAt: time.Now()},
	}

	tests := []struct {
		name           string
		tenantID       string
		mockSetup      func(*mocks.MockProjectRepository)
		expectedStatus int
		expectedCount  int
	}{
		{
			name:     "success with projects",
			tenantID: "t-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					List(mock.Anything, "t-1").
					Return(expectedProjects, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:     "success empty list",
			tenantID: "t-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					List(mock.Anything, "t-1").
					Return([]domain.Project{}, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(mockRepo)

			projectSvc := service.NewProjectService(mockRepo, logger)
			h := handler.NewProjectHandler(projectSvc)

			req := httptest.NewRequest(http.MethodGet, "/tenants/{tenantId}/projects", nil)
			req = addChiURLParams(req, map[string]string{"tenantId": tt.tenantID})

			rr := httptest.NewRecorder()
			h.List(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.expectedStatus == http.StatusOK {
				var env map[string]interface{}
				err := json.Unmarshal(rr.Body.Bytes(), &env)
				assert.NoError(t, err)

				data, ok := env["data"].([]interface{})
				assert.True(t, ok)
				assert.Len(t, data, tt.expectedCount)

				if tt.expectedCount > 0 {
					meta, ok := env["meta"].(map[string]interface{})
					assert.True(t, ok)
					assert.Equal(t, float64(tt.expectedCount), meta["total"])
				}
			}
		})
	}
}

func TestProjectHandler_Delete(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	tests := []struct {
		name           string
		tenantID       string
		projectID      string
		mockSetup      func(*mocks.MockProjectRepository)
		expectedStatus int
	}{
		{
			name:      "success",
			tenantID:  "t-1",
			projectID: "p-1",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					Delete(mock.Anything, "t-1", "p-1").
					Return(nil).
					Once()
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name:      "not found",
			tenantID:  "t-1",
			projectID: "p-99",
			mockSetup: func(m *mocks.MockProjectRepository) {
				m.EXPECT().
					Delete(mock.Anything, "t-1", "p-99").
					Return(domain.ErrNotFound).
					Once()
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockProjectRepository(t)
			tt.mockSetup(mockRepo)

			projectSvc := service.NewProjectService(mockRepo, logger)
			h := handler.NewProjectHandler(projectSvc)

			req := httptest.NewRequest(http.MethodDelete, "/tenants/{tenantId}/projects/{id}", nil)
			req = addChiURLParams(req, map[string]string{
				"tenantId": tt.tenantID,
				"id":       tt.projectID,
			})

			rr := httptest.NewRecorder()
			h.Delete(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
		})
	}
}

// addChiURLParams is a helper to inject URL params into Chi context for testing
func addChiURLParams(req *http.Request, params map[string]string) *http.Request {
	chiCtx := chi.NewRouteContext()
	for k, v := range params {
		chiCtx.URLParams.Add(k, v)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))
}

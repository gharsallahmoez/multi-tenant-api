package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/go-chi/chi/v5"
)

type ProjectHandler struct {
	projectSvc *service.ProjectService
}

func NewProjectHandler(projectSvc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc}
}

type CreateProjectRequest struct {
	Name string `json:"name"`
}

// List gets list of projects
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "tenantId")

	projects, err := h.projectSvc.List(r.Context(), tenantID)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	dto := mapProjectsToResponse(projects)
	writeJSON(w, http.StatusOK, Envelope{
		"data": dto,
		"meta": map[string]interface{}{
			"total": len(dto),
		},
	})
}

// Get gets a project
func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "tenantId")
	id := chi.URLParam(r, "id")

	project, err := h.projectSvc.GetByID(r.Context(), tenantID, id)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, Envelope{
		"data": mapProjectToResponse(project),
	})
}

// Create creates a project
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "tenantId")

	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	project, err := h.projectSvc.Create(r.Context(), tenantID, req.Name)
	if err != nil {
		mapDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, Envelope{
		"data": mapProjectToResponse(project),
	})
}

// Delete deletes a project
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "tenantId")
	id := chi.URLParam(r, "id")

	if err := h.projectSvc.Delete(r.Context(), tenantID, id); err != nil {
		mapDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

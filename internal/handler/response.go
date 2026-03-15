package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

// Envelope is a standardized API response structure.
type Envelope map[string]interface{}

// ErrorResponse represents a standardized error payload.
type ErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// ProjectResponse is the DTO sent back to the client.
type ProjectResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// mapProjectToResponse converts a domain.Project to a ProjectResponse DTO.
func mapProjectToResponse(p *domain.Project) ProjectResponse {
	return ProjectResponse{
		ID:        p.ID,
		Name:      p.Name,
		CreatedAt: p.CreatedAt,
	}
}

// mapProjectsToResponse converts a slice of domain.Projects.
func mapProjectsToResponse(projects []domain.Project) []ProjectResponse {
	resp := make([]ProjectResponse, len(projects))
	for i, p := range projects {
		resp[i] = mapProjectToResponse(&p)
	}
	return resp
}

// writeJSON sends Json payload to the client.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// writeError sends an enveloped error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, Envelope{
		"error": ErrorResponse{
			Message: msg,
			Code:    status,
		},
	})
}

// mapDomainError translates domain errors into HTTP responses.
func mapDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("unhandled domain error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

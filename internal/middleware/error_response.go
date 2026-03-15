package middleware

import (
	"encoding/json"
	"github.com/gharsallahmoez/multi-tenant-api/internal/handler"
	"net/http"
)

func writeMiddlewareError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(handler.Envelope{
		"error": handler.ErrorResponse{
			Message: msg,
			Code:    status,
		},
	})
}

package middleware

import (
	"net/http"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

// RequireRole checks if the authenticated user has one of the allowed roles.
func RequireRole(allowedRoles ...domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := domain.ClaimsFromContext(r.Context())
			if claims == nil {
				writeMiddlewareError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			hasRole := false
			for _, role := range allowedRoles {
				if claims.Role == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				writeMiddlewareError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

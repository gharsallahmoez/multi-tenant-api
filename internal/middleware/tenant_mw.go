package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/go-chi/chi/v5"
)

// TenantGuard ensures the user can only access their own tenant's resources.
func TenantGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := domain.ClaimsFromContext(r.Context())
		urlTenantID := chi.URLParam(r, "tenantId")

		if claims == nil || claims.TenantID != urlTenantID {
			slog.Warn("tenant isolation violation attempted",
				"user_tenant", safeTenantID(claims),
				"url_tenant", urlTenantID,
			)
			writeMiddlewareError(w, http.StatusForbidden, "access denied to tenant")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func safeTenantID(c *domain.Claims) string {
	if c == nil {
		return ""
	}
	return c.TenantID
}

package middleware

import (
	"net/http"
	"strings"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
)

// Authenticate validates the JWT and injects claims into request context.
func Authenticate(tokenSvc domain.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				writeMiddlewareError(w, http.StatusUnauthorized, "missing or malformed authorization header")
				return
			}

			claims, err := tokenSvc.Validate(strings.TrimPrefix(header, "Bearer "))
			if err != nil {
				writeMiddlewareError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := domain.ContextWithClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

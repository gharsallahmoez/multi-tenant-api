package domain

import "context"

type contextKey string

const claimsContextKey contextKey = "claims"

type Claims struct {
	UserID   string
	TenantID string
	Role     Role
}

// ContextWithClaims injects claims into request context.
func ContextWithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

// ClaimsFromContext retrieves the authenticated user's claims from context.
func ClaimsFromContext(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsContextKey).(*Claims)
	return claims
}

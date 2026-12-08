package middleware

import (
	"net/http"
	"slices"

	"github.com/amu-muha/stockpilot/internal/response"
)

// RequireRoles restricts access to users whose role is in the allowed list.
func RequireRoles(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}
			if !slices.Contains(allowedRoles, claims.Role) {
				response.Error(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to perform this action")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

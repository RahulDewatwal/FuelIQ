package middleware

import (
	"net/http"

	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
)

// RequireRole returns middleware that allows only users whose role is in the
// provided list. Must be used after Authenticate.
// For the MVP only two roles exist: "USER" and "ADMIN".
// Adding a third role in the future only requires updating the callers.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r.Context())
			if claims == nil {
				apierrors.WriteError(w, r, http.StatusUnauthorized, "missing-token",
					"Unauthorized", "Authentication required")
				return
			}

			if _, ok := allowed[claims.Role]; !ok {
				apierrors.WriteError(w, r, http.StatusForbidden, "forbidden",
					"Forbidden", "You do not have permission to access this resource")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

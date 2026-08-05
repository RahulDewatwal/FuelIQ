package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
)

// claimsKey is the context key for storing JWT claims.
// Uses the shared contextKey type defined in request_id.go.
const claimsKey contextKey = "jwt_claims"

// Authenticate validates a JWT Bearer token on every request.
// On success, the parsed Claims are stored in the request context.
// Returns 401 with a RFC 7807 error body on any failure.
func Authenticate(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				apierrors.WriteError(w, r, http.StatusUnauthorized, "missing-token",
					"Unauthorized", "Authorization header is required")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-token",
					"Unauthorized", "Authorization header must be 'Bearer <token>'")
				return
			}

			claims, err := jwtManager.ParseAccessToken(parts[1])
			if err != nil {
				apierrors.WriteError(w, r, http.StatusUnauthorized, "invalid-token",
					"Unauthorized", err.Error())
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetClaims retrieves JWT claims from the request context.
// Returns nil if the request was not authenticated (unauthenticated route).
func GetClaims(ctx context.Context) *auth.Claims {
	claims, _ := ctx.Value(claimsKey).(*auth.Claims)
	return claims
}

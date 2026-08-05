package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"
)

// rateLimitErrorBody is returned as the response body for all rate-limit responses.
const rateLimitErrorBody = `{"type":"https://api.fueliq.in/errors/rate-limit","title":"Too Many Requests","status":429,"detail":"Rate limit exceeded. Please slow down."}`

func rateLimitHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Retry-After", "60")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(rateLimitErrorBody))
}

// AuthRateLimiter limits all /v1/auth/* endpoints to 20 requests per minute per IP.
// Applied as a route group middleware.
func AuthRateLimiter() func(http.Handler) http.Handler {
	return httprate.Limit(
		20, time.Minute,
		httprate.WithKeyFuncs(httprate.KeyByIP),
		httprate.WithLimitHandler(rateLimitHandler),
	)
}

// APIRateLimiter limits authenticated endpoints to 60 requests per minute.
// Keys by user ID when authenticated, falls back to IP for unauthenticated requests.
func APIRateLimiter() func(http.Handler) http.Handler {
	return httprate.Limit(
		60, time.Minute,
		httprate.WithKeyFuncs(
			func(r *http.Request) (string, error) {
				if claims := GetClaims(r.Context()); claims != nil {
					return "user:" + claims.UserID, nil
				}
				return httprate.KeyByIP(r)
			},
		),
		httprate.WithLimitHandler(rateLimitHandler),
	)
}

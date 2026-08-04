package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// HealthResponse is the JSON body returned by the health endpoint.
type HealthResponse struct {
	Status    string            `json:"status"`
	Version   string            `json:"version"`
	Timestamp string            `json:"timestamp"`
	Checks    map[string]string `json:"checks"`
}

// Health handles GET /v1/health.
// It verifies that the API, database, and Redis are all reachable.
// Returns 200 if all checks pass, 503 if any dependency is unhealthy.
func Health(version string, db *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		checks := make(map[string]string)
		allOK := true

		// ─── PostgreSQL check ────────────────────────────────────────────────
		if err := db.Ping(ctx); err != nil {
			checks["postgres"] = "unhealthy: " + err.Error()
			allOK = false
		} else {
			checks["postgres"] = "ok"
		}

		// ─── Redis check ──────────────────────────────────────────────────────
		if _, err := rdb.Ping(ctx).Result(); err != nil {
			checks["redis"] = "unhealthy: " + err.Error()
			allOK = false
		} else {
			checks["redis"] = "ok"
		}

		// ─── Build response ───────────────────────────────────────────────────
		status := "ok"
		httpStatus := http.StatusOK
		if !allOK {
			status = "degraded"
			httpStatus = http.StatusServiceUnavailable
		}

		resp := HealthResponse{
			Status:    status,
			Version:   version,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Checks:    checks,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		_ = json.NewEncoder(w).Encode(resp)
	}
}

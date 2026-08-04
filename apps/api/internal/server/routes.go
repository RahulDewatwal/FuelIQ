package server

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/handler"
)

// mountRoutes registers all API route groups onto the router.
// Each milestone adds new route groups here.
func mountRoutes(r *chi.Mux, cfg *config.Config, _ *zap.Logger, db *pgxpool.Pool, rdb *redis.Client) {
	// ─── v1 API ──────────────────────────────────────────────────────────────
	r.Route("/v1", func(r chi.Router) {
		// Health — unauthenticated, no rate limit
		r.Get("/health", handler.Health(cfg.App.Version, db, rdb))

		// Future milestones register handlers here:
		// r.Route("/auth", authRoutes(authHandler))
		// r.Route("/stations", stationRoutes(stationHandler))
		// r.Route("/predictions", predictionRoutes(predictionHandler))
	})
}

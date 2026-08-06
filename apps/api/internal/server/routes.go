package server

import (
	"github.com/go-chi/chi/v5"

	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/handler"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
	"github.com/RahulDewatwal/fueliq/api/internal/station"
)

// mountRoutes wires together all API route groups.
// This is the only place in the codebase where services and handlers are
// instantiated — keeping main.go thin and this file the single wiring point.
func mountRoutes(r *chi.Mux, cfg *config.Config, deps Dependencies) {
	// ─── Repositories ──────────────────────────────────────────────────────────
	userRepo    := repository.NewUserRepository(deps.DB)
	tokenRepo   := repository.NewTokenRepository(deps.DB)
	sessionRepo := repository.NewSessionRepository(deps.DB)

	stationRepo  := station.NewPostgresStationRepository(deps.DB)
	stationCache := station.NewRedisStationCache(deps.Redis)

	// ─── Services ──────────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(
		deps.Firebase,
		deps.JWTManager,
		userRepo,
		tokenRepo,
		sessionRepo,
		cfg.JWT.RefreshTokenExpiry,
		deps.Log,
	)
	userSvc := service.NewUserService(userRepo, deps.Log)

	stationSvc := station.NewStationService(
		stationRepo,
		stationCache,
		cfg.Station.CacheTTL,
		cfg.Station.MaxRadiusKm,
		cfg.Station.DefaultRadiusKm,
		deps.Log,
	)

	// ─── Handlers ──────────────────────────────────────────────────────────────
	authHandler    := handler.NewAuthHandler(authSvc)
	userHandler    := handler.NewUserHandler(userSvc)
	stationHandler := station.NewStationHandler(
		stationSvc,
		cfg.Station.MaxRadiusKm,
		cfg.Station.DefaultRadiusKm,
		cfg.Station.NearbyResultLimit,
		deps.Log,
	)

	// ─── v1 Routes ─────────────────────────────────────────────────────────────
	r.Route("/v1", func(r chi.Router) {

		// ── Health (no auth, no rate limit) ────────────────────────────────────
		r.Get("/health", handler.Health(cfg.App.Version, deps.DB, deps.Redis))

		// ── Auth endpoints ─────────────────────────────────────────────────────
		r.Route("/auth", func(r chi.Router) {
			r.Use(middleware.AuthRateLimiter())

			r.Post("/google", authHandler.GoogleLogin)
			r.Post("/refresh", authHandler.Refresh)
			r.With(middleware.Authenticate(deps.JWTManager)).
				Post("/logout", authHandler.Logout)
		})

		// ── User profile endpoints (requires auth) ─────────────────────────────
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.Authenticate(deps.JWTManager))
			r.Use(middleware.APIRateLimiter())

			r.Get("/me", userHandler.GetMe)
			r.Patch("/me", userHandler.UpdateMe)
		})

		// ── Station endpoints ──────────────────────────────────────────────────
		r.Route("/stations", func(r chi.Router) {
			r.Use(middleware.APIRateLimiter())

			// ── Public read endpoints (no auth) ─────────────────────────────────
			// IMPORTANT: specific paths (/nearby, /search) must be declared before
			// the /{id} wildcard to avoid chi routing ambiguity.
			r.Get("/", stationHandler.List)
			r.Get("/nearby", stationHandler.Nearby)
			r.Get("/search", stationHandler.Search)
			r.Get("/{id}", stationHandler.GetByID)

			// ── Admin write endpoints (ADMIN role required) ──────────────────────
			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(deps.JWTManager))
				r.Use(middleware.RequireRole("ADMIN"))

				r.Post("/", stationHandler.Create)
				r.Patch("/{id}", stationHandler.Update)
				r.Delete("/{id}", stationHandler.Delete)
			})
		})
	})
}

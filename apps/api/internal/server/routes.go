package server

import (
	"github.com/go-chi/chi/v5"

	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/handler"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
	"github.com/RahulDewatwal/fueliq/api/internal/repository"
	"github.com/RahulDewatwal/fueliq/api/internal/service"
)

// mountRoutes wires together all API route groups.
// This is the only place in the codebase where services and handlers are
// instantiated — keeping main.go thin and this file the single wiring point.
func mountRoutes(r *chi.Mux, cfg *config.Config, deps Dependencies) {
	// ─── Repositories ──────────────────────────────────────────────────────────
	userRepo    := repository.NewUserRepository(deps.DB)
	tokenRepo   := repository.NewTokenRepository(deps.DB)
	sessionRepo := repository.NewSessionRepository(deps.DB)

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

	// ─── Handlers ──────────────────────────────────────────────────────────────
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)

	// ─── v1 Routes ─────────────────────────────────────────────────────────────
	r.Route("/v1", func(r chi.Router) {

		// ── Health (no auth, no rate limit) ────────────────────────────────────
		r.Get("/health", handler.Health(cfg.App.Version, deps.DB, deps.Redis))

		// ── Auth endpoints ─────────────────────────────────────────────────────
		r.Route("/auth", func(r chi.Router) {
			r.Use(middleware.AuthRateLimiter())

			// Google Sign-In: client sends Firebase ID token, we return JWT pair.
			r.Post("/google", authHandler.GoogleLogin)

			// Token refresh (rotation): old refresh token in → new pair out.
			r.Post("/refresh", authHandler.Refresh)

			// Logout: requires valid JWT, revokes refresh token.
			r.With(middleware.Authenticate(deps.JWTManager)).
				Post("/logout", authHandler.Logout)

			// ── Phone OTP (deferred to post-MVP) ───────────────────────────────
			// When Phone OTP is ready, add:
			//   r.Post("/request-otp", authHandler.RequestOTP)
			//   r.Post("/verify-otp",  authHandler.VerifyOTP)
			// No changes to existing routes required.
		})

		// ── User profile endpoints (requires auth) ─────────────────────────────
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.Authenticate(deps.JWTManager))
			r.Use(middleware.APIRateLimiter())

			r.Get("/me", userHandler.GetMe)
			r.Patch("/me", userHandler.UpdateMe)
		})
	})
}

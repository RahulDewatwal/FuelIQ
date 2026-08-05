package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
)

// Server wraps the net/http server with its runtime dependencies.
type Server struct {
	httpServer *http.Server
	router     *chi.Mux
}

// Dependencies bundles all external runtime dependencies passed to New.
// Using a struct avoids a long positional parameter list and makes wiring
// in main.go self-documenting.
type Dependencies struct {
	DB         *pgxpool.Pool
	Redis      *redis.Client
	Firebase   auth.FirebaseVerifier
	JWTManager *auth.JWTManager
	Log        *zap.Logger
}

// New creates and configures the HTTP server with the full middleware stack
// and all versioned routes.
func New(cfg *config.Config, deps Dependencies) *Server {
	r := chi.NewRouter()

	// ─── Global middleware (applies to every request) ─────────────────────────
	r.Use(middleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(30 * time.Second))

	// Structured HTTP request logging
	logger := httplog.NewLogger("fueliq-api", httplog.Options{
		JSON:             !cfg.IsDevelopment(),
		LogLevel:         httplog.LevelByName(cfg.Log.Level),
		Concise:          cfg.IsDevelopment(),
		RequestHeaders:   false,
		MessageFieldName: "msg",
	})
	r.Use(httplog.RequestLogger(logger))

	// CORS
	allowedOrigins := strings.Split(cfg.CORS.AllowedOrigins, ",")
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "Retry-After"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Mount all versioned API routes
	mountRoutes(r, cfg, deps)

	httpSrv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{httpServer: httpSrv, router: r}
}

// ListenAndServe starts the HTTP server. Blocks until stopped.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown performs a graceful shutdown, waiting for active connections to
// complete up to the provided context's deadline.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Addr returns the server's listen address (e.g., ":8080").
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

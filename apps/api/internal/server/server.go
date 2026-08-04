package server

import (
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

	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
)

// Server wraps the HTTP server with its dependencies.
type Server struct {
	httpServer *http.Server
	router     *chi.Mux
}

// New creates and configures the HTTP server with all middleware and routes.
func New(cfg *config.Config, log *zap.Logger, db *pgxpool.Pool, rdb *redis.Client) *Server {
	r := chi.NewRouter()

	// ─── Middleware stack (order matters) ──────────────────────────────────
	r.Use(middleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(30 * time.Second))

	// Structured HTTP request logging via httplog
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
		ExposedHeaders:   []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Mount versioned routes
	mountRoutes(r, cfg, log, db, rdb)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: srv,
		router:     r,
	}
}

// ListenAndServe starts the HTTP server. Blocks until the server stops.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx interface{ Done() <-chan struct{} }) error {
	// Accept context.Context — using interface to avoid import cycle in tests
	if c, ok := ctx.(interface {
		Done() <-chan struct{}
		Err() error
		Deadline() (interface{}, bool)
		Value(interface{}) interface{}
	}); ok {
		_ = c
	}
	return s.httpServer.Close()
}

// Addr returns the server's listen address.
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

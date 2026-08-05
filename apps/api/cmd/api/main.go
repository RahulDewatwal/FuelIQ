package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/RahulDewatwal/fueliq/api/internal/auth"
	"github.com/RahulDewatwal/fueliq/api/internal/config"
	"github.com/RahulDewatwal/fueliq/api/internal/database"
	"github.com/RahulDewatwal/fueliq/api/internal/logger"
	"github.com/RahulDewatwal/fueliq/api/internal/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// ─── Configuration ────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// ─── Logger ───────────────────────────────────────────────────────────────
	log, err := logger.NewLogger(cfg.Log.Level, cfg.IsDevelopment())
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	log.Info("starting FuelIQ API",
		zap.String("version", cfg.App.Version),
		zap.String("env", cfg.App.Env),
		zap.Int("port", cfg.App.Port),
		zap.Bool("firebase_mock", cfg.Firebase.MockMode),
	)

	startCtx, startCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer startCancel()

	// ─── Database ─────────────────────────────────────────────────────────────
	db, err := database.NewPostgresPool(startCtx, &cfg.Database)
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}
	defer db.Close()
	log.Info("postgres connected")

	// ─── Redis ────────────────────────────────────────────────────────────────
	rdb, err := database.NewRedisClient(startCtx, &cfg.Redis)
	if err != nil {
		return fmt.Errorf("init redis: %w", err)
	}
	defer func() { _ = rdb.Close() }()
	log.Info("redis connected")

	// ─── Firebase Verifier ────────────────────────────────────────────────────
	var firebaseVerifier auth.FirebaseVerifier
	if cfg.Firebase.MockMode {
		log.Warn("firebase mock mode enabled — NOT safe for production",
			zap.String("mock_token_format", "mock:<uid>:<email>[:<name>[:<picture>]]"),
		)
		firebaseVerifier = auth.NewMockFirebaseVerifier()
	} else {
		firebaseVerifier, err = auth.NewFirebaseVerifier(
			startCtx,
			cfg.Firebase.CredentialsFile,
			cfg.Firebase.CredentialsJSON,
		)
		if err != nil {
			return fmt.Errorf("init firebase: %w", err)
		}
		log.Info("firebase admin sdk initialised")
	}

	// ─── JWT Manager ──────────────────────────────────────────────────────────
	jwtManager, err := auth.NewJWTManager(cfg.JWT.AccessTokenSecret, cfg.JWT.AccessTokenExpiry)
	if err != nil {
		return fmt.Errorf("init jwt manager: %w", err)
	}

	// ─── HTTP Server ──────────────────────────────────────────────────────────
	deps := server.Dependencies{
		DB:         db,
		Redis:      rdb,
		Firebase:   firebaseVerifier,
		JWTManager: jwtManager,
		Log:        log,
	}

	srv := server.New(cfg, deps)

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", zap.String("addr", srv.Addr()))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// ─── Graceful Shutdown ────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case sig := <-quit:
		log.Info("shutdown signal received", zap.String("signal", sig.String()))
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Info("server stopped gracefully")
	return nil
}

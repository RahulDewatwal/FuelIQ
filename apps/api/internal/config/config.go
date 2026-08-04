package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application.
// Values are read from environment variables (case-insensitive).
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Log      LogConfig
	CORS     CORSConfig
}

type AppConfig struct {
	Env     string `mapstructure:"APP_ENV"`
	Port    int    `mapstructure:"APP_PORT"`
	Version string `mapstructure:"APP_VERSION"`
}

type DatabaseConfig struct {
	URL             string        `mapstructure:"DATABASE_URL"`
	MaxConns        int32         `mapstructure:"DATABASE_MAX_CONNS"`
	MinConns        int32         `mapstructure:"DATABASE_MIN_CONNS"`
	MaxConnIdleTime time.Duration `mapstructure:"DATABASE_MAX_CONN_IDLE_TIME"`
}

type RedisConfig struct {
	URL      string `mapstructure:"REDIS_URL"`
	Password string `mapstructure:"REDIS_PASSWORD"`
}

type LogConfig struct {
	Level string `mapstructure:"LOG_LEVEL"`
}

type CORSConfig struct {
	AllowedOrigins string `mapstructure:"CORS_ALLOWED_ORIGINS"`
}

// Load reads configuration from environment variables and an optional .env file.
// Environment variables always take precedence over .env file values.
func Load() (*Config, error) {
	v := viper.New()

	// Defaults
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("APP_VERSION", "1.0.0")
	v.SetDefault("DATABASE_MAX_CONNS", 25)
	v.SetDefault("DATABASE_MIN_CONNS", 5)
	v.SetDefault("DATABASE_MAX_CONN_IDLE_TIME", "15m")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000")

	// Read from .env file if present (non-fatal if missing)
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Only ignore "file not found" — surface real parse errors
			return nil, fmt.Errorf("config: reading .env: %w", err)
		}
	}

	// Environment variables override .env
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	cfg := &Config{}

	cfg.App = AppConfig{
		Env:     v.GetString("APP_ENV"),
		Port:    v.GetInt("APP_PORT"),
		Version: v.GetString("APP_VERSION"),
	}

	cfg.Database = DatabaseConfig{
		URL:             v.GetString("DATABASE_URL"),
		MaxConns:        int32(v.GetInt("DATABASE_MAX_CONNS")),
		MinConns:        int32(v.GetInt("DATABASE_MIN_CONNS")),
		MaxConnIdleTime: v.GetDuration("DATABASE_MAX_CONN_IDLE_TIME"),
	}

	cfg.Redis = RedisConfig{
		URL:      v.GetString("REDIS_URL"),
		Password: v.GetString("REDIS_PASSWORD"),
	}

	cfg.Log = LogConfig{
		Level: v.GetString("LOG_LEVEL"),
	}

	cfg.CORS = CORSConfig{
		AllowedOrigins: v.GetString("CORS_ALLOWED_ORIGINS"),
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: validation failed: %w", err)
	}

	return cfg, nil
}

// IsDevelopment returns true when running in the development environment.
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction returns true when running in the production environment.
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

func (c *Config) validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535, got %d", c.App.Port)
	}
	return nil
}

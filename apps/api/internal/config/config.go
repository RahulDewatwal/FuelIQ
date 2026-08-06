package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
// All values are read from environment variables (or a .env file).
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Log      LogConfig
	CORS     CORSConfig
	JWT      JWTConfig
	Firebase FirebaseConfig
	Station  StationConfig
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

// StationConfig holds station service tunables.
type StationConfig struct {
	// CacheTTL controls how long station data is cached in Redis.
	CacheTTL time.Duration `mapstructure:"STATION_CACHE_TTL"`
	// MaxRadiusKm is the hard ceiling on nearby-search radius accepted from clients.
	MaxRadiusKm float64 `mapstructure:"STATION_MAX_RADIUS_KM"`
	// DefaultRadiusKm is used when the client omits the radius parameter.
	DefaultRadiusKm float64 `mapstructure:"STATION_DEFAULT_RADIUS_KM"`
	// NearbyResultLimit is the maximum number of stations returned per nearby query.
	NearbyResultLimit int `mapstructure:"STATION_NEARBY_RESULT_LIMIT"`
}

type JWTConfig struct {
	// AccessTokenSecret must be at least 32 characters. Use: openssl rand -hex 32
	AccessTokenSecret  string        `mapstructure:"JWT_ACCESS_TOKEN_SECRET"`
	AccessTokenExpiry  time.Duration `mapstructure:"JWT_ACCESS_TOKEN_EXPIRY"`
	RefreshTokenExpiry time.Duration `mapstructure:"JWT_REFRESH_TOKEN_EXPIRY"`
}

// FirebaseConfig holds Firebase Admin SDK credentials.
// MockMode is automatically enabled when no credentials are provided in
// non-production environments, allowing local development without a Firebase project.
type FirebaseConfig struct {
	// CredentialsFile: path to service account JSON file (local dev).
	CredentialsFile string `mapstructure:"FIREBASE_CREDENTIALS_FILE"`
	// CredentialsJSON: raw JSON content of service account (CI/Railway env var).
	CredentialsJSON string `mapstructure:"FIREBASE_CREDENTIALS_JSON"`
	ProjectID       string `mapstructure:"FIREBASE_PROJECT_ID"`
	// MockMode: when true, uses MockFirebaseVerifier instead of real Firebase.
	// Auto-enabled in development when no credentials are provided.
	MockMode bool `mapstructure:"FIREBASE_MOCK_MODE"`
}

// Load reads configuration from environment variables and an optional .env file.
// Environment variables always override .env file values.
func Load() (*Config, error) {
	v := viper.New()

	// ─── Defaults ─────────────────────────────────────────────────────────────
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("APP_VERSION", "1.0.0")
	v.SetDefault("DATABASE_MAX_CONNS", 25)
	v.SetDefault("DATABASE_MIN_CONNS", 5)
	v.SetDefault("DATABASE_MAX_CONN_IDLE_TIME", "15m")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	v.SetDefault("JWT_ACCESS_TOKEN_EXPIRY", "15m")
	v.SetDefault("JWT_REFRESH_TOKEN_EXPIRY", "720h") // 30 days
	v.SetDefault("FIREBASE_MOCK_MODE", false)
	v.SetDefault("STATION_CACHE_TTL", "5m")
	v.SetDefault("STATION_MAX_RADIUS_KM", 50.0)
	v.SetDefault("STATION_DEFAULT_RADIUS_KM", 5.0)
	v.SetDefault("STATION_NEARBY_RESULT_LIMIT", 50)

	// ─── .env file (non-fatal if missing) ─────────────────────────────────────
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: reading .env: %w", err)
		}
	}

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// ─── Build config struct ──────────────────────────────────────────────────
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
	cfg.Log = LogConfig{Level: v.GetString("LOG_LEVEL")}
	cfg.CORS = CORSConfig{AllowedOrigins: v.GetString("CORS_ALLOWED_ORIGINS")}

	cfg.JWT = JWTConfig{
		AccessTokenSecret:  v.GetString("JWT_ACCESS_TOKEN_SECRET"),
		AccessTokenExpiry:  v.GetDuration("JWT_ACCESS_TOKEN_EXPIRY"),
		RefreshTokenExpiry: v.GetDuration("JWT_REFRESH_TOKEN_EXPIRY"),
	}

	cfg.Station = StationConfig{
		CacheTTL:          v.GetDuration("STATION_CACHE_TTL"),
		MaxRadiusKm:       v.GetFloat64("STATION_MAX_RADIUS_KM"),
		DefaultRadiusKm:   v.GetFloat64("STATION_DEFAULT_RADIUS_KM"),
		NearbyResultLimit: v.GetInt("STATION_NEARBY_RESULT_LIMIT"),
	}

	credFile := v.GetString("FIREBASE_CREDENTIALS_FILE")
	credJSON := v.GetString("FIREBASE_CREDENTIALS_JSON")
	mockMode := v.GetBool("FIREBASE_MOCK_MODE")

	// Auto-enable mock mode in non-production when no credentials are provided.
	if !mockMode && credFile == "" && credJSON == "" && cfg.App.Env != "production" {
		mockMode = true
	}

	cfg.Firebase = FirebaseConfig{
		CredentialsFile: credFile,
		CredentialsJSON: credJSON,
		ProjectID:       v.GetString("FIREBASE_PROJECT_ID"),
		MockMode:        mockMode,
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: validation failed: %w", err)
	}

	return cfg, nil
}

// IsDevelopment returns true when running in the development environment.
func (c *Config) IsDevelopment() bool { return c.App.Env == "development" }

// IsProduction returns true when running in the production environment.
func (c *Config) IsProduction() bool { return c.App.Env == "production" }

func (c *Config) validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535, got %d", c.App.Port)
	}
	// JWT secret is required unless running mock mode (local dev without DB).
	if c.JWT.AccessTokenSecret == "" {
		// In dev with mock mode, use a hard-coded dev secret.
		if c.Firebase.MockMode && !c.IsProduction() {
			c.JWT.AccessTokenSecret = "dev-only-secret-change-before-deploying-to-prod"
		} else {
			return fmt.Errorf("JWT_ACCESS_TOKEN_SECRET is required (min 32 chars). Generate with: openssl rand -hex 32")
		}
	}
	if len(c.JWT.AccessTokenSecret) < 32 {
		return fmt.Errorf("JWT_ACCESS_TOKEN_SECRET must be at least 32 characters")
	}
	if c.App.Env == "production" && c.Firebase.MockMode {
		return fmt.Errorf("FIREBASE_MOCK_MODE cannot be enabled in production")
	}
	return nil
}

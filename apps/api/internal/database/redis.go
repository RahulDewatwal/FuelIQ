package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/RahulDewatwal/fueliq/api/internal/config"
)

// NewRedisClient creates and validates a Redis client.
// It performs a Ping to verify connectivity before returning.
func NewRedisClient(ctx context.Context, cfg *config.RedisConfig) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("redis: parse URL: %w", err)
	}

	if cfg.Password != "" {
		opts.Password = cfg.Password
	}

	client := redis.NewClient(opts)

	if _, err := client.Ping(ctx).Result(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis: ping failed: %w", err)
	}

	return client, nil
}

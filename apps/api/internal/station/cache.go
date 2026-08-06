package station

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ─── Interface ────────────────────────────────────────────────────────────────

// StationCache is the caching abstraction used by StationService.
// Backed by Redis in production; backed by a no-op or miniredis in tests.
type StationCache interface {
	GetStation(ctx context.Context, id string) (*StationResponse, error)
	SetStation(ctx context.Context, id string, s *StationResponse, ttl time.Duration) error
	GetNearby(ctx context.Context, key string) ([]NearbyStationResponse, error)
	SetNearby(ctx context.Context, key string, data []NearbyStationResponse, ttl time.Duration) error
	GetList(ctx context.Context, key string) (*StationListResponse, error)
	SetList(ctx context.Context, key string, data *StationListResponse, ttl time.Duration) error
	InvalidateStation(ctx context.Context, id string) error
	InvalidateNearbyAll(ctx context.Context) error
	InvalidateListAll(ctx context.Context) error
}

// ─── Key constants ────────────────────────────────────────────────────────────

const (
	keyPrefixStation = "station:"
	keyPrefixNearby  = "stations:nearby:"
	keyPrefixList    = "stations:list:"
)

// NearbyKey generates a deterministic Redis key from a NearbyQuery.
func NearbyKey(q NearbyQuery) string {
	// Include all query parameters so different queries get different keys.
	raw := fmt.Sprintf("lat=%.6f,lon=%.6f,r=%.0f,op=%v,cng=%v,on=%v,sort=%s,lim=%d,off=%d",
		q.Lat, q.Lon, q.RadiusM,
		ptrStr(q.OperatorSlug), ptrBool(q.SupportsCNG),
		q.OpenNow, q.SortBy, q.Limit, q.Offset,
	)
	h := sha256.Sum256([]byte(raw))
	return keyPrefixNearby + fmt.Sprintf("%x", h[:8]) // first 8 bytes = 16 hex chars
}

// ListKey generates a deterministic Redis key from a ListQuery.
func ListKey(q ListQuery) string {
	raw := fmt.Sprintf("city=%v,op=%v,cng=%v,lim=%d,off=%d",
		ptrStr(q.City), ptrStr(q.OperatorSlug), ptrBool(q.SupportsCNG), q.Limit, q.Offset,
	)
	h := sha256.Sum256([]byte(raw))
	return keyPrefixList + fmt.Sprintf("%x", h[:8])
}

// StationDetailKey returns the Redis key for a single station.
func StationDetailKey(id string) string {
	return keyPrefixStation + id
}

// ─── Redis Implementation ─────────────────────────────────────────────────────

// RedisStationCache implements StationCache using go-redis.
type RedisStationCache struct {
	rdb *redis.Client
}

// NewRedisStationCache creates a cache backed by the provided redis client.
func NewRedisStationCache(rdb *redis.Client) StationCache {
	return &RedisStationCache{rdb: rdb}
}

func (c *RedisStationCache) GetStation(ctx context.Context, id string) (*StationResponse, error) {
	data, err := c.rdb.Get(ctx, StationDetailKey(id)).Bytes()
	if err != nil {
		return nil, err // redis.Nil propagates — caller treats as cache miss
	}
	var s StationResponse
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("cache: unmarshal station: %w", err)
	}
	return &s, nil
}

func (c *RedisStationCache) SetStation(ctx context.Context, id string, s *StationResponse, ttl time.Duration) error {
	data, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("cache: marshal station: %w", err)
	}
	return c.rdb.Set(ctx, StationDetailKey(id), data, ttl).Err()
}

func (c *RedisStationCache) GetNearby(ctx context.Context, key string) ([]NearbyStationResponse, error) {
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var result []NearbyStationResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("cache: unmarshal nearby: %w", err)
	}
	return result, nil
}

func (c *RedisStationCache) SetNearby(ctx context.Context, key string, data []NearbyStationResponse, ttl time.Duration) error {
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("cache: marshal nearby: %w", err)
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *RedisStationCache) GetList(ctx context.Context, key string) (*StationListResponse, error) {
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var result StationListResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("cache: unmarshal list: %w", err)
	}
	return &result, nil
}

func (c *RedisStationCache) SetList(ctx context.Context, key string, data *StationListResponse, ttl time.Duration) error {
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("cache: marshal list: %w", err)
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *RedisStationCache) InvalidateStation(ctx context.Context, id string) error {
	return c.rdb.Del(ctx, StationDetailKey(id)).Err()
}

// InvalidateNearbyAll deletes all nearby cache keys using SCAN to avoid blocking.
// Safe at MVP scale (<10k keys). Replace with tag-based invalidation for scale.
func (c *RedisStationCache) InvalidateNearbyAll(ctx context.Context) error {
	return c.scanAndDelete(ctx, keyPrefixNearby+"*")
}

// InvalidateListAll deletes all list cache keys.
func (c *RedisStationCache) InvalidateListAll(ctx context.Context) error {
	return c.scanAndDelete(ctx, keyPrefixList+"*")
}

// scanAndDelete iterates Redis SCAN and deletes matching keys in batches.
func (c *RedisStationCache) scanAndDelete(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		var keys []string
		var err error
		keys, cursor, err = c.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("cache: scan %q: %w", pattern, err)
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("cache: del batch: %w", err)
			}
		}
		if cursor == 0 {
			break
		}
	}
	return nil
}

// ─── No-op cache (for unit tests) ────────────────────────────────────────────

// NoopCache is a StationCache that never hits, never stores.
// Useful in unit tests where caching behaviour is not under test.
type NoopCache struct{}

func (NoopCache) GetStation(_ context.Context, _ string) (*StationResponse, error) {
	return nil, redis.Nil
}
func (NoopCache) SetStation(_ context.Context, _ string, _ *StationResponse, _ time.Duration) error {
	return nil
}
func (NoopCache) GetNearby(_ context.Context, _ string) ([]NearbyStationResponse, error) {
	return nil, redis.Nil
}
func (NoopCache) SetNearby(_ context.Context, _ string, _ []NearbyStationResponse, _ time.Duration) error {
	return nil
}
func (NoopCache) GetList(_ context.Context, _ string) (*StationListResponse, error) {
	return nil, redis.Nil
}
func (NoopCache) SetList(_ context.Context, _ string, _ *StationListResponse, _ time.Duration) error {
	return nil
}
func (NoopCache) InvalidateStation(_ context.Context, _ string) error    { return nil }
func (NoopCache) InvalidateNearbyAll(_ context.Context) error            { return nil }
func (NoopCache) InvalidateListAll(_ context.Context) error              { return nil }

// ─── Helpers ─────────────────────────────────────────────────────────────────

func ptrStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func ptrBool(p *bool) string {
	if p == nil {
		return "<nil>"
	}
	if *p {
		return "true"
	}
	return "false"
}

// IsCacheMiss returns true when the error is a Redis cache miss.
func IsCacheMiss(err error) bool {
	return err != nil && strings.Contains(err.Error(), redis.Nil.Error())
}

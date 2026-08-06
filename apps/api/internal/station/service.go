package station

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// StationService implements all station business logic.
// It sits between HTTP handlers and the repository/cache layers.
type StationService struct {
	repo     StationRepository
	cache    StationCache
	cacheTTL time.Duration
	maxRadiusM    float64
	defaultRadiusM float64
	log      *zap.Logger
}

// NewStationService constructs a StationService with all dependencies injected.
func NewStationService(
	repo StationRepository,
	cache StationCache,
	cacheTTL time.Duration,
	maxRadiusKm float64,
	defaultRadiusKm float64,
	log *zap.Logger,
) *StationService {
	return &StationService{
		repo:          repo,
		cache:         cache,
		cacheTTL:      cacheTTL,
		maxRadiusM:    maxRadiusKm * 1000,
		defaultRadiusM: defaultRadiusKm * 1000,
		log:           log,
	}
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

// GetByID returns a single station. Implements cache-aside: try cache first,
// fall through to database on miss, populate cache on hit.
func (s *StationService) GetByID(ctx context.Context, id uuid.UUID) (*StationResponse, error) {
	key := StationDetailKey(id.String())

	// Cache hit
	if cached, err := s.cache.GetStation(ctx, id.String()); err == nil {
		return cached, nil
	}

	station, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("station: GetByID db: %w", err)
	}

	resp := ToResponse(*station)

	// Populate cache — non-fatal on failure
	if err := s.cache.SetStation(ctx, id.String(), &resp, s.cacheTTL); err != nil {
		s.log.Warn("station cache write failed", zap.String("key", key), zap.Error(err))
	}

	return &resp, nil
}

// ─── List ─────────────────────────────────────────────────────────────────────

// List returns a paginated, filtered list of stations with cache-aside.
func (s *StationService) List(ctx context.Context, q ListQuery) (*StationListResponse, error) {
	// Apply defaults
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 20
	}

	key := ListKey(q)

	if cached, err := s.cache.GetList(ctx, key); err == nil {
		return cached, nil
	}

	stations, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("station: List: %w", err)
	}

	responses := make([]StationResponse, len(stations))
	for i, st := range stations {
		responses[i] = ToResponse(st)
	}

	result := &StationListResponse{
		Data:    responses,
		Total:   total,
		Limit:   q.Limit,
		Offset:  q.Offset,
		HasMore: int64(q.Offset)+int64(q.Limit) < total,
	}

	if err := s.cache.SetList(ctx, key, result, s.cacheTTL); err != nil {
		s.log.Warn("station list cache write failed", zap.Error(err))
	}

	return result, nil
}

// ─── Nearby ───────────────────────────────────────────────────────────────────

// Nearby finds stations within a radius sorted by distance.
// Cache-aside: results are cached by a hash of all query parameters.
func (s *StationService) Nearby(ctx context.Context, q NearbyQuery) (*NearbyListResponse, error) {
	// Apply defaults and enforce ceiling
	if q.RadiusM <= 0 {
		q.RadiusM = s.defaultRadiusM
	}
	if q.RadiusM > s.maxRadiusM {
		q.RadiusM = s.maxRadiusM
	}
	if q.Limit <= 0 || q.Limit > 50 {
		q.Limit = 20
	}

	cacheKey := NearbyKey(q)

	// Cache hit (skip open_now filter — it's time-sensitive, results are already filtered)
	if cached, err := s.cache.GetNearby(ctx, cacheKey); err == nil {
		return &NearbyListResponse{
			Data:   cached,
			Count:  len(cached),
			Radius: q.RadiusM / 1000,
		}, nil
	}

	nearby, err := s.repo.Nearby(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("station: Nearby: %w", err)
	}

	// Apply open_now filter (post-query, in Go — see plan for rationale)
	if q.OpenNow {
		filtered := nearby[:0]
		for _, n := range nearby {
			if IsOpenNow(n.Station) {
				filtered = append(filtered, n)
			}
		}
		nearby = filtered
	}

	// Apply sort (distance is default from SQL; name sort needs re-sort in Go)
	if q.SortBy == SortByName {
		sort.Slice(nearby, func(i, j int) bool {
			return nearby[i].Name < nearby[j].Name
		})
	}

	responses := make([]NearbyStationResponse, len(nearby))
	for i, n := range nearby {
		responses[i] = ToNearbyResponse(n)
	}

	// Cache the result (without open_now applied — TTL is 5m, acceptable drift)
	if !q.OpenNow {
		if err := s.cache.SetNearby(ctx, cacheKey, responses, s.cacheTTL); err != nil {
			s.log.Warn("station nearby cache write failed", zap.Error(err))
		}
	}

	return &NearbyListResponse{
		Data:   responses,
		Count:  len(responses),
		Radius: q.RadiusM / 1000,
	}, nil
}

// ─── Search ───────────────────────────────────────────────────────────────────

// Search performs a case-insensitive text search. Results are not cached
// (search queries are too variable to cache effectively at MVP scale).
func (s *StationService) Search(ctx context.Context, q SearchQuery) (*StationListResponse, error) {
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 20
	}

	stations, total, err := s.repo.Search(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("station: Search: %w", err)
	}

	responses := make([]StationResponse, len(stations))
	for i, st := range stations {
		responses[i] = ToResponse(st)
	}

	return &StationListResponse{
		Data:    responses,
		Total:   total,
		Limit:   q.Limit,
		Offset:  q.Offset,
		HasMore: int64(q.Offset)+int64(q.Limit) < total,
	}, nil
}

// ─── Create ───────────────────────────────────────────────────────────────────

// Create validates, persists, and invalidates relevant cache entries.
func (s *StationService) Create(ctx context.Context, input CreateStationInput) (*StationResponse, error) {
	// Duplicate detection: reject if a station with the same name exists within 50m.
	dup, err := s.repo.ExistsNearby(ctx, input.Name, input.Latitude, input.Longitude, 50)
	if err != nil {
		return nil, fmt.Errorf("station: Create dup check: %w", err)
	}
	if dup {
		return nil, ErrDuplicate
	}

	station, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("station: Create: %w", err)
	}

	// Invalidate list/nearby caches — new station affects nearby results.
	s.invalidateWriteCaches(ctx, "")

	resp := ToResponse(*station)
	s.log.Info("station created",
		zap.String("id", station.ID.String()),
		zap.String("name", station.Name),
	)
	return &resp, nil
}

// ─── Update ───────────────────────────────────────────────────────────────────

// Update applies partial changes, returns the updated station, and invalidates cache.
func (s *StationService) Update(ctx context.Context, id uuid.UUID, input UpdateStationInput) (*StationResponse, error) {
	station, err := s.repo.Update(ctx, id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("station: Update: %w", err)
	}

	s.invalidateWriteCaches(ctx, id.String())

	resp := ToResponse(*station)
	return &resp, nil
}

// ─── Delete ───────────────────────────────────────────────────────────────────

// Delete soft-deletes a station (sets is_active = false) and invalidates cache.
func (s *StationService) Delete(ctx context.Context, id uuid.UUID) error {
	// Verify it exists first.
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("station: Delete: %w", err)
	}

	s.invalidateWriteCaches(ctx, id.String())

	s.log.Info("station deleted", zap.String("id", id.String()))
	return nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// invalidateWriteCaches removes all cache entries that may be stale after a write.
// id is the station UUID string (empty on Create where there's no single ID to evict).
func (s *StationService) invalidateWriteCaches(ctx context.Context, id string) {
	if id != "" {
		if err := s.cache.InvalidateStation(ctx, id); err != nil {
			s.log.Warn("cache invalidate station failed", zap.String("id", id), zap.Error(err))
		}
	}
	if err := s.cache.InvalidateNearbyAll(ctx); err != nil {
		s.log.Warn("cache invalidate nearby failed", zap.Error(err))
	}
	if err := s.cache.InvalidateListAll(ctx); err != nil {
		s.log.Warn("cache invalidate list failed", zap.Error(err))
	}
}

// ─── Sentinel errors ─────────────────────────────────────────────────────────

// ErrDuplicate is returned when a station with the same name already exists nearby.
var ErrDuplicate = errors.New("station: a station with this name already exists at this location")

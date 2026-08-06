package station_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/RahulDewatwal/fueliq/api/internal/station"
)

// ─── Test helpers ─────────────────────────────────────────────────────────────

func stubStationResponse(id string) *station.StationResponse {
	return &station.StationResponse{
		ID:   id,
		Name: "Test CNG Station",
		Operator: station.OperatorResponse{
			Slug: "igl",
			Name: "Indraprastha Gas Limited",
		},
		Address:            "Test Address, Gurgaon",
		City:               "Gurgaon",
		State:              "Haryana",
		Pincode:            "122001",
		Coordinates:        station.CoordinatesJSON{Lat: 28.4595, Lon: 77.0266},
		Is24Hours:          false,
		SupportsCNG:        true,
		NumDispensers:      4,
		AvgFillTimeMinutes: 5,
		IsActive:           true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

// ─── NoopCache tests ──────────────────────────────────────────────────────────

func TestNoopCache_AlwaysMisses(t *testing.T) {
	ctx := context.Background()
	c := station.NoopCache{}

	_, err := c.GetStation(ctx, "any-id")
	if err == nil {
		t.Error("expected cache miss (redis.Nil), got nil")
	}

	_, err = c.GetNearby(ctx, "any-key")
	if err == nil {
		t.Error("expected cache miss for nearby, got nil")
	}

	_, err = c.GetList(ctx, "any-key")
	if err == nil {
		t.Error("expected cache miss for list, got nil")
	}
}

func TestNoopCache_SetsAreNoops(t *testing.T) {
	ctx := context.Background()
	c := station.NoopCache{}
	id := uuid.New().String()
	resp := stubStationResponse(id)

	if err := c.SetStation(ctx, id, resp, 5*time.Minute); err != nil {
		t.Errorf("SetStation: expected nil, got %v", err)
	}
	if err := c.SetNearby(ctx, "key", nil, 5*time.Minute); err != nil {
		t.Errorf("SetNearby: expected nil, got %v", err)
	}
	if err := c.SetList(ctx, "key", nil, 5*time.Minute); err != nil {
		t.Errorf("SetList: expected nil, got %v", err)
	}
	if err := c.InvalidateStation(ctx, id); err != nil {
		t.Errorf("InvalidateStation: expected nil, got %v", err)
	}
	if err := c.InvalidateNearbyAll(ctx); err != nil {
		t.Errorf("InvalidateNearbyAll: expected nil, got %v", err)
	}
	if err := c.InvalidateListAll(ctx); err != nil {
		t.Errorf("InvalidateListAll: expected nil, got %v", err)
	}
}

// ─── IsCacheMiss tests ────────────────────────────────────────────────────────

func TestIsCacheMiss_RedisNil(t *testing.T) {
	if !station.IsCacheMiss(redis.Nil) {
		t.Error("expected IsCacheMiss(redis.Nil) = true")
	}
}

func TestIsCacheMiss_NilError(t *testing.T) {
	if station.IsCacheMiss(nil) {
		t.Error("expected IsCacheMiss(nil) = false")
	}
}

// ─── Key generation tests ─────────────────────────────────────────────────────

func TestNearbyKey_Deterministic(t *testing.T) {
	q := station.NearbyQuery{
		Lat: 28.4595, Lon: 77.0266, RadiusM: 5000,
		Limit: 20, Offset: 0,
	}
	k1 := station.NearbyKey(q)
	k2 := station.NearbyKey(q)
	if k1 != k2 {
		t.Errorf("NearbyKey not deterministic: %q != %q", k1, k2)
	}
}

func TestNearbyKey_DifferentParams_DifferentKeys(t *testing.T) {
	q1 := station.NearbyQuery{Lat: 28.4595, Lon: 77.0266, RadiusM: 5000}
	q2 := station.NearbyQuery{Lat: 28.4595, Lon: 77.0266, RadiusM: 10000}

	if station.NearbyKey(q1) == station.NearbyKey(q2) {
		t.Error("different radius should produce different cache keys")
	}
}

func TestListKey_Deterministic(t *testing.T) {
	city := "Gurgaon"
	q := station.ListQuery{City: &city, Limit: 20, Offset: 0}
	k1 := station.ListKey(q)
	k2 := station.ListKey(q)
	if k1 != k2 {
		t.Errorf("ListKey not deterministic: %q != %q", k1, k2)
	}
}

func TestStationDetailKey_Format(t *testing.T) {
	id := "abc-123"
	key := station.StationDetailKey(id)
	if key != "station:abc-123" {
		t.Errorf("unexpected key format: %q", key)
	}
}

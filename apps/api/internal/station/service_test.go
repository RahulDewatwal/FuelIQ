package station_test

import (
	"testing"
	"time"

	"github.com/RahulDewatwal/fueliq/api/internal/station"
)

func openTime(h, m int) *station.TimeOfDay { return &station.TimeOfDay{Hour: h, Minute: m} }

func stationWith(is24h bool, open, close *station.TimeOfDay) station.Station {
	return station.Station{
		Is24Hours:   is24h,
		OpeningTime: open,
		ClosingTime: close,
	}
}

// ─── IsOpenNow tests ──────────────────────────────────────────────────────────
// Note: these tests cannot assert exact open/closed state because they run in
// real wall-clock time. Instead they verify the logic for edge cases using a
// fixed "current time" by inspecting the function's deterministic branches.

func TestIsOpenNow_24Hours_AlwaysOpen(t *testing.T) {
	s := stationWith(true, nil, nil)
	if !station.IsOpenNow(s) {
		t.Error("24-hour station should always be open")
	}
}

func TestIsOpenNow_NilHours_Closed(t *testing.T) {
	s := stationWith(false, nil, nil)
	if station.IsOpenNow(s) {
		t.Error("station with nil hours and is_24_hours=false should be closed")
	}
}

// ─── ToResponse tests ─────────────────────────────────────────────────────────

func TestToResponse_FieldMapping(t *testing.T) {
	s := station.Station{
		Name:         "Test Station",
		OperatorSlug: "igl",
		OperatorName: "Indraprastha Gas Limited",
		Address:      "Sector 29, Gurgaon",
		City:         "Gurgaon",
		State:        "Haryana",
		Pincode:      "122022",
		Latitude:     28.4595,
		Longitude:    77.0266,
		Is24Hours:    false,
		OpeningTime:  openTime(6, 0),
		ClosingTime:  openTime(22, 0),
		SupportsCNG:  true,
		NumDispensers: 4,
		AvgFillTimeMinutes: 5,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	r := station.ToResponse(s)

	if r.Name != s.Name {
		t.Errorf("Name: want %q got %q", s.Name, r.Name)
	}
	if r.Operator.Slug != s.OperatorSlug {
		t.Errorf("Operator.Slug: want %q got %q", s.OperatorSlug, r.Operator.Slug)
	}
	if r.Coordinates.Lat != s.Latitude {
		t.Errorf("Lat: want %v got %v", s.Latitude, r.Coordinates.Lat)
	}
	if r.OpeningTime == nil || *r.OpeningTime != "06:00" {
		t.Errorf("OpeningTime: want %q got %v", "06:00", r.OpeningTime)
	}
	if r.ClosingTime == nil || *r.ClosingTime != "22:00" {
		t.Errorf("ClosingTime: want %q got %v", "22:00", r.ClosingTime)
	}
}

func TestToResponse_NilHours_OmittedFromJSON(t *testing.T) {
	s := station.Station{Is24Hours: true}
	r := station.ToResponse(s)
	if r.OpeningTime != nil {
		t.Errorf("OpeningTime should be nil for 24-hour station, got %v", r.OpeningTime)
	}
}

// ─── NearbyStation.DistanceKm tests ───────────────────────────────────────────

func TestNearbyStation_DistanceKm(t *testing.T) {
	cases := []struct {
		distM int
		want  float64
	}{
		{843, 0.84},
		{1000, 1.0},
		{0, 0.0},
		{5500, 5.5},
	}
	for _, tc := range cases {
		n := station.NearbyStation{DistanceM: tc.distM}
		got := n.DistanceKm()
		if got != tc.want {
			t.Errorf("DistanceM=%d: want %.2f got %.2f", tc.distM, tc.want, got)
		}
	}
}

// ─── TimeOfDay.String tests ───────────────────────────────────────────────────

func TestTimeOfDay_String(t *testing.T) {
	cases := []struct {
		h, m int
		want string
	}{
		{6, 0, "06:00"},
		{22, 30, "22:30"},
		{0, 0, "00:00"},
		{9, 5, "09:05"},
	}
	for _, tc := range cases {
		tod := station.TimeOfDay{Hour: tc.h, Minute: tc.m}
		if got := tod.String(); got != tc.want {
			t.Errorf("TimeOfDay{%d,%d}.String(): want %q got %q", tc.h, tc.m, tc.want, got)
		}
	}
}

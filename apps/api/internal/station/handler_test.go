package station_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RahulDewatwal/fueliq/api/internal/station"
)

// ─── ParseNearbyQuery tests ───────────────────────────────────────────────────

func testCfg() struct {
	MaxRadiusKm, DefaultRadiusKm float64
	NearbyResultLimit            int
} {
	return struct {
		MaxRadiusKm, DefaultRadiusKm float64
		NearbyResultLimit            int
	}{50, 5, 50}
}

func makeGETRequest(path string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	return r
}

func TestParseNearbyQuery_ValidParams(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lat=28.4595&lon=77.0266&radius_km=3")
	q, errs := station.ParseNearbyQuery(r, testCfg())
	if len(errs) > 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
	if q.Lat != 28.4595 {
		t.Errorf("Lat: want 28.4595 got %f", q.Lat)
	}
	if q.RadiusM != 3000 {
		t.Errorf("RadiusM: want 3000 got %f", q.RadiusM)
	}
}

func TestParseNearbyQuery_MissingLat(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lon=77.0266")
	_, errs := station.ParseNearbyQuery(r, testCfg())
	if len(errs) == 0 {
		t.Fatal("expected validation error for missing lat")
	}
	if errs[0].Field != "lat" {
		t.Errorf("Field: want 'lat' got %q", errs[0].Field)
	}
}

func TestParseNearbyQuery_InvalidLat(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lat=200&lon=77")
	_, errs := station.ParseNearbyQuery(r, testCfg())
	if len(errs) == 0 {
		t.Fatal("expected error for lat > 90")
	}
}

func TestParseNearbyQuery_RadiusExceedsMax(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lat=28.4595&lon=77.0266&radius_km=100")
	_, errs := station.ParseNearbyQuery(r, testCfg())
	if len(errs) == 0 {
		t.Fatal("expected error for radius > max")
	}
	if errs[0].Code != "TOO_LARGE" {
		t.Errorf("Code: want TOO_LARGE got %q", errs[0].Code)
	}
}

func TestParseNearbyQuery_OperatorFilter(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lat=28.4595&lon=77.0266&operator=IGL")
	q, errs := station.ParseNearbyQuery(r, testCfg())
	if len(errs) > 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
	if q.OperatorSlug == nil || *q.OperatorSlug != "igl" {
		t.Errorf("OperatorSlug: want 'igl' (lowercased) got %v", q.OperatorSlug)
	}
}

func TestParseNearbyQuery_OpenNow(t *testing.T) {
	r := makeGETRequest("/v1/stations/nearby?lat=28.4595&lon=77.0266&open_now=true")
	q, _ := station.ParseNearbyQuery(r, testCfg())
	if !q.OpenNow {
		t.Error("expected OpenNow=true")
	}
}

// ─── ParseSearchQuery tests ───────────────────────────────────────────────────

func TestParseSearchQuery_Valid(t *testing.T) {
	r := makeGETRequest("/v1/stations/search?q=IGL+Sector")
	q, errs := station.ParseSearchQuery(r)
	if len(errs) > 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
	if !strings.Contains(q.Q, "IGL") {
		t.Errorf("Q: expected 'IGL' in %q", q.Q)
	}
}

func TestParseSearchQuery_TooShort(t *testing.T) {
	r := makeGETRequest("/v1/stations/search?q=I")
	_, errs := station.ParseSearchQuery(r)
	if len(errs) == 0 {
		t.Fatal("expected error for q shorter than 2 chars")
	}
	if errs[0].Code != "TOO_SHORT" {
		t.Errorf("Code: want TOO_SHORT got %q", errs[0].Code)
	}
}

// ─── ValidateCreateInput tests ────────────────────────────────────────────────

func TestValidateCreateInput_Valid(t *testing.T) {
	input := station.CreateStationInput{
		Name:               "Test Station",
		OperatorSlug:       "igl",
		Address:            "Test Address",
		City:               "Gurgaon",
		State:              "Haryana",
		Pincode:            "122001",
		Latitude:           28.4595,
		Longitude:          77.0266,
		OpeningTime:        &station.TimeOfDay{Hour: 6, Minute: 0},
		ClosingTime:        &station.TimeOfDay{Hour: 22, Minute: 0},
		Is24Hours:          false,
		SupportsCNG:        true,
		NumDispensers:      4,
		AvgFillTimeMinutes: 5,
	}
	errs := station.ValidateCreateInput(input)
	if len(errs) > 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
}

func TestValidateCreateInput_MissingName(t *testing.T) {
	input := station.CreateStationInput{
		OperatorSlug: "igl",
		Address:      "Test",
		City:         "Gurgaon",
		State:        "Haryana",
		Pincode:      "122001",
		Latitude:     28.4595,
		Longitude:    77.0266,
		OpeningTime:  &station.TimeOfDay{Hour: 6},
		ClosingTime:  &station.TimeOfDay{Hour: 22},
		NumDispensers: 1, AvgFillTimeMinutes: 1,
	}
	errs := station.ValidateCreateInput(input)
	if len(errs) == 0 {
		t.Fatal("expected error for missing name")
	}
	if errs[0].Field != "name" {
		t.Errorf("Field: want 'name' got %q", errs[0].Field)
	}
}

func TestValidateCreateInput_InvalidPincode(t *testing.T) {
	input := station.CreateStationInput{
		Name: "Test", OperatorSlug: "igl", Address: "Test",
		City: "Gurgaon", State: "Haryana",
		Pincode:      "0122001", // starts with 0
		Latitude:     28.4595, Longitude: 77.0266,
		OpeningTime:  &station.TimeOfDay{Hour: 6},
		ClosingTime:  &station.TimeOfDay{Hour: 22},
		NumDispensers: 1, AvgFillTimeMinutes: 1,
	}
	errs := station.ValidateCreateInput(input)
	found := false
	for _, e := range errs {
		if e.Field == "pincode" {
			found = true
		}
	}
	if !found {
		t.Error("expected pincode validation error")
	}
}

func TestValidateCreateInput_Missing24HourHours(t *testing.T) {
	input := station.CreateStationInput{
		Name: "Test", OperatorSlug: "igl", Address: "Test",
		City: "Gurgaon", State: "Haryana", Pincode: "122001",
		Latitude: 28.4595, Longitude: 77.0266,
		Is24Hours: false, // NOT 24h but no opening/closing times
		NumDispensers: 1, AvgFillTimeMinutes: 1,
	}
	errs := station.ValidateCreateInput(input)
	if len(errs) == 0 {
		t.Fatal("expected error for missing hours on non-24h station")
	}
	hasOpeningErr := false
	for _, e := range errs {
		if e.Field == "opening_time" {
			hasOpeningErr = true
		}
	}
	if !hasOpeningErr {
		t.Error("expected opening_time validation error")
	}
}

func TestValidateCreateInput_InvalidCoords(t *testing.T) {
	input := station.CreateStationInput{
		Name: "Test", OperatorSlug: "igl", Address: "Test",
		City: "Gurgaon", State: "Haryana", Pincode: "122001",
		Latitude:     200,   // invalid
		Longitude:    400,   // invalid
		Is24Hours:    true,
		NumDispensers: 1, AvgFillTimeMinutes: 1,
	}
	errs := station.ValidateCreateInput(input)
	if len(errs) < 2 {
		t.Errorf("expected 2+ coordinate errors, got %d", len(errs))
	}
}

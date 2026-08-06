package station

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

var pincodeRe = regexp.MustCompile(`^[1-9][0-9]{5}$`)

// ─── HTTP query param parsing helpers ─────────────────────────────────────────

// ParseNearbyQuery extracts and validates a NearbyQuery from HTTP query params.
func ParseNearbyQuery(r *http.Request, cfg struct{ MaxRadiusKm, DefaultRadiusKm float64; NearbyResultLimit int }) (NearbyQuery, []FieldError) {
	q := r.URL.Query()
	var errs []FieldError

	lat, err := requireFloat(q.Get("lat"), -90, 90)
	if err != nil {
		errs = append(errs, FieldError{Field: "lat", Code: "INVALID", Message: err.Error()})
	}

	lon, err := requireFloat(q.Get("lon"), -180, 180)
	if err != nil {
		errs = append(errs, FieldError{Field: "lon", Code: "INVALID", Message: err.Error()})
	}

	radiusKm := cfg.DefaultRadiusKm
	if r := q.Get("radius_km"); r != "" {
		v, err := strconv.ParseFloat(r, 64)
		if err != nil || v <= 0 {
			errs = append(errs, FieldError{Field: "radius_km", Code: "INVALID", Message: "must be a positive number"})
		} else if v > cfg.MaxRadiusKm {
			errs = append(errs, FieldError{Field: "radius_km", Code: "TOO_LARGE",
				Message: fmt.Sprintf("maximum allowed radius is %.0f km", cfg.MaxRadiusKm)})
		} else {
			radiusKm = v
		}
	}

	limit := 20
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			if v > cfg.NearbyResultLimit {
				v = cfg.NearbyResultLimit
			}
			limit = v
		}
	}

	offset := 0
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	sortBy := SortByDistance
	if s := q.Get("sort"); s == "name" {
		sortBy = SortByName
	}

	var operatorSlug *string
	if op := q.Get("operator"); op != "" {
		op = strings.ToLower(strings.TrimSpace(op))
		operatorSlug = &op
	}

	var supportsCNG *bool
	if cng := q.Get("supports_cng"); cng != "" {
		b := cng == "true" || cng == "1"
		supportsCNG = &b
	}

	openNow := q.Get("open_now") == "true"

	if len(errs) > 0 {
		return NearbyQuery{}, errs
	}

	return NearbyQuery{
		Lat:          lat,
		Lon:          lon,
		RadiusM:      radiusKm * 1000,
		OperatorSlug: operatorSlug,
		SupportsCNG:  supportsCNG,
		OpenNow:      openNow,
		SortBy:       sortBy,
		Limit:        limit,
		Offset:       offset,
	}, nil
}

// ParseListQuery extracts and validates a ListQuery from HTTP query params.
func ParseListQuery(r *http.Request) (ListQuery, []FieldError) {
	q := r.URL.Query()

	limit := 20
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	offset := 0
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	var city *string
	if c := strings.TrimSpace(q.Get("city")); c != "" {
		city = &c
	}

	var operatorSlug *string
	if op := strings.ToLower(strings.TrimSpace(q.Get("operator"))); op != "" {
		operatorSlug = &op
	}

	var supportsCNG *bool
	if cng := q.Get("supports_cng"); cng != "" {
		b := cng == "true" || cng == "1"
		supportsCNG = &b
	}

	return ListQuery{
		City:         city,
		OperatorSlug: operatorSlug,
		SupportsCNG:  supportsCNG,
		Limit:        limit,
		Offset:       offset,
	}, nil
}

// ParseSearchQuery extracts and validates a SearchQuery from HTTP query params.
func ParseSearchQuery(r *http.Request) (SearchQuery, []FieldError) {
	q := r.URL.Query()
	var errs []FieldError

	query := strings.TrimSpace(q.Get("q"))
	if len(query) < 2 {
		errs = append(errs, FieldError{Field: "q", Code: "TOO_SHORT", Message: "search query must be at least 2 characters"})
	}
	if len(errs) > 0 {
		return SearchQuery{}, errs
	}

	limit := 20
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	offset := 0
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	var city *string
	if c := strings.TrimSpace(q.Get("city")); c != "" {
		city = &c
	}

	return SearchQuery{Q: query, City: city, Limit: limit, Offset: offset}, nil
}

// ─── Request body validation ──────────────────────────────────────────────────

// ValidateCreateInput validates a CreateStationInput struct.
func ValidateCreateInput(input CreateStationInput) []FieldError {
	var errs []FieldError

	if strings.TrimSpace(input.Name) == "" {
		errs = append(errs, FieldError{Field: "name", Code: "REQUIRED", Message: "station name is required"})
	}
	if len(input.Name) > 200 {
		errs = append(errs, FieldError{Field: "name", Code: "TOO_LONG", Message: "name must be 200 characters or fewer"})
	}

	if strings.TrimSpace(input.OperatorSlug) == "" {
		errs = append(errs, FieldError{Field: "operator", Code: "REQUIRED", Message: "operator slug is required"})
	}

	if strings.TrimSpace(input.Address) == "" {
		errs = append(errs, FieldError{Field: "address", Code: "REQUIRED", Message: "address is required"})
	}

	if strings.TrimSpace(input.City) == "" {
		errs = append(errs, FieldError{Field: "city", Code: "REQUIRED", Message: "city is required"})
	}

	if strings.TrimSpace(input.State) == "" {
		errs = append(errs, FieldError{Field: "state", Code: "REQUIRED", Message: "state is required"})
	}

	if !pincodeRe.MatchString(input.Pincode) {
		errs = append(errs, FieldError{Field: "pincode", Code: "INVALID", Message: "pincode must be a valid 6-digit Indian postal code"})
	}

	if input.Latitude < -90 || input.Latitude > 90 {
		errs = append(errs, FieldError{Field: "latitude", Code: "INVALID", Message: "latitude must be between -90 and 90"})
	}
	if input.Longitude < -180 || input.Longitude > 180 {
		errs = append(errs, FieldError{Field: "longitude", Code: "INVALID", Message: "longitude must be between -180 and 180"})
	}

	if !input.Is24Hours {
		if input.OpeningTime == nil {
			errs = append(errs, FieldError{Field: "opening_time", Code: "REQUIRED", Message: "opening_time is required when is_24_hours is false"})
		}
		if input.ClosingTime == nil {
			errs = append(errs, FieldError{Field: "closing_time", Code: "REQUIRED", Message: "closing_time is required when is_24_hours is false"})
		}
	}

	if input.NumDispensers < 1 {
		errs = append(errs, FieldError{Field: "number_of_dispensing_units", Code: "INVALID", Message: "must be at least 1"})
	}
	if input.AvgFillTimeMinutes < 1 {
		errs = append(errs, FieldError{Field: "average_fill_time_minutes", Code: "INVALID", Message: "must be at least 1"})
	}

	return errs
}

// ─── FieldError ───────────────────────────────────────────────────────────────

// FieldError represents a single field-level validation failure.
// It maps directly to the RFC 7807 errors array.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func requireFloat(s string, min, max float64) (float64, error) {
	if s == "" {
		return 0, fmt.Errorf("required parameter is missing")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("must be a number")
	}
	if v < min || v > max {
		return 0, fmt.Errorf("must be between %.0f and %.0f", min, max)
	}
	return v, nil
}

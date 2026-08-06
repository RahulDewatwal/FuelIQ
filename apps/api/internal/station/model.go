// Package station contains the domain model, DTOs, repository interface,
// service, handler, and cache adapter for CNG station management.
package station

import (
	"time"

	"github.com/google/uuid"
)

// ─── Domain Model ─────────────────────────────────────────────────────────────

// Station is the core domain model returned by the repository.
// It is never exposed directly over HTTP — callers use DTOs.
type Station struct {
	ID          uuid.UUID
	Name        string
	OperatorID  int16
	OperatorSlug string
	OperatorName string
	Address     string
	City        string
	State       string
	Pincode     string
	Latitude    float64
	Longitude   float64
	OpeningTime *TimeOfDay // nil when Is24Hours = true
	ClosingTime *TimeOfDay
	Is24Hours   bool
	SupportsCNG bool
	NumDispensers      int
	AvgFillTimeMinutes int
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TimeOfDay represents a wall-clock time (hour + minute only).
// It maps from the SQL TIME column.
type TimeOfDay struct {
	Hour   int
	Minute int
}

// String formats the time as "HH:MM" for JSON and display.
func (t TimeOfDay) String() string {
	return formatTime(t.Hour, t.Minute)
}

// NearbyStation extends Station with a distance result from PostGIS.
type NearbyStation struct {
	Station
	DistanceM int // metres, computed by ST_Distance
}

// DistanceKm returns the distance rounded to 2 decimal places.
func (n NearbyStation) DistanceKm() float64 {
	return roundTo2(float64(n.DistanceM) / 1000.0)
}

// Operator is a resolved operator record.
type Operator struct {
	ID   int16
	Slug string
	Name string
}

// ─── Input Types ──────────────────────────────────────────────────────────────

// NearbyQuery holds the validated parameters for a nearby search.
type NearbyQuery struct {
	Lat          float64
	Lon          float64
	RadiusM      float64  // converted from km in service layer
	OperatorSlug *string
	SupportsCNG  *bool
	OpenNow      bool
	SortBy       SortField
	Limit        int
	Offset       int
}

type SortField string

const (
	SortByDistance SortField = "distance"
	SortByName     SortField = "name"
)

// ListQuery holds validated parameters for the paginated list endpoint.
type ListQuery struct {
	City         *string
	OperatorSlug *string
	SupportsCNG  *bool
	Limit        int
	Offset       int
}

// SearchQuery holds validated parameters for the text search endpoint.
type SearchQuery struct {
	Q      string
	City   *string
	Limit  int
	Offset int
}

// CreateStationInput holds validated data for creating a station.
// All fields are required unless marked optional.
type CreateStationInput struct {
	Name                string
	OperatorSlug        string
	Address             string
	City                string
	State               string
	Pincode             string
	Latitude            float64
	Longitude           float64
	OpeningTime         *TimeOfDay // nil when Is24Hours = true
	ClosingTime         *TimeOfDay
	Is24Hours           bool
	SupportsCNG         bool
	NumDispensers       int
	AvgFillTimeMinutes  int
}

// UpdateStationInput holds optional update fields.
// A nil pointer means "do not change this field".
type UpdateStationInput struct {
	Name                *string
	Address             *string
	City                *string
	State               *string
	Pincode             *string
	Latitude            *float64
	Longitude           *float64
	OpeningTime         *TimeOfDay
	ClosingTime         *TimeOfDay
	Is24Hours           *bool
	SupportsCNG         *bool
	NumDispensers       *int
	AvgFillTimeMinutes  *int
}

// ─── Output / Response Types ──────────────────────────────────────────────────

// StationResponse is the JSON representation of a single station.
type StationResponse struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Operator    OperatorResponse  `json:"operator"`
	Address     string            `json:"address"`
	City        string            `json:"city"`
	State       string            `json:"state"`
	Pincode     string            `json:"pincode"`
	Coordinates CoordinatesJSON   `json:"coordinates"`
	OpeningTime *string           `json:"opening_time,omitempty"` // "HH:MM"
	ClosingTime *string           `json:"closing_time,omitempty"`
	Is24Hours   bool              `json:"is_24_hours"`
	SupportsCNG bool              `json:"supports_cng"`
	NumDispensers      int        `json:"number_of_dispensing_units"`
	AvgFillTimeMinutes int        `json:"average_fill_time_minutes"`
	IsActive    bool              `json:"is_active"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// NearbyStationResponse extends StationResponse with distance.
type NearbyStationResponse struct {
	StationResponse
	DistanceM  int     `json:"distance_m"`
	DistanceKm float64 `json:"distance_km"`
	IsOpen     bool    `json:"is_open"`
}

// OperatorResponse is the embedded operator object in responses.
type OperatorResponse struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CoordinatesJSON is the lat/lon pair in responses.
type CoordinatesJSON struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// StationListResponse wraps a page of stations with pagination metadata.
type StationListResponse struct {
	Data       []StationResponse `json:"data"`
	Total      int64             `json:"total"`
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	HasMore    bool              `json:"has_more"`
}

// NearbyListResponse wraps nearby results.
type NearbyListResponse struct {
	Data    []NearbyStationResponse `json:"data"`
	Count   int                     `json:"count"`
	Radius  float64                 `json:"radius_km"`
}

// ─── Conversion helpers ───────────────────────────────────────────────────────

// ToResponse converts a Station domain model to its JSON response DTO.
func ToResponse(s Station) StationResponse {
	r := StationResponse{
		ID:   s.ID.String(),
		Name: s.Name,
		Operator: OperatorResponse{
			Slug: s.OperatorSlug,
			Name: s.OperatorName,
		},
		Address:     s.Address,
		City:        s.City,
		State:       s.State,
		Pincode:     s.Pincode,
		Coordinates: CoordinatesJSON{Lat: s.Latitude, Lon: s.Longitude},
		Is24Hours:   s.Is24Hours,
		SupportsCNG: s.SupportsCNG,
		NumDispensers:       s.NumDispensers,
		AvgFillTimeMinutes: s.AvgFillTimeMinutes,
		IsActive:  s.IsActive,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
	if s.OpeningTime != nil {
		t := s.OpeningTime.String()
		r.OpeningTime = &t
	}
	if s.ClosingTime != nil {
		t := s.ClosingTime.String()
		r.ClosingTime = &t
	}
	return r
}

// ToNearbyResponse converts a NearbyStation to its JSON DTO with open status.
func ToNearbyResponse(n NearbyStation) NearbyStationResponse {
	return NearbyStationResponse{
		StationResponse: ToResponse(n.Station),
		DistanceM:       n.DistanceM,
		DistanceKm:      n.DistanceKm(),
		IsOpen:          IsOpenNow(n.Station),
	}
}

// IsOpenNow returns true if the station is currently open in IST.
func IsOpenNow(s Station) bool {
	if s.Is24Hours {
		return true
	}
	if s.OpeningTime == nil || s.ClosingTime == nil {
		return false
	}

	ist := time.FixedZone("IST", 5*60*60+30*60)
	now := time.Now().In(ist)
	cur := now.Hour()*60 + now.Minute()
	open := s.OpeningTime.Hour*60 + s.OpeningTime.Minute
	close := s.ClosingTime.Hour*60 + s.ClosingTime.Minute

	if close > open {
		// Normal day: 06:00 – 22:00
		return cur >= open && cur < close
	}
	// Overnight: 22:00 – 06:00 (close < open)
	return cur >= open || cur < close
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func formatTime(h, m int) string {
	return padTwo(h) + ":" + padTwo(m)
}

func padTwo(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := make([]byte, 0, 3)
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func roundTo2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}

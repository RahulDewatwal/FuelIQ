package station

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	apierrors "github.com/RahulDewatwal/fueliq/api/internal/errors"
	"github.com/RahulDewatwal/fueliq/api/internal/middleware"
)

// ─── Service interface (for handler testability) ───────────────────────────────

// StationServicer is the subset of StationService used by the handler.
// Defining an interface here lets tests inject a mock without a real DB/Redis.
type StationServicer interface {
	GetByID(ctx context.Context, id uuid.UUID) (*StationResponse, error)
	List(ctx context.Context, q ListQuery) (*StationListResponse, error)
	Nearby(ctx context.Context, q NearbyQuery) (*NearbyListResponse, error)
	Search(ctx context.Context, q SearchQuery) (*StationListResponse, error)
	Create(ctx context.Context, input CreateStationInput) (*StationResponse, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateStationInput) (*StationResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ─── Handler ─────────────────────────────────────────────────────────────────

// StationHandler handles all /v1/stations HTTP routes.
type StationHandler struct {
	svc StationServicer
	cfg handlerConfig
	log *zap.Logger
}

type handlerConfig struct {
	MaxRadiusKm       float64
	DefaultRadiusKm   float64
	NearbyResultLimit int
}

// NewStationHandler creates a StationHandler.
func NewStationHandler(svc StationServicer, maxRadiusKm, defaultRadiusKm float64, nearbyLimit int, log *zap.Logger) *StationHandler {
	return &StationHandler{
		svc: svc,
		cfg: handlerConfig{
			MaxRadiusKm:       maxRadiusKm,
			DefaultRadiusKm:   defaultRadiusKm,
			NearbyResultLimit: nearbyLimit,
		},
		log: log,
	}
}

// ─── GET /v1/stations ─────────────────────────────────────────────────────────

// List returns a paginated, filterable list of active stations.
// Public endpoint — no auth required.
//
// Query: city, operator, supports_cng, limit, offset
func (h *StationHandler) List(w http.ResponseWriter, r *http.Request) {
	q, fieldErrs := ParseListQuery(r)
	if len(fieldErrs) > 0 {
		writeValidation(w, r, fieldErrs)
		return
	}

	result, err := h.svc.List(r.Context(), q)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// ─── GET /v1/stations/nearby ──────────────────────────────────────────────────

// Nearby performs a spatial search around the client's coordinates.
// Public endpoint — no auth required.
//
// Query: lat (required), lon (required), radius_km, operator, supports_cng,
//
//	open_now, sort (distance|name), limit, offset
func (h *StationHandler) Nearby(w http.ResponseWriter, r *http.Request) {
	q, fieldErrs := ParseNearbyQuery(r, struct {
		MaxRadiusKm, DefaultRadiusKm float64
		NearbyResultLimit            int
	}{h.cfg.MaxRadiusKm, h.cfg.DefaultRadiusKm, h.cfg.NearbyResultLimit})
	if len(fieldErrs) > 0 {
		writeValidation(w, r, fieldErrs)
		return
	}

	result, err := h.svc.Nearby(r.Context(), q)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// ─── GET /v1/stations/search ──────────────────────────────────────────────────

// Search performs a text search across station names, addresses, and cities.
// Public endpoint — no auth required.
//
// Query: q (required, min 2 chars), city, limit, offset
func (h *StationHandler) Search(w http.ResponseWriter, r *http.Request) {
	q, fieldErrs := ParseSearchQuery(r)
	if len(fieldErrs) > 0 {
		writeValidation(w, r, fieldErrs)
		return
	}

	result, err := h.svc.Search(r.Context(), q)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// ─── GET /v1/stations/{id} ────────────────────────────────────────────────────

// GetByID returns a single station.
// Public endpoint — no auth required.
func (h *StationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}

	station, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusNotFound, "station-not-found", "Not Found", "Station not found")
			return
		}
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, station)
}

// ─── POST /v1/stations ───────────────────────────────────────────────────────

// Create adds a new station. Requires ADMIN role.
//
// Request body: CreateStationRequest JSON
// Response: StationResponse JSON with 201 Created
func (h *StationHandler) Create(w http.ResponseWriter, r *http.Request) {
	_ = middleware.GetClaims(r.Context()) // claims already validated by RBAC middleware

	var body createStationRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apierrors.WriteError(w, r, http.StatusBadRequest, "invalid-json", "Bad Request", "request body is not valid JSON")
		return
	}

	input := body.toInput()
	if fieldErrs := ValidateCreateInput(input); len(fieldErrs) > 0 {
		writeValidation(w, r, fieldErrs)
		return
	}

	station, err := h.svc.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrDuplicate) {
			apierrors.WriteError(w, r, http.StatusConflict, "duplicate-station",
				"Conflict", "A station with this name already exists at this location")
			return
		}
		if errors.Is(err, ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusBadRequest, "invalid-operator",
				"Bad Request", "Unknown operator slug")
			return
		}
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, station)
}

// ─── PATCH /v1/stations/{id} ─────────────────────────────────────────────────

// Update applies partial changes to a station. Requires ADMIN role.
func (h *StationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}

	var body updateStationRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apierrors.WriteError(w, r, http.StatusBadRequest, "invalid-json", "Bad Request", "request body is not valid JSON")
		return
	}

	input := body.toInput()

	station, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusNotFound, "station-not-found", "Not Found", "Station not found")
			return
		}
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, station)
}

// ─── DELETE /v1/stations/{id} ────────────────────────────────────────────────

// Delete soft-deletes a station. Requires ADMIN role.
func (h *StationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			apierrors.WriteError(w, r, http.StatusNotFound, "station-not-found", "Not Found", "Station not found")
			return
		}
		writeInternalError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Request body types ───────────────────────────────────────────────────────

type timeOfDayJSON struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

func (t *timeOfDayJSON) toTimeOfDay() *TimeOfDay {
	if t == nil {
		return nil
	}
	return &TimeOfDay{Hour: t.Hour, Minute: t.Minute}
}

type createStationRequest struct {
	Name                string         `json:"name"`
	Operator            string         `json:"operator"`
	Address             string         `json:"address"`
	City                string         `json:"city"`
	State               string         `json:"state"`
	Pincode             string         `json:"pincode"`
	Latitude            float64        `json:"latitude"`
	Longitude           float64        `json:"longitude"`
	OpeningTime         *timeOfDayJSON `json:"opening_time"`
	ClosingTime         *timeOfDayJSON `json:"closing_time"`
	Is24Hours           bool           `json:"is_24_hours"`
	SupportsCNG         bool           `json:"supports_cng"`
	NumDispensers       int            `json:"number_of_dispensing_units"`
	AvgFillTimeMinutes  int            `json:"average_fill_time_minutes"`
}

func (req createStationRequest) toInput() CreateStationInput {
	return CreateStationInput{
		Name:               req.Name,
		OperatorSlug:       req.Operator,
		Address:            req.Address,
		City:               req.City,
		State:              req.State,
		Pincode:            req.Pincode,
		Latitude:           req.Latitude,
		Longitude:          req.Longitude,
		OpeningTime:        req.OpeningTime.toTimeOfDay(),
		ClosingTime:        req.ClosingTime.toTimeOfDay(),
		Is24Hours:          req.Is24Hours,
		SupportsCNG:        req.SupportsCNG,
		NumDispensers:      req.NumDispensers,
		AvgFillTimeMinutes: req.AvgFillTimeMinutes,
	}
}

type updateStationRequest struct {
	Name               *string        `json:"name"`
	Address            *string        `json:"address"`
	City               *string        `json:"city"`
	State              *string        `json:"state"`
	Pincode            *string        `json:"pincode"`
	Latitude           *float64       `json:"latitude"`
	Longitude          *float64       `json:"longitude"`
	OpeningTime        *timeOfDayJSON `json:"opening_time"`
	ClosingTime        *timeOfDayJSON `json:"closing_time"`
	Is24Hours          *bool          `json:"is_24_hours"`
	SupportsCNG        *bool          `json:"supports_cng"`
	NumDispensers      *int           `json:"number_of_dispensing_units"`
	AvgFillTimeMinutes *int           `json:"average_fill_time_minutes"`
}

func (req updateStationRequest) toInput() UpdateStationInput {
	return UpdateStationInput{
		Name:               req.Name,
		Address:            req.Address,
		City:               req.City,
		State:              req.State,
		Pincode:            req.Pincode,
		Latitude:           req.Latitude,
		Longitude:          req.Longitude,
		OpeningTime:        req.OpeningTime.toTimeOfDay(),
		ClosingTime:        req.ClosingTime.toTimeOfDay(),
		Is24Hours:          req.Is24Hours,
		SupportsCNG:        req.SupportsCNG,
		NumDispensers:      req.NumDispensers,
		AvgFillTimeMinutes: req.AvgFillTimeMinutes,
	}
}

// ─── Response helpers ─────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeValidation(w http.ResponseWriter, r *http.Request, errs []FieldError) {
	type validationError struct {
		Type     string       `json:"type"`
		Title    string       `json:"title"`
		Status   int          `json:"status"`
		Instance string       `json:"instance"`
		TraceID  string       `json:"trace_id,omitempty"`
		Errors   []FieldError `json:"errors"`
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(validationError{
		Type:     "https://api.fueliq.in/errors/validation",
		Title:    "Validation Error",
		Status:   http.StatusBadRequest,
		Instance: r.URL.Path,
		TraceID:  r.Header.Get("X-Request-ID"),
		Errors:   errs,
	})
}

func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	apierrors.WriteError(w, r, http.StatusInternalServerError, "internal",
		"Internal Server Error", "An unexpected error occurred")
}

// parseUUIDParam extracts and parses a chi URL param as a UUID.
// Returns (uuid, true) on success; writes a 400 error and returns (zero, false) on failure.
func parseUUIDParam(w http.ResponseWriter, r *http.Request, param string) (uuid.UUID, bool) {
	raw := chi.URLParam(r, param)
	id, err := uuid.Parse(raw)
	if err != nil {
		apierrors.WriteError(w, r, http.StatusBadRequest, "invalid-id",
			"Bad Request", "id must be a valid UUID")
		return uuid.UUID{}, false
	}
	return id, true
}

// Ensure time package is used (via ToResponse → time.Time fields).
var _ = time.Now

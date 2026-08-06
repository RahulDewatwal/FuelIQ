package station

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sentinel error — mirrors repository pattern from Milestone 1.
var ErrNotFound = errors.New("station: not found")

// PostgresStationRepository implements StationRepository using raw pgx queries.
// We use pgx directly (not sqlc-generated code) here because:
//   - The NearbySearch query requires GEOGRAPHY parameters that sqlc cannot
//     fully type-check without a live database.
//   - This keeps the spatial logic explicit and auditable.
//
// All SQL is defined as package-level constants in queries.go (same package),
// ensuring no SQL is scattered across Go files.
type PostgresStationRepository struct {
	db *pgxpool.Pool
}

// NewPostgresStationRepository creates a new repository backed by pgxpool.
func NewPostgresStationRepository(db *pgxpool.Pool) StationRepository {
	return &PostgresStationRepository{db: db}
}

// ─── SQL constants ────────────────────────────────────────────────────────────
// All SQL lives here. No SQL in service or handler layers.

const sqlGetByID = `
SELECT
    s.id, s.name, s.operator_id,
    o.slug AS operator_slug, o.name AS operator_name,
    s.address, s.city, s.state, s.pincode,
    s.latitude, s.longitude,
    s.opening_time, s.closing_time, s.is_24_hours,
    s.supports_cng, s.number_of_dispensing_units, s.average_fill_time_minutes,
    s.is_active, s.created_at, s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.id = $1 AND s.is_active = true`

const sqlList = `
SELECT
    s.id, s.name, s.operator_id,
    o.slug AS operator_slug, o.name AS operator_name,
    s.address, s.city, s.state, s.pincode,
    s.latitude, s.longitude,
    s.opening_time, s.closing_time, s.is_24_hours,
    s.supports_cng, s.number_of_dispensing_units, s.average_fill_time_minutes,
    s.is_active, s.created_at, s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.is_active = true
    AND ($1::VARCHAR IS NULL OR s.city ILIKE $1)
    AND ($2::VARCHAR IS NULL OR o.slug = $2)
    AND ($3::BOOLEAN IS NULL OR s.supports_cng = $3)
ORDER BY s.name ASC
LIMIT $4 OFFSET $5`

const sqlCount = `
SELECT COUNT(*) FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.is_active = true
    AND ($1::VARCHAR IS NULL OR s.city ILIKE $1)
    AND ($2::VARCHAR IS NULL OR o.slug = $2)
    AND ($3::BOOLEAN IS NULL OR s.supports_cng = $3)`

const sqlNearby = `
SELECT
    s.id, s.name, s.operator_id,
    o.slug AS operator_slug, o.name AS operator_name,
    s.address, s.city, s.state, s.pincode,
    s.latitude, s.longitude,
    s.opening_time, s.closing_time, s.is_24_hours,
    s.supports_cng, s.number_of_dispensing_units, s.average_fill_time_minutes,
    s.is_active, s.created_at, s.updated_at,
    ROUND(ST_Distance(
        s.geolocation,
        ST_MakePoint($2, $1)::GEOGRAPHY
    )::NUMERIC, 0)::INTEGER AS distance_m
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.is_active = true
    AND ST_DWithin(s.geolocation, ST_MakePoint($2, $1)::GEOGRAPHY, $3)
    AND ($4::VARCHAR IS NULL OR o.slug = $4)
    AND ($5::BOOLEAN IS NULL OR s.supports_cng = $5)
ORDER BY distance_m ASC
LIMIT $6 OFFSET $7`

const sqlSearch = `
SELECT
    s.id, s.name, s.operator_id,
    o.slug AS operator_slug, o.name AS operator_name,
    s.address, s.city, s.state, s.pincode,
    s.latitude, s.longitude,
    s.opening_time, s.closing_time, s.is_24_hours,
    s.supports_cng, s.number_of_dispensing_units, s.average_fill_time_minutes,
    s.is_active, s.created_at, s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.is_active = true
    AND (s.name ILIKE '%' || $1 || '%' OR s.address ILIKE '%' || $1 || '%' OR s.city ILIKE '%' || $1 || '%')
    AND ($2::VARCHAR IS NULL OR s.city ILIKE $2)
ORDER BY s.name ASC
LIMIT $3 OFFSET $4`

const sqlSearchCount = `
SELECT COUNT(*) FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.is_active = true
    AND (s.name ILIKE '%' || $1 || '%' OR s.address ILIKE '%' || $1 || '%' OR s.city ILIKE '%' || $1 || '%')
    AND ($2::VARCHAR IS NULL OR s.city ILIKE $2)`

const sqlCreate = `
INSERT INTO stations (
    name, operator_id, address, city, state, pincode,
    geolocation, latitude, longitude,
    opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes
) VALUES (
    $1, $2, $3, $4, $5, $6,
    ST_MakePoint($8, $7)::GEOGRAPHY, $7, $8,
    $9, $10, $11,
    $12, $13, $14
)
RETURNING id, name, operator_id, address, city, state, pincode,
    latitude, longitude, opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes,
    is_active, created_at, updated_at`

const sqlUpdate = `
UPDATE stations SET
    name                       = COALESCE($2, name),
    address                    = COALESCE($3, address),
    city                       = COALESCE($4, city),
    state                      = COALESCE($5, state),
    pincode                    = COALESCE($6, pincode),
    geolocation                = CASE
                                     WHEN $7::NUMERIC IS NOT NULL AND $8::NUMERIC IS NOT NULL
                                     THEN ST_MakePoint($8, $7)::GEOGRAPHY
                                     ELSE geolocation
                                 END,
    latitude                   = COALESCE($7, latitude),
    longitude                  = COALESCE($8, longitude),
    opening_time               = COALESCE($9,  opening_time),
    closing_time               = COALESCE($10, closing_time),
    is_24_hours                = COALESCE($11, is_24_hours),
    supports_cng               = COALESCE($12, supports_cng),
    number_of_dispensing_units = COALESCE($13, number_of_dispensing_units),
    average_fill_time_minutes  = COALESCE($14, average_fill_time_minutes)
WHERE id = $1 AND is_active = true
RETURNING id, name, operator_id, address, city, state, pincode,
    latitude, longitude, opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes,
    is_active, created_at, updated_at`

const sqlSoftDelete = `UPDATE stations SET is_active = false WHERE id = $1`

const sqlGetOperatorBySlug = `SELECT id, slug, name FROM station_operators WHERE slug = $1`

const sqlExistsNearby = `
SELECT EXISTS(
    SELECT 1 FROM stations
    WHERE is_active = true
        AND name = $1
        AND ST_DWithin(geolocation, ST_MakePoint($3, $2)::GEOGRAPHY, $4)
)`

// ─── GetByID ──────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) GetByID(ctx context.Context, id uuid.UUID) (*Station, error) {
	row := r.db.QueryRow(ctx, sqlGetByID, id)
	s, err := scanStation(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("station: GetByID: %w", err)
	}
	return s, nil
}

// ─── List ─────────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) List(ctx context.Context, q ListQuery) ([]Station, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, sqlCount, q.City, q.OperatorSlug, q.SupportsCNG).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("station: List count: %w", err)
	}

	rows, err := r.db.Query(ctx, sqlList, q.City, q.OperatorSlug, q.SupportsCNG, q.Limit, q.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("station: List query: %w", err)
	}
	defer rows.Close()

	stations, err := collectStations(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("station: List scan: %w", err)
	}
	return stations, total, nil
}

// ─── Nearby ───────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) Nearby(ctx context.Context, q NearbyQuery) ([]NearbyStation, error) {
	rows, err := r.db.Query(ctx, sqlNearby,
		q.Lat, q.Lon, q.RadiusM,
		q.OperatorSlug, q.SupportsCNG,
		q.Limit, q.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("station: Nearby query: %w", err)
	}
	defer rows.Close()

	var result []NearbyStation
	for rows.Next() {
		var s Station
		var distM int
		if err := scanStationWithDistance(rows, &s, &distM); err != nil {
			return nil, fmt.Errorf("station: Nearby scan: %w", err)
		}
		result = append(result, NearbyStation{Station: s, DistanceM: distM})
	}
	return result, rows.Err()
}

// ─── Search ───────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) Search(ctx context.Context, q SearchQuery) ([]Station, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, sqlSearchCount, q.Q, q.City).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("station: Search count: %w", err)
	}

	rows, err := r.db.Query(ctx, sqlSearch, q.Q, q.City, q.Limit, q.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("station: Search query: %w", err)
	}
	defer rows.Close()

	stations, err := collectStations(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("station: Search scan: %w", err)
	}
	return stations, total, nil
}

// ─── Create ───────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) Create(ctx context.Context, input CreateStationInput) (*Station, error) {
	op, err := r.GetOperatorBySlug(ctx, input.OperatorSlug)
	if err != nil {
		return nil, fmt.Errorf("station: Create resolve operator: %w", err)
	}

	openTime := timeOfDayToPgtype(input.OpeningTime)
	closeTime := timeOfDayToPgtype(input.ClosingTime)

	row := r.db.QueryRow(ctx, sqlCreate,
		input.Name,
		op.ID,
		input.Address,
		input.City,
		input.State,
		input.Pincode,
		input.Latitude,
		input.Longitude,
		openTime,
		closeTime,
		input.Is24Hours,
		input.SupportsCNG,
		input.NumDispensers,
		input.AvgFillTimeMinutes,
	)

	s, err := scanStationNoOperator(row)
	if err != nil {
		return nil, fmt.Errorf("station: Create scan: %w", err)
	}
	s.OperatorID = op.ID
	s.OperatorSlug = op.Slug
	s.OperatorName = op.Name
	return s, nil
}

// ─── Update ───────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) Update(ctx context.Context, id uuid.UUID, input UpdateStationInput) (*Station, error) {
	// Resolve the current operator name for the response (we don't update it here).
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	openTime := timeOfDayToPgtype(input.OpeningTime)
	closeTime := timeOfDayToPgtype(input.ClosingTime)

	row := r.db.QueryRow(ctx, sqlUpdate,
		id,
		input.Name,
		input.Address,
		input.City,
		input.State,
		input.Pincode,
		input.Latitude,
		input.Longitude,
		openTime,
		closeTime,
		input.Is24Hours,
		input.SupportsCNG,
		input.NumDispensers,
		input.AvgFillTimeMinutes,
	)

	s, err := scanStationNoOperator(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("station: Update scan: %w", err)
	}
	s.OperatorID = existing.OperatorID
	s.OperatorSlug = existing.OperatorSlug
	s.OperatorName = existing.OperatorName
	return s, nil
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, sqlSoftDelete, id)
	return err
}

// ─── Operator ─────────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) GetOperatorBySlug(ctx context.Context, slug string) (*Operator, error) {
	var op Operator
	err := r.db.QueryRow(ctx, sqlGetOperatorBySlug, slug).Scan(&op.ID, &op.Slug, &op.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("station: GetOperatorBySlug: %w", err)
	}
	return &op, nil
}

// ─── ExistsNearby ─────────────────────────────────────────────────────────────

func (r *PostgresStationRepository) ExistsNearby(ctx context.Context, name string, lat, lon, radiusM float64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, sqlExistsNearby, name, lat, lon, radiusM).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("station: ExistsNearby: %w", err)
	}
	return exists, nil
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scanner interface {
	Scan(dest ...any) error
}

func scanStation(row scanner) (*Station, error) {
	var s Station
	var openT, closeT pgtype.Time
	var latStr, lonStr string

	err := row.Scan(
		&s.ID, &s.Name, &s.OperatorID,
		&s.OperatorSlug, &s.OperatorName,
		&s.Address, &s.City, &s.State, &s.Pincode,
		&latStr, &lonStr,
		&openT, &closeT, &s.Is24Hours,
		&s.SupportsCNG, &s.NumDispensers, &s.AvgFillTimeMinutes,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	s.Latitude = mustParseFloat(latStr)
	s.Longitude = mustParseFloat(lonStr)
	s.OpeningTime = pgtypeTimeToTimeOfDay(openT)
	s.ClosingTime = pgtypeTimeToTimeOfDay(closeT)
	return &s, nil
}

func scanStationNoOperator(row scanner) (*Station, error) {
	var s Station
	var openT, closeT pgtype.Time
	var latStr, lonStr string

	err := row.Scan(
		&s.ID, &s.Name, &s.OperatorID,
		&s.Address, &s.City, &s.State, &s.Pincode,
		&latStr, &lonStr,
		&openT, &closeT, &s.Is24Hours,
		&s.SupportsCNG, &s.NumDispensers, &s.AvgFillTimeMinutes,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	s.Latitude = mustParseFloat(latStr)
	s.Longitude = mustParseFloat(lonStr)
	s.OpeningTime = pgtypeTimeToTimeOfDay(openT)
	s.ClosingTime = pgtypeTimeToTimeOfDay(closeT)
	return &s, nil
}

func scanStationWithDistance(rows pgx.Rows, s *Station, distM *int) error {
	var openT, closeT pgtype.Time
	var latStr, lonStr string

	err := rows.Scan(
		&s.ID, &s.Name, &s.OperatorID,
		&s.OperatorSlug, &s.OperatorName,
		&s.Address, &s.City, &s.State, &s.Pincode,
		&latStr, &lonStr,
		&openT, &closeT, &s.Is24Hours,
		&s.SupportsCNG, &s.NumDispensers, &s.AvgFillTimeMinutes,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
		distM,
	)
	if err != nil {
		return err
	}
	s.Latitude = mustParseFloat(latStr)
	s.Longitude = mustParseFloat(lonStr)
	s.OpeningTime = pgtypeTimeToTimeOfDay(openT)
	s.ClosingTime = pgtypeTimeToTimeOfDay(closeT)
	return nil
}

func collectStations(rows pgx.Rows) ([]Station, error) {
	var result []Station
	for rows.Next() {
		s, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *s)
	}
	return result, rows.Err()
}

// ─── Type conversion helpers ──────────────────────────────────────────────────

func pgtypeTimeToTimeOfDay(t pgtype.Time) *TimeOfDay {
	if !t.Valid {
		return nil
	}
	// pgtype.Time stores microseconds since midnight.
	totalSec := t.Microseconds / 1_000_000
	return &TimeOfDay{
		Hour:   int(totalSec / 3600),
		Minute: int((totalSec % 3600) / 60),
	}
}

func timeOfDayToPgtype(t *TimeOfDay) pgtype.Time {
	if t == nil {
		return pgtype.Time{Valid: false}
	}
	us := int64(t.Hour)*3600*1_000_000 + int64(t.Minute)*60*1_000_000
	return pgtype.Time{Microseconds: us, Valid: true}
}

func mustParseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// Ensure time.Time implements the unused import guard.
var _ = time.Now

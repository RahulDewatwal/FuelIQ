-- internal/db/queries/stations.sql
-- All station queries used by the sqlc-generated repository.
-- Spatial operations (ST_DWithin, ST_Distance, ST_MakePoint) run entirely in
-- PostgreSQL + PostGIS — Go code never performs distance arithmetic.
-- ──────────────────────────────────────────────────────────────────────────────

-- ─── Reads ────────────────────────────────────────────────────────────────────

-- name: GetStationByID :one
SELECT
    s.id,
    s.name,
    s.operator_id,
    o.slug  AS operator_slug,
    o.name  AS operator_name,
    s.address,
    s.city,
    s.state,
    s.pincode,
    s.latitude,
    s.longitude,
    s.opening_time,
    s.closing_time,
    s.is_24_hours,
    s.supports_cng,
    s.number_of_dispensing_units,
    s.average_fill_time_minutes,
    s.is_active,
    s.created_at,
    s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.id = $1 AND s.is_active = true;

-- name: GetStationByIDAdmin :one
-- Admin variant — returns soft-deleted stations too.
SELECT
    s.id,
    s.name,
    s.operator_id,
    o.slug  AS operator_slug,
    o.name  AS operator_name,
    s.address,
    s.city,
    s.state,
    s.pincode,
    s.latitude,
    s.longitude,
    s.opening_time,
    s.closing_time,
    s.is_24_hours,
    s.supports_cng,
    s.number_of_dispensing_units,
    s.average_fill_time_minutes,
    s.is_active,
    s.created_at,
    s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE s.id = $1;

-- name: ListStations :many
-- Paginated list with optional filters.
SELECT
    s.id,
    s.name,
    s.operator_id,
    o.slug  AS operator_slug,
    o.name  AS operator_name,
    s.address,
    s.city,
    s.state,
    s.pincode,
    s.latitude,
    s.longitude,
    s.opening_time,
    s.closing_time,
    s.is_24_hours,
    s.supports_cng,
    s.number_of_dispensing_units,
    s.average_fill_time_minutes,
    s.is_active,
    s.created_at,
    s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE
    s.is_active = true
    AND ($1::VARCHAR IS NULL OR s.city ILIKE $1)
    AND ($2::VARCHAR IS NULL OR o.slug = $2)
    AND ($3::BOOLEAN IS NULL OR s.supports_cng = $3)
ORDER BY s.name ASC
LIMIT  $4
OFFSET $5;

-- name: CountStations :one
SELECT COUNT(*) FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE
    s.is_active = true
    AND ($1::VARCHAR IS NULL OR s.city ILIKE $1)
    AND ($2::VARCHAR IS NULL OR o.slug = $2)
    AND ($3::BOOLEAN IS NULL OR s.supports_cng = $3);

-- name: NearbyStations :many
-- Spatial nearby search.
-- $1 = lat, $2 = lon (user position)
-- $3 = radius_m (metres)
-- $4 = operator slug filter (NULL = all)
-- $5 = supports_cng filter (NULL = all)
-- $6 = limit
-- $7 = offset
SELECT
    s.id,
    s.name,
    s.operator_id,
    o.slug  AS operator_slug,
    o.name  AS operator_name,
    s.address,
    s.city,
    s.state,
    s.pincode,
    s.latitude,
    s.longitude,
    s.opening_time,
    s.closing_time,
    s.is_24_hours,
    s.supports_cng,
    s.number_of_dispensing_units,
    s.average_fill_time_minutes,
    s.is_active,
    s.created_at,
    s.updated_at,
    ROUND(
        ST_Distance(
            s.geolocation,
            ST_MakePoint($2, $1)::GEOGRAPHY
        )::NUMERIC, 0
    )::INTEGER AS distance_m
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE
    s.is_active = true
    AND ST_DWithin(
            s.geolocation,
            ST_MakePoint($2, $1)::GEOGRAPHY,
            $3
        )
    AND ($4::VARCHAR  IS NULL OR o.slug       = $4)
    AND ($5::BOOLEAN  IS NULL OR s.supports_cng = $5)
ORDER BY distance_m ASC
LIMIT  $6
OFFSET $7;

-- name: SearchStations :many
-- Full-text search on name and address.
SELECT
    s.id,
    s.name,
    s.operator_id,
    o.slug  AS operator_slug,
    o.name  AS operator_name,
    s.address,
    s.city,
    s.state,
    s.pincode,
    s.latitude,
    s.longitude,
    s.opening_time,
    s.closing_time,
    s.is_24_hours,
    s.supports_cng,
    s.number_of_dispensing_units,
    s.average_fill_time_minutes,
    s.is_active,
    s.created_at,
    s.updated_at
FROM stations s
JOIN station_operators o ON o.id = s.operator_id
WHERE
    s.is_active = true
    AND (
        s.name    ILIKE '%' || $1 || '%'
        OR s.address ILIKE '%' || $1 || '%'
        OR s.city    ILIKE '%' || $1 || '%'
    )
    AND ($2::VARCHAR IS NULL OR s.city ILIKE $2)
ORDER BY s.name ASC
LIMIT  $3
OFFSET $4;

-- name: GetOperatorBySlug :one
SELECT id, slug, name, created_at FROM station_operators WHERE slug = $1;

-- name: ListOperators :many
SELECT id, slug, name, created_at FROM station_operators ORDER BY name ASC;

-- ─── Writes ───────────────────────────────────────────────────────────────────

-- name: CreateStation :one
INSERT INTO stations (
    name,
    operator_id,
    address,
    city,
    state,
    pincode,
    geolocation,
    latitude,
    longitude,
    opening_time,
    closing_time,
    is_24_hours,
    supports_cng,
    number_of_dispensing_units,
    average_fill_time_minutes
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    ST_MakePoint($8, $7)::GEOGRAPHY,  -- ST_MakePoint(lon, lat)
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14
)
RETURNING
    id, name, operator_id, address, city, state, pincode,
    latitude, longitude,
    opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes,
    is_active, created_at, updated_at;

-- name: UpdateStation :one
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
RETURNING
    id, name, operator_id, address, city, state, pincode,
    latitude, longitude,
    opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes,
    is_active, created_at, updated_at;

-- name: SoftDeleteStation :exec
UPDATE stations SET is_active = false WHERE id = $1;

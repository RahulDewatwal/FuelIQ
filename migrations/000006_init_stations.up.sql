-- 000006_init_stations.up.sql
-- Creates the station_operators lookup table and the core stations table
-- with PostGIS GEOGRAPHY support, spatial indexing, and auto-updated timestamps.
-- ──────────────────────────────────────────────────────────────────────────────

-- ─── Operator lookup ──────────────────────────────────────────────────────────
-- Normalises operator names and provides a stable FK reference.
-- New operators can be added without changing the stations table.
CREATE TABLE station_operators (
    id    SMALLSERIAL  PRIMARY KEY,
    slug  VARCHAR(30)  NOT NULL UNIQUE,   -- machine-readable: 'igl', 'hpcl', 'bpcl'
    name  VARCHAR(150) NOT NULL,          -- display name
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE  station_operators        IS 'CNG station operator / brand lookup.';
COMMENT ON COLUMN station_operators.slug   IS 'URL-safe lowercase identifier, e.g. ''igl'', ''hpcl''.';

-- Seed the four operators active in Delhi NCR / Gurgaon.
INSERT INTO station_operators (slug, name) VALUES
    ('igl',   'Indraprastha Gas Limited'),
    ('hpcl',  'Hindustan Petroleum Corporation Limited'),
    ('bpcl',  'Bharat Petroleum Corporation Limited'),
    ('adani', 'Adani Total Gas Limited');

-- ─── Core station table ───────────────────────────────────────────────────────
CREATE TABLE stations (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Identity
    name            VARCHAR(200)  NOT NULL,
    operator_id     SMALLINT      NOT NULL REFERENCES station_operators(id) ON DELETE RESTRICT,

    -- Location — text fields
    address         TEXT          NOT NULL,
    city            VARCHAR(100)  NOT NULL DEFAULT 'Gurgaon',
    state           VARCHAR(100)  NOT NULL DEFAULT 'Haryana',
    pincode         CHAR(6)       NOT NULL CHECK (pincode ~ '^[1-9][0-9]{5}$'),

    -- Location — spatial (PostGIS)
    -- WGS-84 geography for meter-accurate distance calculations.
    geolocation     GEOGRAPHY(POINT, 4326) NOT NULL,

    -- Denormalised lat/lon for fast non-spatial reads (avoids ST_Y/ST_X in every query).
    -- These must always match geolocation; the application is responsible for consistency.
    latitude        NUMERIC(10, 7) NOT NULL CHECK (latitude  BETWEEN -90  AND 90),
    longitude       NUMERIC(10, 7) NOT NULL CHECK (longitude BETWEEN -180 AND 180),

    -- Operating hours (NULL only when is_24_hours = true)
    opening_time    TIME,
    closing_time    TIME,
    is_24_hours     BOOLEAN       NOT NULL DEFAULT false,

    -- Capabilities
    supports_cng                  BOOLEAN  NOT NULL DEFAULT true,
    number_of_dispensing_units    INTEGER  NOT NULL DEFAULT 1 CHECK (number_of_dispensing_units > 0),
    average_fill_time_minutes     INTEGER  NOT NULL DEFAULT 5 CHECK (average_fill_time_minutes > 0),

    -- Soft-delete / visibility
    is_active       BOOLEAN       NOT NULL DEFAULT true,

    -- Audit
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),

    -- Business rule: no two active stations share the same name in the same pincode.
    CONSTRAINT uq_station_name_pincode UNIQUE (name, pincode),

    -- Enforce hours are set when the station is not 24-hour.
    CONSTRAINT chk_station_hours CHECK (
        is_24_hours = true
        OR (opening_time IS NOT NULL AND closing_time IS NOT NULL)
    )
);

COMMENT ON TABLE  stations                         IS 'CNG filling stations. Supports PostGIS spatial queries.';
COMMENT ON COLUMN stations.geolocation             IS 'GEOGRAPHY(POINT,4326). Use ST_DWithin / ST_Distance for spatial queries. Longitude is stored first internally by PostGIS.';
COMMENT ON COLUMN stations.latitude                IS 'Denormalised from geolocation for fast non-spatial reads.';
COMMENT ON COLUMN stations.longitude               IS 'Denormalised from geolocation for fast non-spatial reads.';
COMMENT ON COLUMN stations.average_fill_time_minutes IS 'Historical average. Updated by analytics in a future milestone.';

-- ─── Indexes ─────────────────────────────────────────────────────────────────

-- Primary spatial index — required for ST_DWithin to use an index scan.
CREATE INDEX idx_stations_geolocation   ON stations USING GIST (geolocation);

-- Covering indexes for the most common list/filter queries.
CREATE INDEX idx_stations_city          ON stations (city)        WHERE is_active = true;
CREATE INDEX idx_stations_operator_id   ON stations (operator_id) WHERE is_active = true;
CREATE INDEX idx_stations_supports_cng  ON stations (supports_cng) WHERE is_active = true AND supports_cng = true;

-- ─── Auto-update trigger ─────────────────────────────────────────────────────
-- Reuses trigger_set_updated_at() created in migration 000003.
CREATE TRIGGER stations_set_updated_at
    BEFORE UPDATE ON stations
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

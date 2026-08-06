-- internal/db/schema/stations.sql
-- sqlc schema mirror of migrations 000006.
-- This file must stay in sync with the migration files.
-- ──────────────────────────────────────────────────────────────────────────────

CREATE TABLE station_operators (
    id         SMALLSERIAL  PRIMARY KEY,
    slug       VARCHAR(30)  NOT NULL UNIQUE,
    name       VARCHAR(150) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE stations (
    id                          UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    name                        VARCHAR(200)   NOT NULL,
    operator_id                 SMALLINT       NOT NULL REFERENCES station_operators(id) ON DELETE RESTRICT,
    address                     TEXT           NOT NULL,
    city                        VARCHAR(100)   NOT NULL DEFAULT 'Gurgaon',
    state                       VARCHAR(100)   NOT NULL DEFAULT 'Haryana',
    pincode                     CHAR(6)        NOT NULL,
    geolocation                 geography      NOT NULL,
    latitude                    NUMERIC(10, 7) NOT NULL,
    longitude                   NUMERIC(10, 7) NOT NULL,
    opening_time                TIME,
    closing_time                TIME,
    is_24_hours                 BOOLEAN        NOT NULL DEFAULT false,
    supports_cng                BOOLEAN        NOT NULL DEFAULT true,
    number_of_dispensing_units  INTEGER        NOT NULL DEFAULT 1,
    average_fill_time_minutes   INTEGER        NOT NULL DEFAULT 5,
    is_active                   BOOLEAN        NOT NULL DEFAULT true,
    created_at                  TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ    NOT NULL DEFAULT now()
);

-- 000001_init_extensions.up.sql
-- Enables required PostgreSQL extensions.
-- These are already enabled by docker-entrypoint-initdb.d/init.sh,
-- but this migration makes them idempotent across all environments.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
CREATE EXTENSION IF NOT EXISTS "postgis_topology";

-- 000001_init_extensions.down.sql
-- Intentionally a no-op: dropping PostGIS in production is destructive.
-- For a full local reset, use: make migrate-reset (drops all schemas).

SELECT 1; -- no-op

-- 000002_init_roles.up.sql
-- Creates RBAC foundation: roles and permissions tables with seed data.

BEGIN;

CREATE TABLE IF NOT EXISTS roles (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS permissions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- ─── Seed Roles ───────────────────────────────────────────────────────────────
INSERT INTO roles (id, name) VALUES
    ('00000000-0000-0000-0000-000000000001', 'SUPER_ADMIN'),
    ('00000000-0000-0000-0000-000000000002', 'FREE_USER'),
    ('00000000-0000-0000-0000-000000000003', 'DRIVER')
ON CONFLICT (name) DO NOTHING;

-- ─── Seed Permissions ─────────────────────────────────────────────────────────
INSERT INTO permissions (id, name) VALUES
    ('10000000-0000-0000-0000-000000000001', 'stations.read'),
    ('10000000-0000-0000-0000-000000000002', 'predictions.read'),
    ('10000000-0000-0000-0000-000000000003', 'favorites.write'),
    ('10000000-0000-0000-0000-000000000004', 'admin.stations.write'),
    ('10000000-0000-0000-0000-000000000005', 'admin.users.write'),
    ('10000000-0000-0000-0000-000000000006', 'telemetry.write')
ON CONFLICT (name) DO NOTHING;

-- ─── Assign Permissions to Roles ─────────────────────────────────────────────
-- SUPER_ADMIN gets everything
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000001', id FROM permissions
ON CONFLICT DO NOTHING;

-- FREE_USER: read stations, read predictions, write favorites, write telemetry
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000002', id
FROM permissions
WHERE name IN ('stations.read', 'predictions.read', 'favorites.write', 'telemetry.write')
ON CONFLICT DO NOTHING;

-- DRIVER: same as FREE_USER
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000003', id
FROM permissions
WHERE name IN ('stations.read', 'predictions.read', 'favorites.write', 'telemetry.write')
ON CONFLICT DO NOTHING;

COMMIT;

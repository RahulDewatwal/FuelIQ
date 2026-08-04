-- 000002_init_roles.down.sql
-- Removes RBAC tables in reverse dependency order.

BEGIN;

DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;

COMMIT;

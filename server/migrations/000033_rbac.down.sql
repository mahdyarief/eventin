-- users.role was kept and dual-written, so dropping the new columns loses no role.
DROP TABLE IF EXISTS access_audit_logs;
DROP INDEX IF EXISTS users_role_id_idx;
ALTER TABLE users DROP COLUMN IF EXISTS disabled_at, DROP COLUMN IF EXISTS role_id;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS permissions;

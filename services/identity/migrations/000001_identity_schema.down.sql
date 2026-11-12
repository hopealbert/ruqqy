-- Ruqqi Academy — identity service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §1 (database ruqqi_identity)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_identity_schema.up.sql: tables in reverse dependency order
-- (children before parents), then the enum type.

DROP TRIGGER IF EXISTS set_updated_at_users ON users;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS staff_permissions;
DROP TABLE IF EXISTS verification_tokens;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS oauth_accounts;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS user_role;

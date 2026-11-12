-- Ruqqi Academy — commerce service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §4 (database ruqqi_commerce)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_commerce_schema.up.sql: tables in reverse dependency order
-- (children before parents), then the enum types.

DROP TRIGGER IF EXISTS set_updated_at_pricing_settings ON pricing_settings;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS pricing_settings;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS discount_codes;

DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS discount_type;

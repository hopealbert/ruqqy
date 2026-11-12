-- Ruqqi Academy — platform service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §6 (database ruqqi_platform)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_platform_schema.up.sql: tables in reverse dependency order.

DROP TRIGGER IF EXISTS set_updated_at_settings ON settings;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS contact_submissions;
DROP TABLE IF EXISTS webhook_deliveries;
DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS activity_events;
DROP TABLE IF EXISTS settings;

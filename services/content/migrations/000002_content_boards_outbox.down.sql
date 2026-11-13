-- Ruqqi Academy — content service schema, migration 000002 (down)
-- Exact reverse of 000002_content_boards_outbox.up.sql: trigger, then
-- tables in reverse dependency order.
DROP TRIGGER IF EXISTS set_updated_at_announcements ON announcements;

DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS announcements;

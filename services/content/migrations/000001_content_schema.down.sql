-- Ruqqi Academy — content service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §5 (database ruqqi_content)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_content_schema.up.sql: tables in reverse dependency order,
-- then the enum type.

DROP TRIGGER IF EXISTS set_updated_at_site_pages ON site_pages;
DROP TRIGGER IF EXISTS set_updated_at_blog_posts ON blog_posts;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS site_pages;
DROP TABLE IF EXISTS waitlist_signups;
DROP TABLE IF EXISTS blog_posts;

DROP TYPE IF EXISTS post_status;

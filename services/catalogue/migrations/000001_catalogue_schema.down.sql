-- Ruqqi Academy — catalogue service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §2 (database ruqqi_catalogue)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_catalogue_schema.up.sql: tables in reverse dependency order
-- (children before parents).

DROP TRIGGER IF EXISTS set_updated_at_pathways ON pathways;
DROP TRIGGER IF EXISTS set_updated_at_courses ON courses;
DROP TRIGGER IF EXISTS set_updated_at_programmes ON programmes;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS pathways;
DROP TABLE IF EXISTS programme_documents;
DROP TABLE IF EXISTS course_documents;
DROP TABLE IF EXISTS lessons;
DROP TABLE IF EXISTS courses;
DROP TABLE IF EXISTS programmes;

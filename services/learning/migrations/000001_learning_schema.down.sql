-- Ruqqi Academy — learning service schema (down migration)
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §3 (database ruqqi_learning)
-- Phase 0 — not yet applied anywhere. Exact reverse of
-- 000001_learning_schema.up.sql: tables in reverse dependency order.

DROP TRIGGER IF EXISTS set_updated_at_course_scores ON course_scores;
DROP TRIGGER IF EXISTS set_updated_at_milestone_progress ON milestone_progress;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS course_scores;
DROP TABLE IF EXISTS milestone_progress;
DROP TABLE IF EXISTS session_progress;
DROP TABLE IF EXISTS enrolments;

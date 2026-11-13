-- Ruqqi Academy — platform service, migration 000002
-- Adds the envelope event_id to activity_events (Phase 5).
--
-- POST /events dedupes on the envelope's event_id: a second ingest
-- with the same event_id returns the existing row (deduped:true)
-- instead of a second activity row. The 000001 schema had no column
-- to hold that key, so it is added here, nullable (pre-Phase-5 rows
-- have none) with a UNIQUE constraint. PostgreSQL allows many NULLs
-- under a unique constraint, so legacy rows are unaffected, and
-- INSERT ... ON CONFLICT (event_id) in pgstore.go relies on this
-- constraint for the race-safe dedupe path.
ALTER TABLE activity_events ADD COLUMN event_id UUID;
ALTER TABLE activity_events ADD CONSTRAINT activity_events_event_id_key UNIQUE (event_id);

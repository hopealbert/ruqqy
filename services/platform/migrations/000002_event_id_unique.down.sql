-- Down migration for 000002: drop the event_id dedupe key.
ALTER TABLE activity_events DROP CONSTRAINT IF EXISTS activity_events_event_id_key;
ALTER TABLE activity_events DROP COLUMN IF EXISTS event_id;

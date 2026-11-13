-- Down migration for 000002_catalogue_outbox: drop the outbox table.
-- Outbox rows are delivery records, not business state; dropping the
-- table discards only undelivered events (re-emitted on the next
-- write of the same state change, if any — the state itself is
-- untouched).

DROP INDEX IF EXISTS outbox_pending_idx;
DROP TABLE IF EXISTS outbox;

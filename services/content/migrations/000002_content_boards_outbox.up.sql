-- Ruqqi Academy — content service schema, migration 000002
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §5 (announcements) and §6
-- (outbox DDL, copied exactly from
-- services/platform/migrations/000001_platform_schema.up.sql).
-- Phase 5 — Worker A (content).
--
-- Adds the information-board announcements table (programme_id NULL =
-- the general board, set = that programme's board; programme_id is a
-- plain UUID, NO foreign key — cross-service references are resolved
-- over the catalogue API, schema doc §0) and the outbox table the
-- platform relay (Worker C) reads. blog.published and
-- waitlist.signed_up rows are written in the same transaction as the
-- state change (see pgstore.go insertOutbox).
CREATE TABLE announcements (  -- information boards: programme_id NULL = general board
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  programme_id UUID,                             -- catalogue.programmes.id (NO FK)
  title        TEXT NOT NULL,
  body         TEXT NOT NULL,
  published    BOOLEAN NOT NULL DEFAULT TRUE,
  published_at TIMESTAMPTZ,
  ordering     INT NOT NULL DEFAULT 0,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX announcements_board_idx ON announcements (programme_id, published_at DESC);

-- Outbox: written in the same transaction as the change; relayed to consumers.
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'blog_post' | 'waitlist_signup' | …
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'blog.published' | 'waitlist.signed_up' | …
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;

-- updated_at maintenance (set_updated_at() was defined in 000001).
CREATE TRIGGER set_updated_at_announcements
  BEFORE UPDATE ON announcements
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

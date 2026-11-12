-- Ruqqi Academy — platform service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §6 (database ruqqi_platform)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns settings, the activity log, audit trail, outbox, webhooks
-- and contact-form submissions.

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE settings (
  key        TEXT PRIMARY KEY,                   -- 'meta_pixel_id', 'resend_api_key', 'support_email', …
  value      TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Append-only activity log (the feed Hermes reads for student relations).
CREATE TABLE activity_events (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    UUID,                               -- identity.users.id (NO FK)
  type       TEXT NOT NULL,                      -- 'waitlist_signup' | 'lesson.completed' | …
  metadata   JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX activity_events_user_idx ON activity_events (user_id, created_at DESC);
CREATE INDEX activity_events_type_idx ON activity_events (type, created_at DESC);

-- Admin audit trail: every admin write.
CREATE TABLE audit_log (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  actor_id    UUID NOT NULL,                     -- identity.users.id (NO FK)
  action      TEXT NOT NULL,                     -- 'user.role_changed' | 'discount.created' | …
  target_type TEXT,
  target_id   UUID,
  details     JSONB,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, created_at DESC);

-- Outbox: written in the same transaction as the change; relayed to consumers.
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'order' | 'user' | 'lesson' | …
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'order.completed' | …
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE webhook_deliveries (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL,
  url          TEXT NOT NULL,
  status       INT,
  attempts     INT NOT NULL DEFAULT 0,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE contact_submissions (  -- /contact form
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name       TEXT NOT NULL,
  email      CITEXT NOT NULL,
  message    TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_settings
  BEFORE UPDATE ON settings
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Ruqqi Academy — identity service outbox (Phase 1)
-- The identity schema (000001) has no outbox table; the plan (§5) requires
-- every service to write domain events to its own outbox in the same
-- transaction as the state change. Mirrors the platform outbox definition
-- (docs/REBUILD-DATABASE-SCHEMA.md §6). No live consumers yet (Phase 5).

CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'user' | 'permission'
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'user.created' | 'user.verified' |
                                                 -- 'password.reset' | 'permissions.changed'
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;

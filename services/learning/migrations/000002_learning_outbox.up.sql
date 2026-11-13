-- Ruqqi Academy — learning service outbox (Phase 5)
-- The learning schema (000001) has no outbox table; the plan (§5)
-- requires every service to write domain events to its own outbox in
-- the same transaction as the state change. DDL copied exactly from
-- the platform outbox (services/platform/migrations/
-- 000001_platform_schema.up.sql, docs/REBUILD-DATABASE-SCHEMA.md
-- §6); only the aggregate/type comments are service-specific.
-- Relayed to the platform service by shared/relay (one goroutine in
-- the service process).

CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'lesson' | 'milestone' |
                                                 -- 'course'
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'lesson.completed' |
                                                 -- 'milestone.completed' |
                                                 -- 'course.passed'
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;

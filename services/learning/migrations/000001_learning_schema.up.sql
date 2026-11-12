-- Ruqqi Academy — learning service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §3 (database ruqqi_learning)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns enrolments, progress, milestones and scores.
-- No cross-service foreign keys: user_id / programme_id / order_id /
-- lesson_id / course_id are plain UUID columns (see schema doc §0).

CREATE TABLE enrolments (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL,                    -- identity.users.id (NO FK: cross-service)
  programme_id UUID NOT NULL,                    -- catalogue.programmes.id (NO FK)
  order_id     UUID,                             -- commerce.orders.id (NO FK; NULL for manual grants)
  granted_by   UUID,                             -- identity.users.id of the admin, if manual
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, programme_id)
);
CREATE INDEX enrolments_user_idx ON enrolments (user_id);
CREATE INDEX enrolments_programme_idx ON enrolments (programme_id);

CREATE TABLE session_progress (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL,                    -- identity.users.id (NO FK)
  lesson_id    UUID NOT NULL,                    -- catalogue.lessons.id (NO FK)
  completed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, lesson_id)
);
CREATE INDEX session_progress_user_idx ON session_progress (user_id);
CREATE INDEX session_progress_lesson_idx ON session_progress (lesson_id);

CREATE TABLE milestone_progress (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       UUID NOT NULL,                   -- identity.users.id (NO FK)
  milestone_key TEXT NOT NULL,                   -- e.g. 'go101-week-2' / capstone milestone ids
  done          BOOLEAN NOT NULL DEFAULT TRUE,
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, milestone_key)
);
CREATE INDEX milestone_progress_user_idx ON milestone_progress (user_id);

CREATE TABLE course_scores (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        UUID NOT NULL,                  -- identity.users.id (NO FK)
  course_id      UUID NOT NULL,                  -- catalogue.courses.id (NO FK)
  exercises      DOUBLE PRECISION NOT NULL DEFAULT 0,
  quizzes        DOUBLE PRECISION NOT NULL DEFAULT 0,
  project        DOUBLE PRECISION NOT NULL DEFAULT 0,
  exam           DOUBLE PRECISION NOT NULL DEFAULT 0,
  weighted_total DOUBLE PRECISION NOT NULL DEFAULT 0,  -- 20/15/35/30, pass at 70
  passed         BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, course_id)
);
CREATE INDEX course_scores_user_idx ON course_scores (user_id);
CREATE INDEX course_scores_course_idx ON course_scores (course_id);

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_milestone_progress
  BEFORE UPDATE ON milestone_progress
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_course_scores
  BEFORE UPDATE ON course_scores
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

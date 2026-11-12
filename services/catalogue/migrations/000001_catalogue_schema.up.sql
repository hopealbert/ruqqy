-- Ruqqi Academy — catalogue service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §2 (database ruqqi_catalogue)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns programmes, modules (courses), lessons, documents and pathways.

CREATE TABLE programmes (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug        TEXT NOT NULL UNIQUE,
  title       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price       NUMERIC(10,2) NOT NULL DEFAULT 0,  -- major units; currency is a global setting
  published   BOOLEAN NOT NULL DEFAULT TRUE,
  ordering    INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX programmes_ordering_idx ON programmes (ordering);

CREATE TABLE courses (  -- a module inside a programme (GO101–GO206)
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  programme_id UUID NOT NULL REFERENCES programmes(id) ON DELETE RESTRICT,
  code        TEXT NOT NULL UNIQUE,              -- 'GO101'
  slug        TEXT NOT NULL UNIQUE,              -- 'go101'
  title       TEXT NOT NULL,
  description TEXT NOT NULL,
  topics      TEXT NOT NULL DEFAULT '',
  semester    INT NOT NULL DEFAULT 1,
  block       INT NOT NULL DEFAULT 1,
  slot        TEXT NOT NULL DEFAULT 'A',
  ordering    INT NOT NULL DEFAULT 0,
  published   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX courses_programme_idx ON courses (programme_id, ordering);

CREATE TABLE lessons (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id  UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  number     INT NOT NULL,
  title      TEXT NOT NULL,
  body       TEXT NOT NULL,                      -- Markdown, imported from content files
  videos     JSONB NOT NULL DEFAULT '[]'::jsonb, -- [{title, url, ...}]
  published  BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (course_id, number)
);
CREATE INDEX lessons_course_idx ON lessons (course_id, number);

CREATE TABLE course_documents (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id  UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL CHECK (kind IN ('overview','quizzes','project','exam','appendices')),
  title      TEXT NOT NULL,
  body       TEXT NOT NULL,                      -- Markdown
  ordering   INT NOT NULL DEFAULT 0,
  published  BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (course_id, kind)
);

CREATE TABLE programme_documents (  -- the six programme docs (Master Plan, Calendar…)
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  programme_id UUID NOT NULL REFERENCES programmes(id) ON DELETE CASCADE,
  slug         TEXT NOT NULL,                    -- 'master-plan', 'study-calendar', …
  title        TEXT NOT NULL,
  body         TEXT NOT NULL,                    -- Markdown
  ordering     INT NOT NULL DEFAULT 0,
  published    BOOLEAN NOT NULL DEFAULT TRUE,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (programme_id, slug)
);

CREATE TABLE pathways (  -- future certifications + job-search rows (were code-defined)
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug        TEXT NOT NULL UNIQUE,              -- 'facebook-ads-mastery'
  school      TEXT NOT NULL CHECK (school IN ('Engineering','Creator','Marketing','Business','Career')),
  title       TEXT NOT NULL,
  overview    TEXT NOT NULL,
  outcomes    JSONB NOT NULL DEFAULT '[]'::jsonb, -- ["..."] bullets
  published   BOOLEAN NOT NULL DEFAULT TRUE,
  ordering    INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX pathways_school_idx ON pathways (school, ordering);

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_programmes
  BEFORE UPDATE ON programmes
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_courses
  BEFORE UPDATE ON courses
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_pathways
  BEFORE UPDATE ON pathways
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

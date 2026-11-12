-- Ruqqi Academy — content service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §5 (database ruqqi_content)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns blog posts, waitlist signups and marketing-page copy.

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TYPE post_status AS ENUM ('draft', 'published');

CREATE TABLE blog_posts (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug             TEXT NOT NULL UNIQUE,
  title            TEXT NOT NULL,
  excerpt          TEXT NOT NULL,
  body             TEXT NOT NULL,                -- Markdown
  category         TEXT NOT NULL,                -- 'Engineering' | 'Creator' | 'Marketing' | 'Business'
  author           TEXT NOT NULL DEFAULT 'Ruqqi Academy',
  status           post_status NOT NULL DEFAULT 'draft',
  published_at     TIMESTAMPTZ,
  read_minutes     INT NOT NULL DEFAULT 5,
  seo_title        TEXT,
  seo_description  TEXT,
  cover_image      TEXT,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX blog_posts_published_idx ON blog_posts (status, published_at DESC);
CREATE INDEX blog_posts_category_idx ON blog_posts (category, published_at DESC);

CREATE TABLE waitlist_signups (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email        CITEXT NOT NULL,
  programme    TEXT NOT NULL,                    -- programme slug OR pathway slug
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (email, programme)
);
CREATE INDEX waitlist_programme_idx ON waitlist_signups (programme, created_at);

CREATE TABLE site_pages (  -- marketing-page copy: faq, why-ruqqi, about, contact
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug       TEXT NOT NULL UNIQUE,               -- 'faq' | 'why-ruqqi' | 'about' | 'contact'
  title      TEXT NOT NULL,
  blocks     JSONB NOT NULL DEFAULT '[]'::jsonb, -- [{heading, body}, …] structured copy
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_blog_posts
  BEFORE UPDATE ON blog_posts
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_site_pages
  BEFORE UPDATE ON site_pages
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

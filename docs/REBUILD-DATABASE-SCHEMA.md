# Ruqqi Academy — Database Schema (rebuild)

**Status:** plan, approved direction 2026-11-12. **Owner:** lead engineer (Muse).
**Companion docs:** `REBUILD-BACKEND-PLAN.md` (§5 data strategy), `REBUILD-FRONTEND-PLAN.md`.
**Source of truth for migrations:** each `CREATE TABLE` below becomes a `golang-migrate` file in its service (`services/<name>/migrations/`). This document is the design; the migration files are the implementation.

## 0. Conventions (apply to every table)

- **One database per service** on the Neon Postgres cluster. A service's tables live only in its database. **No foreign keys across services** — a reference to another service's row is a plain `UUID` column holding that row's id (resolved over the API, never by a join). Foreign keys exist only *inside* one service's database.
- **Primary keys:** `UUID` v7 (time-ordered, `gen_random_uuid()` until pg 18's `uuidv7()` is relied on — the migrator generates them). UUIDs keep index locality; the old `cuid()` strings are retired at migration (mapping kept by the migrator, see §7).
- **Timestamps:** `created_at TIMESTAMPTZ NOT NULL DEFAULT now()` on every table; `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()` where rows change, maintained by a `set_updated_at()` trigger. The function (defined once per database):
  ```sql
  CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
  BEGIN NEW.updated_at = now(); RETURN NEW; END;
  $$ LANGUAGE plpgsql;
  ```
  One `BEFORE UPDATE` trigger per table that carries `updated_at` (10 triggers across the six databases).
- **Money:** `NUMERIC(10,2)` — never float. Scores stay `DOUBLE PRECISION` (they are computed percentages, carried over as-is).
- **Soft deletes:** none. Deleting a user cascades their progress/scores/orders per the `ON DELETE` rules below; catalogue rows are unpublished (`published = false`), never deleted, so history stays intact.
- **JSON:** `JSONB` for `videos` (lesson), `metadata` (events) and `payload` (outbox). Everything queryable is a real column.
- **Naming:** tables plural snake_case; columns snake_case; enums as Postgres `ENUM` types; every foreign key column indexed; every lookup column indexed (see each table).

---

## 1. Identity service — database `ruqqi_identity`

Owns users, credentials, OAuth links, sessions, verification and staff grants. Replaces Auth.js adapter tables + `User` + `StaffPermission`.

```sql
CREATE TYPE user_role AS ENUM ('USER', 'ADMIN');

CREATE TABLE users (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email          CITEXT NOT NULL UNIQUE,          -- case-insensitive login
  username       CITEXT UNIQUE,
  name           TEXT,
  password_hash  TEXT,                            -- bcrypt, NULL for OAuth-only users
  role           user_role NOT NULL DEFAULT 'USER',
  access         BOOLEAN NOT NULL DEFAULT FALSE,  -- owner override: enrolment bypass
  email_verified_at TIMESTAMPTZ,
  image          TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX users_created_at_idx ON users (created_at);

CREATE TABLE oauth_accounts (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  provider            TEXT NOT NULL,               -- 'google'
  provider_account_id TEXT NOT NULL,
  access_token        TEXT,
  refresh_token       TEXT,
  expires_at          TIMESTAMPTZ,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, provider_account_id)
);
CREATE INDEX oauth_accounts_user_idx ON oauth_accounts (user_id);

-- Server-side refresh-token sessions. Access tokens are stateless JWTs (15 min);
-- these rows are what makes sign-out and "sign out everywhere" real.
CREATE TABLE refresh_tokens (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash   TEXT NOT NULL UNIQUE,              -- SHA-256 of the token; raw token never stored
  family_id    UUID NOT NULL,                     -- rotation family; reuse revokes the family
  device_label TEXT,                             -- e.g. 'Chrome on Windows'
  expires_at   TIMESTAMPTZ NOT NULL,
  revoked_at   TIMESTAMPTZ,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);

-- Single-use tokens: email verification + password reset.
CREATE TABLE verification_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  identifier  TEXT NOT NULL,                     -- email address
  token_hash  TEXT NOT NULL,
  kind        TEXT NOT NULL CHECK (kind IN ('email_verification', 'password_reset')),
  expires_at  TIMESTAMPTZ NOT NULL,
  used_at     TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (identifier, kind, token_hash)
);
CREATE INDEX verification_tokens_expires_idx ON verification_tokens (expires_at);

-- Scoped staff grants. Only ADMIN may write these rows.
CREATE TABLE staff_permissions (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  permission   TEXT NOT NULL CHECK (permission IN (
                 'MANAGE_USERS', 'MANAGE_COURSES', 'MANAGE_PRICING',
                 'MANAGE_SETTINGS', 'DEV_BACKEND', 'DEV_FRONTEND')),
  programme_id UUID,                             -- NULL = all programmes (only scope
                                                 -- allowed to create programmes/modules)
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, permission, programme_id)
);
CREATE INDEX staff_permissions_user_idx ON staff_permissions (user_id);

-- Outbox (added Phase 1): domain events written in the same transaction
-- as the state change. Mirrors the platform outbox (§6). Relayed to
-- the platform service by shared/relay (Phase 5).
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,
  aggregate    TEXT NOT NULL,
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;
```

**Migrates from:** `User` → `users` (passwordHash, role, access, emailVerified, image, name, username, email); `Account` → `oauth_accounts`; `Session` → **dropped** (Auth.js session tokens are not portable — all users sign in again once after cutover; refresh-token rows are created fresh at first new sign-in); `VerificationToken` → `verification_tokens` (unexpired tokens only); `StaffPermission` → `staff_permissions` (programmeId becomes `programme_id` UUID — the migrator maps old programme cuids to new UUIDs).

---

## 2. Catalogue service — database `ruqqi_catalogue`

Owns programmes, modules, lessons, documents and pathways. Replaces `Programme`, `Course`, `Lesson`, `CourseDocument` + code-defined pathways + file-only programme docs.

```sql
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

-- Outbox (added Phase 5, migration 000002): identical DDL to the
-- platform outbox (§6); only the aggregate/type comments differ.
-- programme.updated / lesson.published rows are written in the same
-- transaction as the change and relayed to the platform service by
-- shared/relay.
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'programme' | 'lesson'
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'programme.updated' |
                                                 -- 'lesson.published'
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;
```

**Migrates from:** `Programme`/`Course`/`Lesson`/`CourseDocument` → same-named tables (ids remapped to UUIDs; `price` Decimal → `NUMERIC(10,2)`; lesson `videos` JSON → `JSONB`). Programme docs (currently Markdown files read by `catalogue.ts`) → `programme_documents`. Pathway definitions (currently `pathways.ts`) → `pathways` rows.

---

## 3. Learning service — database `ruqqi_learning`

Owns enrolments, progress, milestones and scores. Replaces `SessionProgress`, `MilestoneProgress`, `CourseScore`; enrolment becomes its own table (today it is only implied by a completed `Order`).

```sql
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

-- Outbox (added Phase 5, migration 000002): identical DDL to the
-- platform outbox (§6); only the aggregate/type comments differ.
-- lesson.completed / milestone.completed / course.passed rows are
-- written in the same transaction as the change and relayed to the
-- platform service by shared/relay.
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'lesson' | 'user' |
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
```

**Migrates from:** `SessionProgress` → `session_progress`; `MilestoneProgress` → `milestone_progress`; `CourseScore` → `course_scores` (same component maths). `enrolments` is **built** by the migrator from completed `Order` rows (one per `userId + programmeId`) plus `User.access = true` rows (manual grants, `granted_by` NULL, `order_id` NULL). Cross-service ids are stored as UUIDs after the id-mapping step — the learning service never joins to them.

---

## 4. Commerce service — database `ruqqi_commerce`

Owns orders, discount codes and pricing settings. Replaces `Order`, `DiscountCode`, and the pricing subset of `Setting`.

```sql
CREATE TYPE discount_type AS ENUM ('PERCENT', 'FIXED');
CREATE TYPE order_status AS ENUM ('PENDING_PAYMENT', 'COMPLETED');

CREATE TABLE orders (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id           UUID NOT NULL,               -- identity.users.id (NO FK)
  programme_id      UUID NOT NULL,               -- catalogue.programmes.id (NO FK)
  subtotal          NUMERIC(10,2) NOT NULL,
  discount_code_id  UUID REFERENCES discount_codes(id) ON DELETE SET NULL,
  discount_amount   NUMERIC(10,2) NOT NULL DEFAULT 0,
  total             NUMERIC(10,2) NOT NULL,
  currency          TEXT NOT NULL,               -- from global setting (USD today)
  status            order_status NOT NULL DEFAULT 'PENDING_PAYMENT',
  idempotency_key   TEXT UNIQUE,                 -- safe checkout retries
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX orders_user_idx ON orders (user_id, programme_id);
CREATE INDEX orders_programme_idx ON orders (programme_id);

CREATE TABLE discount_codes (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code            TEXT NOT NULL UNIQUE,
  type            discount_type NOT NULL,
  value           DOUBLE PRECISION NOT NULL,     -- PERCENT: 0–100; FIXED: major units
  programme_id    UUID,                          -- NULL = every programme (NO FK)
  active          BOOLEAN NOT NULL DEFAULT TRUE,
  expires_at      TIMESTAMPTZ,
  max_redemptions INT,
  redeemed_count  INT NOT NULL DEFAULT 0,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE pricing_settings (  -- one row per key; the global currency lives here
  key         TEXT PRIMARY KEY,                  -- 'currency'
  value       TEXT NOT NULL,                     -- 'USD'
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Outbox (added Phase 5, migration 000002): identical DDL to the
-- platform outbox (§6); only the aggregate/type comments differ.
-- order.completed rows are written in the same transaction as the
-- order and relayed to the platform service by shared/relay.
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'order'
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'order.completed'
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;
```

**Migrates from:** `Order` → `orders` (Float money columns become `NUMERIC(10,2)`; `idempotency_key` starts NULL); `DiscountCode` → `discount_codes`; `Setting` rows with pricing keys → `pricing_settings`. Charge step stays the isolated `processCharge()` seam — no payment-provider tables until Stripe is wired (deferred until traction).

---

## 5. Content service — database `ruqqi_content`

Owns blog posts, waitlist signups, marketing-page copy and information-board announcements. Blog moves from Markdown files to rows (files remain the authoring format); waitlist moves from `ActivityEvent` rows.

```sql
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

CREATE TABLE site_pages (  -- marketing-page copy: faq, why-ruqqi, about, contact
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug       TEXT NOT NULL UNIQUE,               -- 'faq' | 'why-ruqqi' | 'about' | 'contact'
  title      TEXT NOT NULL,
  blocks     JSONB NOT NULL DEFAULT '[]'::jsonb, -- [{heading, body}, …] structured copy
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Outbox (added Phase 5, migration 000002): identical DDL to the
-- platform outbox (§6); only the aggregate/type comments differ.
-- blog.published / waitlist.signed_up rows are written in the same
-- transaction as the change. Relay wiring in the content service is
-- still open (Worker A owns services/content/ — the relay goroutine
-- has not been started there yet; see REBUILD-BACKEND-PLAN.md §5).
CREATE TABLE outbox (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL UNIQUE,             -- dedup key for consumers
  aggregate    TEXT NOT NULL,                    -- 'blog_post' | 'waitlist_signup'
  aggregate_id UUID NOT NULL,
  type         TEXT NOT NULL,                    -- 'blog.published' |
                                                 -- 'waitlist.signed_up'
  payload      JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);
CREATE INDEX outbox_pending_idx ON outbox (created_at) WHERE published_at IS NULL;
```

**Migrates from:** the three Markdown posts in `content/blog/` → `blog_posts` rows (`status = 'published'`, `published_at` = file date); `ActivityEvent` rows of type `waitlist_signup` → `waitlist_signups` (deduped on email+programme); FAQ/Why/About copy (currently hardcoded in `page.tsx`) → `site_pages` rows.

---

## 6. Platform service — database `ruqqi_platform`

Owns settings, the activity log, audit trail, outbox and webhooks. Replaces `Setting` (non-pricing) + `ActivityEvent`; `outbox`, `audit_log`, `webhook_deliveries` and `contact_submissions` are new.

```sql
CREATE TABLE settings (
  key        TEXT PRIMARY KEY,                   -- 'meta_pixel_id', 'resend_api_key', 'support_email', …
  value      TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Append-only activity log (the feed Hermes reads for student relations).
CREATE TABLE activity_events (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id   UUID UNIQUE,                        -- envelope event_id (added
                                                 -- Phase 5, migration 000002):
                                                 -- the POST /events dedupe key;
                                                 -- NULL for pre-Phase-5 rows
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
```

**Migrates from:** `Setting` (non-pricing keys) → `settings`; `ActivityEvent` → `activity_events` (all rows, types unchanged).

---

## 7. Migration notes (from today's single database)

1. **Id mapping.** Old ids are `cuid()` strings; new ids are UUIDv7. The one-off Go migrator reads the current database, generates new UUIDs, and keeps an in-memory map `old → new` for the whole run so every reference (programme → courses → lessons, user → progress/scores/orders) lands consistently. A `migration_map` table in a scratch database (not in any service) records the mapping for verification; it is deleted after cutover.
2. **Order of migration:** identity → catalogue → commerce → learning → content → platform (learning needs the user/programme id maps; commerce needs the programme map; platform needs the user map).
3. **Verification before cutover:** row counts per table (old vs new), spot-checks (one full user journey: user → enrolment → progress → score), the scoring probe (80/70/90/60 → 76, pass), and a staging run of the whole system against the migrated copy.
4. **What is NOT migrated:** Auth.js `Session` rows (users sign in again once — communicated on the sign-in page at cutover); expired `VerificationToken` rows; `Setting` keys that no longer exist.
5. **Rollback:** the old database is untouched by the migrator (read-only source). Cutover = point the frontend at the gateway; rollback = point it back. The migrator can be re-run against a fresh Neon branch if the first attempt is rejected at verification.

-- Legacy (Prisma) source schema — Phase 6 data migration.
--
-- A minimal copy of the tables the migrator READS, transcribed from
-- prisma/schema.prisma. Used ONLY to build the synthetic dry-run source
-- database (ruqqi_legacy_synth). Never applied to production Neon.
-- The real production source is the live neondb database, read read-only
-- through the Neon HTTPS SQL API (see neon_source.py).
--
-- Deliberately OMITTED: "Session" (Auth.js sessions are not portable —
-- schema doc §7: users sign in again once after cutover).

CREATE TABLE "User" (
  id            TEXT PRIMARY KEY,
  name          TEXT,
  email         TEXT NOT NULL UNIQUE,
  username      TEXT UNIQUE,
  "passwordHash" TEXT,
  role          TEXT NOT NULL DEFAULT 'USER',
  access        BOOLEAN NOT NULL DEFAULT FALSE,
  "emailVerified" TIMESTAMPTZ,
  image         TEXT,
  "createdAt"   TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt"   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "StaffPermission" (
  id          TEXT PRIMARY KEY,
  "userId"    TEXT NOT NULL,
  permission  TEXT NOT NULL,
  "programmeId" TEXT,
  "createdAt" TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "ActivityEvent" (
  id        TEXT PRIMARY KEY,
  "userId"  TEXT,
  type      TEXT NOT NULL,
  metadata  JSONB,
  "createdAt" TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "Account" (
  id                TEXT PRIMARY KEY,
  "userId"          TEXT NOT NULL,
  type              TEXT NOT NULL,
  provider          TEXT NOT NULL,
  "providerAccountId" TEXT NOT NULL,
  refresh_token     TEXT,
  access_token      TEXT,
  expires_at        INT,
  token_type        TEXT,
  scope             TEXT,
  id_token          TEXT,
  session_state     TEXT
);

CREATE TABLE "VerificationToken" (
  identifier TEXT NOT NULL,
  token      TEXT NOT NULL,
  expires    TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (identifier, token)
);

CREATE TABLE "Programme" (
  id          TEXT PRIMARY KEY,
  slug        TEXT NOT NULL UNIQUE,
  title       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price       NUMERIC(10,2) NOT NULL DEFAULT 0,
  published   BOOLEAN NOT NULL DEFAULT TRUE,
  ordering    INT NOT NULL DEFAULT 0,
  "createdAt" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt" TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "Course" (
  id          TEXT PRIMARY KEY,
  code        TEXT NOT NULL UNIQUE,
  slug        TEXT NOT NULL UNIQUE,
  title       TEXT NOT NULL,
  description TEXT NOT NULL,
  topics      TEXT NOT NULL DEFAULT '',
  semester    INT NOT NULL DEFAULT 1,
  block       INT NOT NULL DEFAULT 1,
  slot        TEXT NOT NULL DEFAULT 'A',
  ordering    INT NOT NULL DEFAULT 0,
  "programmeId" TEXT NOT NULL,
  published   BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt" TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "Lesson" (
  id        TEXT PRIMARY KEY,
  "courseId" TEXT NOT NULL,
  number    INT NOT NULL,
  title     TEXT NOT NULL,
  body      TEXT NOT NULL,
  videos    JSONB NOT NULL DEFAULT '[]'::jsonb,
  published BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE "CourseDocument" (
  id        TEXT PRIMARY KEY,
  "courseId" TEXT NOT NULL,
  kind      TEXT NOT NULL,
  title     TEXT NOT NULL,
  body      TEXT NOT NULL,
  ordering  INT NOT NULL DEFAULT 0,
  published BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE "SessionProgress" (
  id          TEXT PRIMARY KEY,
  "userId"    TEXT NOT NULL,
  "lessonId"  TEXT NOT NULL,
  "completedAt" TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "CourseScore" (
  id            TEXT PRIMARY KEY,
  "userId"      TEXT NOT NULL,
  "courseId"    TEXT NOT NULL,
  exercises     DOUBLE PRECISION NOT NULL DEFAULT 0,
  quizzes       DOUBLE PRECISION NOT NULL DEFAULT 0,
  project       DOUBLE PRECISION NOT NULL DEFAULT 0,
  exam          DOUBLE PRECISION NOT NULL DEFAULT 0,
  "weightedTotal" DOUBLE PRECISION NOT NULL DEFAULT 0,
  passed        BOOLEAN NOT NULL DEFAULT FALSE,
  "updatedAt"   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "Setting" (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE "DiscountCode" (
  id             TEXT PRIMARY KEY,
  code           TEXT NOT NULL UNIQUE,
  type           TEXT NOT NULL,
  value          DOUBLE PRECISION NOT NULL,
  "programmeId"  TEXT,
  active         BOOLEAN NOT NULL DEFAULT TRUE,
  "expiresAt"    TIMESTAMPTZ,
  "maxRedemptions" INT,
  "redeemedCount" INT NOT NULL DEFAULT 0,
  "createdAt"    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "Order" (
  id             TEXT PRIMARY KEY,
  "userId"       TEXT NOT NULL,
  "programmeId"  TEXT NOT NULL,
  subtotal       DOUBLE PRECISION NOT NULL,
  "discountCodeId" TEXT,
  "discountAmount" DOUBLE PRECISION NOT NULL DEFAULT 0,
  total          DOUBLE PRECISION NOT NULL,
  currency       TEXT NOT NULL,
  status         TEXT NOT NULL DEFAULT 'PENDING_PAYMENT',
  "createdAt"    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE "MilestoneProgress" (
  id           TEXT PRIMARY KEY,
  "userId"     TEXT NOT NULL,
  "milestoneKey" TEXT NOT NULL,
  done         BOOLEAN NOT NULL DEFAULT TRUE,
  "updatedAt"  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Ruqqi Academy — identity service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §1 (database ruqqi_identity)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns users, credentials, OAuth links, refresh-token sessions,
-- verification tokens and staff grants.

CREATE EXTENSION IF NOT EXISTS citext;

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

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_users
  BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

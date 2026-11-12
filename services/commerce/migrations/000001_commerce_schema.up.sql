-- Ruqqi Academy — commerce service schema
-- Source: docs/REBUILD-DATABASE-SCHEMA.md §4 (database ruqqi_commerce)
-- Phase 0 — not yet applied anywhere. golang-migrate up migration.
-- Owns orders, discount codes and pricing settings.
-- NOTE: the doc's DDL block defines orders before discount_codes, but orders
-- has a foreign key to discount_codes, so discount_codes is created first
-- here (contents of both blocks unchanged). See the Phase 0 report.

CREATE TYPE discount_type AS ENUM ('PERCENT', 'FIXED');
CREATE TYPE order_status AS ENUM ('PENDING_PAYMENT', 'COMPLETED');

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

CREATE TABLE pricing_settings (  -- one row per key; the global currency lives here
  key         TEXT PRIMARY KEY,                  -- 'currency'
  value       TEXT NOT NULL,                     -- 'USD'
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- updated_at maintenance (schema doc §0: maintained by a set_updated_at() trigger;
-- the function and triggers are not in the doc's DDL blocks, added here per Phase 0 spec).
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_pricing_settings
  BEFORE UPDATE ON pricing_settings
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

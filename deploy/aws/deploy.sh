#!/usr/bin/env bash
# Ruqqy — ALL-IN-ONE deploy on the AWS EC2 host.
# Run on the server, from the repo root, as the `ubuntu` user:
#   bash deploy/aws/deploy.sh
# Prerequisites (see deploy/aws/README.md):
#   - setup-server.sh has run (Docker, Go 1.27.4, pg_dump/psql 18,
#     python3, jq, 2 GB swap).
#   - deploy/aws/.env exists (0600) with GATEWAY_HOST, FRONTEND_URL,
#     CORS_ORIGIN and the Neon branch source (NEON_SQL_HOST, NEON_CONN).
#     (The cutover branches are deleted and the migration step is gone;
#     the two Neon values stay required only for a fresh legacy restore.)
#   - docker is usable without sudo (log out/in once after setup, or
#     run this script under `newgrp docker`).
# Steps: generate secrets if missing -> build 7 Go images -> start
# local Postgres -> per-service migrations -> catalogue + content
# imports -> legacy-database copy (pg_dump of the branch; skipped once
# populated) -> build the frontend image (needs the legacy DB at build
# time) -> start the stack -> poll readiness -> end-to-end smoke test
# (smoke.sh). The Neon data-migration step was REMOVED 2026-11-14:
# cutover is complete, both cutover branches are deleted, and the box
# Postgres is now the source of truth — migrate.py/verify.py stay in
# scripts/migrate/ for reference only.
# The script stops on the first failure; fix, then re-run — every step
# is idempotent (migrations, imports and legacy restore are all
# re-runnable; the legacy restore is skipped once populated).
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
DEPLOY_DIR="$REPO_ROOT/deploy/aws"
COMPOSE_FILE="$DEPLOY_DIR/docker-compose.yml"
ENV_FILE="$DEPLOY_DIR/.env"
export PATH="$PATH:/usr/local/go/bin"

# Read one KEY from .env WITHOUT shell expansion (Neon passwords may
# contain $ and other shell-special characters).
getenv() {
  awk -F= -v k="$1" '$1 == k { sub($1 "=", ""); print; exit }' "$ENV_FILE"
}
# Replace one KEY=value line in .env (values written here are hex only).
setenv() {
  local key="$1" val="$2"
  if grep -q "^${key}=" "$ENV_FILE"; then
    sed -i "s|^${key}=.*|${key}=${val}|" "$ENV_FILE"
  else
    printf '%s=%s\n' "$key" "$val" >> "$ENV_FILE"
  fi
}

[ -f "$ENV_FILE" ] || { echo "FAIL: $ENV_FILE missing — copy env.template and fill it first."; exit 1; }
chmod 600 "$ENV_FILE"
docker info >/dev/null 2>&1 || { echo "FAIL: docker is not usable by the current user (log out/in once after setup, or run under 'newgrp docker')."; exit 1; }
command -v go >/dev/null 2>&1 || { echo "FAIL: go not on PATH (setup-server.sh installs it to /usr/local/go/bin)."; exit 1; }
command -v pg_dump >/dev/null 2>&1 || { echo "FAIL: pg_dump missing (setup-server.sh installs postgresql-client-18)."; exit 1; }
command -v psql >/dev/null 2>&1 || { echo "FAIL: psql missing (setup-server.sh installs postgresql-client-18)."; exit 1; }
command -v jq >/dev/null 2>&1 || { echo "FAIL: jq missing."; exit 1; }
pg_dump --version | grep -q ' 18\.' || echo "WARN: pg_dump is not version 18 — the Neon branch is PostgreSQL 18; expect dump errors if the major version differs."

echo "== 0. secrets (generated on the server only, never printed) =="
for key in POSTGRES_PASSWORD JWT_SECRET INTERNAL_SERVICE_TOKEN AUTH_SECRET; do
  val="$(getenv "$key")"
  if [ -z "$val" ] || [ "${val#<}" != "$val" ]; then
    setenv "$key" "$(openssl rand -hex 32)"
    echo "generated $key (32 random bytes, hex)"
  else
    echo "$key already present"
  fi
done
# Local Postgres URLs for the host-side tools (cmd/migrate, imports,
# migrator, pg_dump restore). Built from the generated password; the
# containers use the matching postgres:5432 URLs from the compose file.
PGPW="$(getenv POSTGRES_PASSWORD)"
LOCAL_BASE="postgres://postgres:${PGPW}@127.0.0.1:5432"
LOCAL_IDENTITY_URL="${LOCAL_BASE}/ruqqy_identity"
LOCAL_CATALOGUE_URL="${LOCAL_BASE}/ruqqy_catalogue"
LOCAL_LEARNING_URL="${LOCAL_BASE}/ruqqy_learning"
LOCAL_COMMERCE_URL="${LOCAL_BASE}/ruqqy_commerce"
LOCAL_CONTENT_URL="${LOCAL_BASE}/ruqqy_content"
LOCAL_PLATFORM_URL="${LOCAL_BASE}/ruqqy_platform"
LOCAL_LEGACY_URL="${LOCAL_BASE}/ruqqy_legacy"

echo "== 0b. required values present =="
for key in GATEWAY_HOST FRONTEND_URL CORS_ORIGIN NEON_SQL_HOST NEON_CONN; do
  val="$(getenv "$key")"
  case "$val" in
    ""|*"REPLACE"*|"<"*) echo "FAIL: $key is empty or still a placeholder in $ENV_FILE."; exit 1 ;;
  esac
done
echo "all required values present"

echo "== 1. build Go images (7 services; first build pulls the Go image — slow, be patient) =="
# Build ONE service at a time. A single parallel `docker compose build`
# of all 7 Go images OOM-killed this 2 GB box on 2026-11-14 (the deploy
# of 16f876c failed, the rollback failed too, and the box wedged for
# 5.5 hours). Sequential is slower but fits in memory.
for svc in gateway identity catalogue learning commerce content platform; do
  echo "  building $svc ..."
  docker compose -f "$COMPOSE_FILE" build "$svc"
done

echo "== 2. start local Postgres and wait for it =="
docker compose -f "$COMPOSE_FILE" up -d postgres
for i in $(seq 1 30); do
  if docker compose -f "$COMPOSE_FILE" exec -T postgres pg_isready -U postgres -d postgres >/dev/null 2>&1; then
    echo "postgres ready after ~$((i * 2))s"; break
  fi
  sleep 2
  if [ "$i" = 30 ]; then
    echo "FAIL: postgres not ready after 60s — inspect with:"
    echo "  docker compose -f $COMPOSE_FILE logs --tail=100 postgres"
    exit 1
  fi
done

echo "== 3. per-service migrations on the local databases =="
echo "(cmd/migrate creates each database via the /postgres maintenance DB.)"
for svc in identity catalogue learning commerce content platform; do
  upper="$(echo "$svc" | tr '[:lower:]' '[:upper:]')"
  echo "-- $svc"
  eval "url=\$LOCAL_${upper}_URL"
  (cd "$REPO_ROOT/services/$svc" && DATABASE_URL="$url" go run ./cmd/migrate)
done

echo "== 4. catalogue + content imports (idempotent) =="
(cd "$REPO_ROOT/services/catalogue" && DATABASE_URL="$LOCAL_CATALOGUE_URL" REPO_ROOT="$REPO_ROOT" go run ./cmd/import)
(cd "$REPO_ROOT/services/content" && DATABASE_URL="$LOCAL_CONTENT_URL" REPO_ROOT="$REPO_ROOT" go run ./cmd/import)

echo "== 5. legacy database copy (pg_dump of the Neon branch -> ruqqy_legacy) =="
# The old frontend's Prisma paths read ruqqy_legacy. The dump is a plain
# SQL stream: --no-owner/--no-privileges so it restores cleanly under the
# local `postgres` role (the Neon role neondb_owner does not exist here).
# The copy goes STALE after the branch point — same freeze issue as the
# migration (see README §5): writes to live neondb after the branch was
# taken are NOT in this copy; the cutover window handles the delta.
# Idempotency: if ruqqy_legacy already holds tables, the restore is
# skipped. To force a fresh copy: drop the database and re-run.
export PGPASSWORD="$PGPW"
if psql -h 127.0.0.1 -U postgres -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='ruqqy_legacy'" | grep -q 1; then
  TABLE_COUNT="$(psql -h 127.0.0.1 -U postgres -d ruqqy_legacy -tAc "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'")"
else
  psql -h 127.0.0.1 -U postgres -d postgres -c "CREATE DATABASE ruqqy_legacy" >/dev/null
  TABLE_COUNT=0
fi
if [ "$TABLE_COUNT" = "0" ]; then
  echo "restoring branch neondb into ruqqy_legacy (this takes a few minutes)..."
  pg_dump --no-owner --no-privileges "$(getenv NEON_CONN)" \
    | psql -h 127.0.0.1 -U postgres -d ruqqy_legacy -v ON_ERROR_STOP=1 -q
  echo "legacy restore complete: $(psql -h 127.0.0.1 -U postgres -d ruqqy_legacy -tAc "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'") tables"
else
  echo "ruqqy_legacy already populated ($TABLE_COUNT tables) — restore skipped."
  echo "To force a fresh copy: drop the database (PGPASSWORD is in deploy/aws/.env)"
  echo "  psql -h 127.0.0.1 -U postgres -d postgres -c \"DROP DATABASE ruqqy_legacy\""
  echo "and re-run this script."
fi
unset PGPASSWORD

echo "== 6. build the frontend image (needs ruqqy_legacy at build time) =="
# The build runs `prisma generate && next build`; generateStaticParams
# queries the legacy database, so the build container (host network,
# see docker-compose.yml) talks to 127.0.0.1:5432. Postgres must be up
# and the legacy database restored FIRST — hence this step's position.
# First Next.js build on a 2 GB box takes ~5-15 min (swap is on);
# Go image builds in step 1 take ~10-20 min. Total deploy: ~25-45 min.
docker compose -f "$COMPOSE_FILE" build frontend

# Step 7 (Neon data migration) was REMOVED 2026-11-14: cutover is
# complete, both cutover branches are deleted (2026-11-14), and the
# box Postgres is the source of truth. It failed every deploy after
# the branch deletion because its source-host probe could not answer.
# migrate.py/verify.py stay in scripts/migrate/ for reference only.

echo "== 7. start the stack =="
docker compose -f "$COMPOSE_FILE" up -d

# Restart Caddy so a changed Caddyfile takes effect. The Caddyfile is
# a bind mount, so `up -d` does NOT recreate the container when only
# the file changes — without this, a new CSP never reaches the live
# proxy. Found 2026-11-15: the 16f876c CSP allowed api.ruqqy.com in
# the repo but the live Caddy still served the old CSP (tracking.js
# was blocked) because it was never restarted.
docker compose -f "$COMPOSE_FILE" restart caddy

echo "== 8. readiness poll (frontend via Caddy/TLS + gateway /healthz + each service /ready on loopback) =="
GW="$(getenv GATEWAY_HOST)"
for i in $(seq 1 90); do
  ok=1
  curl -sf "https://${GW}/" >/dev/null 2>&1 || ok=0
  curl -sf http://127.0.0.1:8080/healthz >/dev/null 2>&1 || ok=0
  for p in 8081 8082 8083 8084 8085 8086; do
    curl -sf "http://127.0.0.1:${p}/ready" >/dev/null 2>&1 || ok=0
  done
  if [ "$ok" = 1 ]; then echo "all services ready after ~$((i * 2))s"; break; fi
  sleep 2
  if [ "$i" = 90 ]; then
    echo "FAIL: stack not ready after 180s — inspect with:"
    echo "  docker compose -f $COMPOSE_FILE ps"
    echo "  docker compose -f $COMPOSE_FILE logs --tail=100 <service>"
    exit 1
  fi
done

echo "== 9. end-to-end smoke test (frontend public + gateway loopback) =="
bash "$DEPLOY_DIR/smoke.sh"

echo
echo "DEPLOY COMPLETE"
echo "  Site (public):    https://${GW}"
echo "  Gateway (on-box): http://127.0.0.1:8080/healthz"
echo "  Programme list:   http://127.0.0.1:8080/api/v1/catalogue/programmes"
echo "  Stack status:     docker compose -f $COMPOSE_FILE ps"
echo "  Logs:             docker compose -f $COMPOSE_FILE logs -f <service>"
echo "Cutover is complete: all 23 API_* flags are true and the box"
echo "Postgres is the source of truth (Neon cutover branches deleted)."
echo "Backups live under ~/backups/ — take a fresh one before any"
echo "major change (see README §8)."

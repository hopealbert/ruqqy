#!/usr/bin/env bash
# Ruqqy — ALL-IN-ONE deploy on the AWS EC2 host.
# Run on the server, from the repo root, as the `ubuntu` user:
#   bash deploy/aws/deploy.sh
# Prerequisites (see deploy/aws/README.md):
#   - setup-server.sh has run (Docker, Go 1.27.4, pg_dump/psql 18,
#     python3, jq, 2 GB swap).
#   - deploy/aws/.env exists (0600) with GATEWAY_HOST, FRONTEND_URL,
#     CORS_ORIGIN and the Neon branch source (NEON_SQL_HOST, NEON_CONN).
#   - docker is usable without sudo (log out/in once after setup, or
#     run this script under `newgrp docker`).
# Steps: generate secrets if missing -> build 7 Go images -> start
# local Postgres -> per-service migrations -> catalogue + content
# imports -> legacy-database copy (pg_dump of the branch) -> build the
# frontend image (needs the legacy DB at build time) -> data migration
# into the local service DBs (migrate.py twice + verify.py) -> start
# the stack -> poll readiness -> end-to-end smoke test (smoke.sh).
# The script stops on the first failure; fix, then re-run — every step
# is idempotent (migrations, imports, legacy restore and migrator are
# all re-runnable; the legacy restore is skipped once populated).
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
docker info >/dev/null 2>&1 || { echo "FAIL: docker is not usable by $USER (log out/in once after setup, or run under 'newgrp docker')."; exit 1; }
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
docker compose -f "$COMPOSE_FILE" build gateway identity catalogue learning commerce content platform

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

echo "== 7. data migration from the branch (source = branch neondb, read-only) =="
echo "(targets are the LOCAL Postgres service databases, not Neon.)"
cd "$REPO_ROOT/scripts/migrate"
mkdir -p reports
export NEON_SQL_HOST="$(getenv NEON_SQL_HOST)"
export NEON_CONN="$(getenv NEON_CONN)"
export TARGET_IDENTITY_URL="$LOCAL_IDENTITY_URL"
export TARGET_CATALOGUE_URL="$LOCAL_CATALOGUE_URL"
export TARGET_LEARNING_URL="$LOCAL_LEARNING_URL"
export TARGET_COMMERCE_URL="$LOCAL_COMMERCE_URL"
export TARGET_CONTENT_URL="$LOCAL_CONTENT_URL"
export TARGET_PLATFORM_URL="$LOCAL_PLATFORM_URL"
export REPO_ROOT
# Source host check: the Neon SQL API must answer before the migrator
# touches any target (fast fail on a wrong branch string).
curl -s --max-time 30 -X POST "https://${NEON_SQL_HOST}/sql" \
  -H "Neon-Connection-String: ${NEON_CONN}" -H 'Content-Type: application/json' \
  -d '{"query":"SELECT 1 AS ok","params":[]}' | grep -q '"ok"' \
  || { echo "FAIL: Neon SQL API did not answer for NEON_SQL_HOST/NEON_CONN — check the branch strings."; exit 1; }
echo "Neon SQL API reachable"
python3 migrate.py --source neon --report reports/migration-report-prod.json
# verify.py derives its expected counts from the FIRST run's report
# (no expected-counts.json exists in production — that manifest is
# written only by the synthetic dry-run source). Both verify calls
# read the same first-run report: expected counts are run-independent
# (source rows minus rows skipped by rule), while the second run's own
# report shows inserted=0 for rows already present.
python3 verify.py --source neon --report reports/migration-report-prod.json
python3 verify.py --source neon --report reports/migration-report-prod.json --snapshot reports/snapshot-prod-1.json
python3 migrate.py --source neon --report reports/migration-report-prod-2.json
python3 verify.py --source neon --report reports/migration-report-prod.json --compare reports/snapshot-prod-1.json
echo "migration verified + idempotency proven (second run changed nothing)"
cd "$REPO_ROOT"

echo "== 8. start the stack =="
docker compose -f "$COMPOSE_FILE" up -d

echo "== 9. readiness poll (frontend via Caddy/TLS + gateway /healthz + each service /ready on loopback) =="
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

echo "== 10. end-to-end smoke test (frontend public + gateway loopback) =="
bash "$DEPLOY_DIR/smoke.sh"

echo
echo "DEPLOY COMPLETE"
echo "  Site (public):    https://${GW}"
echo "  Gateway (on-box): http://127.0.0.1:8080/healthz"
echo "  Programme list:   http://127.0.0.1:8080/api/v1/catalogue/programmes"
echo "  Stack status:     docker compose -f $COMPOSE_FILE ps"
echo "  Logs:             docker compose -f $COMPOSE_FILE logs -f <service>"
echo "Next (README §5): add the DNS A records for ruqqy.com + api.ruqqy.com,"
echo "then re-point Caddy + rebuild the frontend. The Neon cutover branch"
echo "should be DELETED after this deploy is verified (README §6)."

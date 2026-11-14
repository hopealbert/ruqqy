#!/usr/bin/env bash
# Phase 6 dry run: data migration end to end against LOCAL Postgres.
#
# What it does (in order):
#   1. Drops + recreates six scratch target databases ruqqy_*_migrate and
#      the synthetic legacy source database ruqqy_legacy_synth on the
#      local Postgres (127.0.0.1:5433). It NEVER touches the *_dev
#      databases (Phase 2-5 verification data lives there) and never
#      touches production Neon.
#   2. Applies each service's own migrations with its own `go run
#      ./cmd/migrate` (the same runner the Docker entrypoint uses).
#   3. Runs the catalogue + content import commands (the production seed
#      path) so the targets hold the already-imported content.
#   4. Builds the synthetic legacy source (synthetic_source.py).
#   5. Runs migrate.py TWICE; snapshots the targets after run 1 and
#      verifies after run 2 that nothing changed (idempotency).
#   6. Runs verify.py: per-table counts, the three spot checks.
#
# Usage (from the repo root):
#     bash scripts/migrate/run_dry_run.sh
# Requires: local Postgres on 127.0.0.1:5433 (see any service README),
# Go 1.27.4 at ~/workspace/tools/go/bin/go, node (bcryptjs in repo).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
MIG="$ROOT/scripts/migrate"
export PATH="$HOME/workspace/tools/go/bin:$PATH"
export GOTMPDIR="$HOME/workspace/tmp-go" GOCACHE="$HOME/workspace/tmp-go/cache"
PG="psql postgresql://postgres@127.0.0.1:5433/postgres -v ON_ERROR_STOP=1 -q -t -A -c"

echo "== 1. scratch databases =="
for svc in identity catalogue learning commerce content platform; do
  $PG "DROP DATABASE IF EXISTS ruqqy_${svc}_migrate"
  $PG "CREATE DATABASE ruqqy_${svc}_migrate"
done
echo "  six ruqqy_*_migrate databases created (fresh)"

echo "== 2. service migrations (each service's own cmd/migrate) =="
for svc in identity catalogue learning commerce content platform; do
  (cd "$ROOT/services/$svc" &&
   DATABASE_URL="postgresql://postgres@127.0.0.1:5433/ruqqy_${svc}_migrate" \
     go run ./cmd/migrate)
done
echo "  all six schemas applied"

echo "== 3. catalogue + content imports (production seed path) =="
(cd "$ROOT/services/catalogue" &&
 DATABASE_URL="postgresql://postgres@127.0.0.1:5433/ruqqy_catalogue_migrate" \
   go run ./cmd/import)
(cd "$ROOT/services/content" &&
 DATABASE_URL="postgresql://postgres@127.0.0.1:5433/ruqqy_content_migrate" \
   go run ./cmd/import)

echo "== 4. synthetic legacy source =="
python3 "$MIG/synthetic_source.py"

echo "== 5. migrate, run 1 =="
python3 "$MIG/migrate.py" --report "$MIG/reports/migration-report-run1.json"
echo "== snapshot after run 1 =="
python3 "$MIG/verify.py" --snapshot "$MIG/reports/snapshot-run1.json" \
  > "$MIG/reports/verify-run1.log" 2>&1 || true
echo "== 6. migrate, run 2 (must change nothing) =="
python3 "$MIG/migrate.py" --report "$MIG/reports/migration-report-run2.json"

echo "== 7. verify (counts + spot checks + idempotency) =="
python3 "$MIG/verify.py" --compare "$MIG/reports/snapshot-run1.json" \
  | tee "$MIG/reports/verify-run2.log"
echo "DRY RUN COMPLETE — reports in $MIG/reports/"

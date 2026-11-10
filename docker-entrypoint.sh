#!/bin/sh
# Container entrypoint: apply database migrations, then start the app.
# Migrations are safe to re-run (Prisma tracks which have been applied), so
# every deploy converges the database to the schema in this image. The seed
# is NOT run here — it is a deliberate one-off operator step; see
# README-DEPLOY.md ("Coolify" section).
set -e

if [ -n "$DATABASE_URL" ]; then
  echo "[entrypoint] Applying database migrations..."
  attempts=0
  until node node_modules/prisma/build/index.js migrate deploy; do
    attempts=$((attempts + 1))
    if [ "$attempts" -ge 10 ]; then
      echo "[entrypoint] Migrations failed after $attempts attempts — exiting."
      exit 1
    fi
    echo "[entrypoint] Database not ready yet — retrying in 3s (attempt $attempts/10)."
    sleep 3
  done
  echo "[entrypoint] Migrations applied."
fi

exec "$@"

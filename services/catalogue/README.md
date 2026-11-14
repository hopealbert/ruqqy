# Catalogue service

Owns programmes, modules (courses), lessons, documents and pathways.
See `docs/REBUILD-BACKEND-PLAN.md` §4.3, `docs/REBUILD-DATABASE-SCHEMA.md`
§2 and `docs/api/catalogue.yaml`.

## Run (local dev)

```sh
# 1. Start local Postgres (once). This sandbox has no system Postgres or
# psql; the PG16 binaries live in ~/workspace/tools/pg16, and the server
# must run as a non-root user (Postgres refuses root). The data directory
# lives in /tmp because the workspace is not writable by other users;
# re-run initdb after a runtime restart wipes /tmp.
cp -r ~/workspace/tools/pg16 /tmp/pg16 && chmod -R a+rX /tmp/pg16
su -s /bin/sh nobody -c 'export PATH=/tmp/pg16/bin:$PATH LD_LIBRARY_PATH=/tmp/pg16/lib; initdb -D /tmp/pgdata -U postgres --auth=trust -E UTF8'
su -s /bin/sh nobody -c 'export PATH=/tmp/pg16/bin:$PATH LD_LIBRARY_PATH=/tmp/pg16/lib; pg_ctl -D /tmp/pgdata -o "-p 5433 -k /tmp -h 127.0.0.1" -l /tmp/pgdata.log start'

# The pg16 bundle has no psql; the system psql works against it:
psql -h 127.0.0.1 -p 5433 -U postgres -d postgres -c "CREATE DATABASE ruqqy_catalogue_dev;"
psql -h 127.0.0.1 -p 5433 -U postgres -d postgres -c "CREATE DATABASE ruqqy_catalogue_test;"

# 2. Apply migrations (creates the database when missing; idempotent):
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_catalogue_dev
go run ./cmd/migrate

# 3. Run (from the repo root, with the Go toolchain on PATH):
export PATH=$HOME/workspace/tools/go/bin:$PATH
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_catalogue_dev
export JWT_SECRET=dev-only-change-me   # must match identity's and the gateway's value
go run ./services/catalogue
```

The service listens on `:8082` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/catalogue/...` directly.

## Environment

See `.env.example`. The only required variable is `DATABASE_URL`.
`JWT_SECRET` falls back to a dev-only value with a warning when unset —
never run production that way.

## API model

- Public reads (programmes, preview lessons, search, pathways) return
  published rows only; unpublished rows read as 404.
- Gated reads (course overview, lesson content, programme documents)
  need a Bearer access JWT; enrolment is resolved from the token's
  `enrolled[]` claim, with an admin override.
- Writes need a Bearer JWT plus a `MANAGE_COURSES` grant scoped to the
  resource's programme (or null = all programmes); ADMIN always passes.
  Grants travel in the token's `grants[]` claim — see `shared/auth`.
  The gateway lets ADMIN-or-staff through; this service re-checks the
  exact grant per resource (plan §6).
- Deletes never hard-delete: DELETE unpublishes (`published=false`)
  and returns the row, HTTP 200 (schema doc §0).
- Pagination is cursor-based (`?cursor=&limit=`, default 20, max 100);
  the cursor is base64url(`<ordering>|<id>`) — see `pagination.go`.
- Search (`GET /search?q=`) is a title search (ILIKE) across published
  programmes, courses, lessons and pathways, grouped per type, ordered
  by ordering/number (no relevance ranking in Phase 2). `articles` is
  always `[]` — blog-article hits belong to the content service
  (Phase 5).
- `progress_summary` on a course is always `null` until Phase 3
  (learning owns progress).
- Service-to-service lookups (`GET /lessons/{id}`,
  `GET /programmes/{slug}/lessons`, `GET /courses/by-id/{id}`,
  `GET /programmes/by-id/{id}`) need a Bearer access JWT but enforce
  no enrolment — the learning service enforces it itself. The
  programme by-id lookup returns any published state. Routing note:
  the by-id programme path is dispatched in front of the ServeMux in
  `server.go` (it overlaps `GET /programmes/{slug}/lessons`); see
  `handlers_lookup.go`.

## Events

`programme.updated` and `lesson.published` are written to the outbox
table (migration 000002) in the same transaction as the change:
programme updates and publish toggles write `programme.updated`; a
lesson created or updated published, or toggled to published, writes
`lesson.published` (unpublishing writes nothing).

## Outbox relay

One relay goroutine (started in `main.go`, `shared/relay`) delivers
unpublished outbox rows to the platform service's
`POST /api/v1/platform/events`, oldest first, and marks each row
published only after the platform answers 2xx. Delivery is
at-least-once — the platform dedupes by `event_id` — so a failed
delivery is logged and retried on the next tick, never dropped.

- `PLATFORM_URL` (default `http://localhost:8086`) — the platform
  service's base URL, called directly, not via the gateway.
- `INTERNAL_SERVICE_TOKEN` — the bearer token the relay presents to
  the platform. No default: when unset, the relay stays disabled.
- `RELAY_TICK_SECONDS` (default `5`), `RELAY_BATCH_SIZE` (default
  `50`).

When `PLATFORM_URL` or `INTERNAL_SERVICE_TOKEN` is unset the relay
logs a warning at startup and stays disabled; outbox rows accumulate
until it is configured. The envelope is fixed (plan §5).

Note: `cmd/import` writes catalogue rows with plain SQL, not through
the store, so an import writes no outbox rows.

## Import

`cmd/import` loads the real catalogue content from the repo's files into
the database, idempotently (behaviour copied from `prisma/seed.mjs`):

```sh
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_catalogue_dev
go run ./cmd/import
```

It imports the one programme (insert-only — an existing programme row is
never touched), 12 courses from `src/data/curriculum.json`, 288 lessons
(body from `content/courses/<CODE>/session-<NN>.md`, videos from
`src/data/videos.json`), 60 course documents, 6 programme documents
(`src/lib/catalogue.ts` PROGRAMME_DOCS, files in `content/programme/`)
and 15 pathways (transcribed from `src/lib/pathways.ts` into
`cmd/import/pathways.go`). Upserts use the natural keys and update only
file-derived columns when they differ; `published` flags are never
touched and rows are never deleted. The whole import runs in one
transaction and prints a per-table created/updated/unchanged summary;
a second run reports 0 created and 0 updated everywhere. The repo root
is found by walking up from the working directory; set `REPO_ROOT`
to override it.

## Tests

```sh
export TEST_DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_catalogue_test
go test ./...
```

Handler tests use the Store interface (fake store) and run without a
database. Store integration tests need `TEST_DATABASE_URL` and skip
when it is unset.

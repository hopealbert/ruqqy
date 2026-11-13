# Learning service

Owns enrolments, session/milestone progress and course scores. See
`docs/REBUILD-BACKEND-PLAN.md` §4.4, `docs/REBUILD-DATABASE-SCHEMA.md`
§3 and `docs/api/learning.yaml`.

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

# 2. Apply migrations (creates the database when missing; idempotent):
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_learning_dev
go run ./cmd/migrate

# 3. Run (from the repo root, with the Go toolchain on PATH):
export PATH=$HOME/workspace/tools/go/bin:$PATH
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_learning_dev
export JWT_SECRET=dev-only-change-me   # must match the gateway's value
export CATALOGUE_URL=http://localhost:8082
go run ./services/learning
```

The service listens on `:8083` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/learning/...` directly.

## Environment

See `.env.example`. The only required variable is `DATABASE_URL`.
`JWT_SECRET` falls back to a dev-only value with a warning when unset —
never run production that way. `CATALOGUE_URL` defaults to
`http://localhost:8082` (the catalogue service direct, not the gateway —
see `catalogue.go`). `INTERNAL_SERVICE_TOKEN` is the shared
service-to-service bearer <redacted> for `/internal/*`; it has no default and
must match the value in commerce and identity — when unset, every
internal call answers 401.

## Auth model

- Access JWT: 15 min, HS256, verified with `shared/auth` (claims `sub`,
  `role`, `staff`, `enrolled[]`, `grants[]`, `exp`). Every route except
  `/health` and `/ready` requires a bearer token; `POST /admin/enrolments`
  additionally requires role `ADMIN` (the service re-checks, so the rule
  holds even when called directly, bypassing the gateway).
- Enrolment is checked by the handlers on top of auth: a caller who is
  not enrolled in the programme (and has no admin/owner override) gets
  403 on programme-scoped reads.
- Internal enrolment endpoints (`GET`/`POST
  /api/v1/learning/internal/enrolments`, `handlers_internal.go`) are for
  service-to-service use only: commerce calls POST when an order
  completes, identity calls GET when issuing access tokens. They take a
  shared bearer <redacted> (`INTERNAL_SERVICE_TOKEN`, no default) instead of
  a user JWT, are registered outside the JWT-authenticated group, and
  are NOT proxied by the gateway. POST is idempotent — a duplicate
  returns the existing enrolment with 200 (same id, no second row) —
  which deliberately differs from the admin endpoint's 409, so commerce
  retries are safe. A fresh internal enrolment is 201, like the admin
  endpoint. GET resolves programme slugs via the catalogue
  (`GET /programmes/by-id/{id}`); a programme whose lookup fails is
  omitted with a warning, never failing the whole call.

## Scoring

Course scores use the carried-over weighted maths (schema doc §3):
exercises 20, quizzes 15, project 35, exam 30; weighted total rounded
to 2 decimal places; pass at 70. Probe: 80/70/90/60 → 76, pass. The
maths lives in `ComputeScore` (`scores.go`); `UpsertScore` calls it.

## Catalogue dependency

The learning service never reads catalogue rows directly. It resolves
lessons, programmes and programme lesson lists over HTTP via
`CatalogueClient` (`catalogue.go`), forwarding the caller's
`Authorization` header. `GetCourse` (course by UUID, via the
catalogue's `GET /courses/by-id/{id}`) exists for the scores
handlers, which need a course's programme id and slug. `GetProgrammeByID`
(programme by UUID, via `GET /programmes/by-id/{id}`) exists for the
internal enrolment listing, which resolves programme slugs from the
ids it stores; the internal handlers mint a short-lived service JWT
for that call (see `handlers_internal.go`). Catalogue
failures surface as a typed `*CatalogueError` carrying the HTTP
status, so handlers map catalogue-404 → 404 and
catalogue-unreachable → 503.

## Events

`lesson.completed`, `milestone.completed` and `course.passed` are
written to the outbox table (migration 000002) in the same
transaction as the state change that earns them. A repeat completion
returns the existing row and writes no second event; `course.passed`
fires once per pass transition. `capstone.graded` has no writer yet:
no store method grades a capstone today. The handler log lines for
these events remain as well.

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
  the platform (the same shared service token the `/internal/*`
  routes expect).
- `RELAY_TICK_SECONDS` (default `5`), `RELAY_BATCH_SIZE` (default
  `50`).

When `PLATFORM_URL` or `INTERNAL_SERVICE_TOKEN` is unset the relay
logs a warning at startup and stays disabled; outbox rows accumulate
until it is configured. The envelope is fixed (plan §5).

## Tests

Handler tests use an in-memory fake store and run without a database.
Store (pgx) behaviour is covered by integration tests against local
Postgres when `TEST_DATABASE_URL` is set; they skip otherwise and must
never point at Neon or any shared database.

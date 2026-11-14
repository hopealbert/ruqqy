# Identity service

Owns users, credentials, OAuth links, refresh-token sessions, verification
tokens and staff grants. See `docs/REBUILD-BACKEND-PLAN.md` §4.2,
`docs/REBUILD-DATABASE-SCHEMA.md` §1 and `docs/api/identity.yaml`.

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
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_identity_dev
go run ./cmd/migrate

# 3. Run (from the repo root, with the Go toolchain on PATH):
export PATH=$HOME/workspace/tools/go/bin:$PATH
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqy_identity_dev
export JWT_SECRET=dev-only-change-me   # must match the gateway's value
go run ./services/identity
```

The service listens on `:8081` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/identity/...` directly.

## Environment

See `.env.example`. The only required variable is `DATABASE_URL`.
`JWT_SECRET` falls back to a dev-only value with a warning when unset —
never run production that way. Google sign-in is env-gated: with
`GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` unset, `GET /auth/google`
answers 501. Email is env-gated the same way: without `RESEND_API_KEY`
and `EMAIL_FROM`, verification/reset links are logged in dev instead of
sent (the token appears in the log — dev only, never in a response).

## Auth model

- Access JWT: 15 min, HS256, claims `sub`, `role`, `staff`, `enrolled[]`
  (programme slugs loaded from the learning service at signin and
  refresh — see below), `exp`.
- Refresh tokens: rotating, 30 days, one row per token in `refresh_tokens`
  (only the SHA-256 hash is stored). Reuse of a revoked token revokes the
  whole token family. Sign-out revokes one token; `all_devices` revokes all.
- Verification tokens: 24 h, single-use, hashed. Password-reset tokens:
  1 h, single-use. Passwords: bcrypt cost 12; minimum 8 characters with at
  least one letter and one digit.
- Domain events (`user.created`, `user.verified`, `password.reset`,
  `permissions.changed`) are written to the `outbox` table in the same
  transaction as the state change, and delivered to the platform
  service by the outbox relay (see "Outbox relay" below).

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
  the platform (the same shared service token presented to learning's
  `/internal/*` routes).
- `RELAY_TICK_SECONDS` (default `5`), `RELAY_BATCH_SIZE` (default
  `50`).

When `PLATFORM_URL` or `INTERNAL_SERVICE_TOKEN` is unset the relay
logs a warning at startup and stays disabled; outbox rows accumulate
until it is configured. The envelope is fixed (plan §5).


## Enrolled claim (learning dependency)

Identity owns no enrolments. At signin, refresh and Google callback
(all via `newSession`, plus the refresh handler's own issue), it calls
learning `GET /api/v1/learning/internal/enrolments?user_id=<uuid>`
(`learning.go`, direct call, not via the gateway) with the shared
internal bearer token and puts the returned programme slugs in the
access JWT's `enrolled[]` claim. `GET /me` returns the claim from the
token, so it needs no second lookup.

Failure mode: the learning call times out after 2s, and ANY failure
(unreachable, non-200, bad payload, `INTERNAL_SERVICE_TOKEN` unset)
degrades to `enrolled=[]` with a warning log — it never fails signin
or refresh. The claim refreshes at the next refresh, so a transient
learning outage self-heals within one token lifetime. Signup never
calls learning: a brand-new user has no enrolments.

Frontend contract: after checkout completes, the frontend refreshes
the access token so the new enrolment appears in `enrolled[]`
immediately — the refresh path is what makes that true. Without a
refresh, the claim stays stale until the token's 15-minute expiry.

Env: `LEARNING_URL` (default `http://localhost:8083`),
`INTERNAL_SERVICE_TOKEN` (same value as learning's; unset = skip the
call, with a startup warning).

## Tests

```sh
export TEST_DATABASE_URL=postgres://ruqqy:ruqqy-dev-only@localhost:5432/ruqqy_identity_test
go test ./...
```

Handler tests use an in-memory fake store and run without a database.
Integration tests need `TEST_DATABASE_URL` and skip when it is unset.

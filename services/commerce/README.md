# Commerce service

Owns orders, discount codes and pricing settings. See
`docs/REBUILD-BACKEND-PLAN.md` §4.5, `docs/REBUILD-DATABASE-SCHEMA.md`
§4 and `docs/api/commerce.yaml`.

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
export DATABASE_URL=<redacted>
go run ./cmd/migrate

# 3. Run (from the repo root, with the Go toolchain on PATH):
export PATH=$HOME/workspace/tools/go/bin:$PATH
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export DATABASE_URL=<redacted>
export JWT_SECRET=<redacted>
export CATALOGUE_URL=http://localhost:8082
export LEARNING_URL=http://localhost:8083
export INTERNAL_SERVICE_TOKEN=<redacted>
go run ./services/commerce
```

The service listens on `:8084` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/commerce/...` directly.

## Environment

See `.env.example`. Required: `DATABASE_URL`. `JWT_SECRET` falls back to a
dev-only value with a warning when unset — never run production that way.
`CATALOGUE_URL` defaults to `http://localhost:8082`, `LEARNING_URL` to
`http://localhost:8083` (both services direct, not via the gateway — see
`catalogue.go` / `learning.go`). `INTERNAL_SERVICE_TOKEN` has no default:
when unset, the service logs a warning at startup and every enrolment
call to the learning service fails closed with 503 — checkout cannot
complete without it, by design (commerce never calls learning
unauthenticated).

## Auth model

- Access JWT: 15 min, HS256, verified with `shared/auth` (claims `sub`,
  `role`, `staff`, `enrolled[]`, `grants[]`, `exp`). Pricing is public;
  checkout requires a bearer <redacted>; `/admin/*` additionally requires
  role `ADMIN` or the `MANAGE_PRICING` grant (the service re-checks, so
  the rule holds even when called directly, bypassing the gateway).
- The gateway's commerce admin group lets ADMIN-or-staff through
  (`staffRequiredMiddleware`); the service enforces the exact grant
  (`withPricingAdmin`), the same two-layer pattern as the catalogue
  service's programme-scoped writes (plan §6).

## Pricing

- Programme data (id, price, published) comes from the catalogue service
  over HTTP, never from commerce's own database. An unknown or
  unpublished programme is 404.
- Currency comes from `pricing_settings` (key `'currency'`). When the row
  is absent the service defaults to `'USD'` — document that here because
  the table starts empty (migration 000001 seeds no currency row).
- `GET /programmes/{slug}/pricing` lists the codes a buyer could apply:
  active, unexpired, not fully redeemed, scoped to the programme or
  global (`programme_id` NULL).

## Checkout

- Totals are always recomputed server-side from the catalogue price +
  code; client totals are never trusted.
- Discount validation order and messages are exactly
  `src/lib/payments.ts` `validateDiscount`: unknown code → wrong
  programme scope → inactive → expired → max redemptions reached.
  `POST /checkout/validate` always answers 200: an invalid code is
  `valid:false` with the message, not an error status.
- `POST /checkout/complete` flow: idempotency replay → existing
  completed order → already-enrolled check via learning (fail closed,
  503, when learning cannot answer) → recompute totals → `processCharge`
  → create the COMPLETED order + increment `redeemed_count` in one
  transaction → create the enrolment via learning. A positive total is
  refused with 402 and the seam message, and NO order is persisted (the
  charge runs before order creation, as in the current app).
- Idempotency: the `Idempotency-Key` header is canonical; the body's
  `idempotency_key` field is accepted as a fallback and the header wins
  when both are present. A repeat complete with the same key returns the
  original order (200) and retries the enrolment — never a second order,
  never a second enrolment.
- If the enrolment call fails after the order was created, the service
  answers 502 with the order id in `error.details` and a retryable note;
  a re-complete with the same idempotency key retries the enrolment.

## The payment seam

`processCharge()` (`payments.go`) is the single place a processor plugs
in: a zero total succeeds at once; a positive total fails with
"Online payment is not enabled yet. If you have a discount code that
brings the total to zero, checkout will complete without payment."
(verbatim from `src/lib/payments.ts`). Stripe wires in there and nowhere
else. The 402 response carries error code `VALIDATION_FAILED` — the
shared envelope has no payment-specific code.

## Discount admin

- `POST /admin/discounts`: code is uppercased + trimmed; duplicate code
  is 409. PERCENT values must be 0–100, FIXED values >= 0, otherwise 400.
- `PUT /admin/discounts/{id}`: updates the supplied fields, including
  `active`. `programme_id` can be set but not cleared with this route
  (null leaves it unchanged); deactivate the code and create a new one
  to change scope.
- `DELETE /admin/discounts/{id}`: deactivates the code (`active=false`)
  and returns it — never a hard delete (catalogue convention: delete =
  unpublish).
- `GET /admin/orders` and `GET /admin/discounts` are cursor-paginated
  (`?cursor=&limit=`, default 20, max 100), newest first, answering
  `{"data": [...], "next_cursor": <string|null>}`.

## Divergences from the current app (deliberate)

- `POST /checkout/validate` answers 200 + `valid:false` for a bad code;
  the current app answers 422. The spec (`docs/api/commerce.yaml`)
  requires the 200 shape.
- `POST /checkout/complete` with an invalid code answers 400
  `VALIDATION_FAILED` carrying the discount message; the current app
  answers 422. The shared error envelope has no 422 code.
- `POST /checkout/complete` success is 201 with the order plus
  `already_enrolled:false`; the current app answers `{ok, orderId,
  total, currency, ...}` plus Meta event ids. Meta CAPI events belong
  to the platform service (Phase 5), not to checkout.

## Learning dependency

The commerce service never reads learning rows directly. It calls the
learning service's internal endpoints (see `learning.go`):

- `GET /internal/enrolments?user_id=<uuid>` — the user's enrolments,
  for the already-enrolled check.
- `POST /internal/enrolments {user_id, programme_id, order_id}` —
  creates the enrolment (200 existing / 201 created).

Both authenticate with `Authorization: Bearer <INTERNAL_SERVICE_TOKEN>`.
If learning is unreachable during the already-enrolled check, checkout
fails closed with 503 — never risking a duplicate enrolment.

## Events

`Store.CreateOrder` writes one `order.completed` row to the outbox
table (migration 000002) in the same transaction as the order, so
exactly one event exists per order — an idempotent checkout replay
returns the existing order and never calls `CreateOrder` again.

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
  the platform (the same shared service token used for the learning
  internal calls).
- `RELAY_TICK_SECONDS` (default `5`), `RELAY_BATCH_SIZE` (default
  `50`).

When `PLATFORM_URL` or `INTERNAL_SERVICE_TOKEN` is unset the relay
logs a warning at startup and stays disabled; outbox rows accumulate
until it is configured. The envelope is fixed (plan §5):
`event_id`, `type`, `aggregate`, `aggregate_id`, `user_id` (from the
stored payload, else null), `payload`, `occurred_at` (RFC3339),
`consent` (from the stored payload, else false).

## Tests

Handler tests use in-memory fake store/catalogue/learning clients and
run without a database. Store (pgx) behaviour is covered by integration
tests against local Postgres when `TEST_DATABASE_URL` is set; they skip
otherwise and must never point at Neon or any shared database.

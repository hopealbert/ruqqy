# Platform service

Owns settings, the activity log, the admin overview, email dispatch
(Resend) and Meta Conversions API events. See
`docs/REBUILD-BACKEND-PLAN.md` §4.7 and §8,
`docs/REBUILD-DATABASE-SCHEMA.md` §6 and `docs/api/platform.yaml`.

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
export INTERNAL_SERVICE_TOKEN=<redacted>
go run ./services/platform
```

The service listens on `:8086` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/platform/...` directly. Test database:
`ruqqy_platform_test` (see `pgstore_test.go` — `TEST_DATABASE_URL`).

## Environment

See `.env.example`. The only required variable is `DATABASE_URL`.
`JWT_SECRET` falls back to a dev-only value with a warning when unset —
never run production that way. `INTERNAL_SERVICE_TOKEN` is the shared
service-to-service bearer <redacted> for `POST /events` and `POST /email`;
it has no default and must match the value in every service that calls
those routes — when unset, every internal call answers 401.

## Config precedence (settings vs env)

Settings rows are the config source for Meta CAPI and Resend; the env
vars are the fallback/override for local dev. For each value: a settings
row wins when present and non-empty, else the env var, else unconfigured.

Meta tracking is multi-pixel and runtime: the `meta_pixels` settings
list `[{pixel_id, capi_access_token, label, enabled}]` is the source
when saved (a pixel is added, enabled, disabled or removed in admin
settings any time ads are running — no rebuild, no redeploy). The
browser fetches the enabled IDs from
`GET /api/v1/platform/public/meta-pixels` (IDs only, never tokens);
CAPI sends every mapped event to every enabled pixel with a token,
with the same shared `event_id`. The legacy single keys below apply
only while no pixel list is saved.

| Value | Settings key | Env fallback |
|---|---|---|
| Meta ad pixels (list) | `meta_pixels` | — (no env form) |
| Meta Pixel ID (legacy) | `meta_pixel_id` | `NEXT_PUBLIC_META_PIXEL_ID` |
| Meta CAPI token (legacy) | `meta_capi_token` | `META_CAPI_ACCESS_TOKEN` |
| Meta test event code | `meta_test_event_code` | `META_TEST_EVENT_CODE` |
| Resend API key | `resend_api_key` | `RESEND_API_KEY` |
| Support email | `support_email` | `SUPPORT_EMAIL` |
| From address | — (env only) | `EMAIL_FROM` |

No Meta or Resend credentials exist in this environment, and none are
invented: with nothing configured, CAPI events are recorded only and
`POST /email` answers 501 `NOT_CONFIGURED`.

## Auth model

- Access JWT: 15 min, HS256, verified with `shared/auth` (claims `sub`,
  `role`, `staff`, `enrolled[]`, `grants[]`, `exp`). Every admin route
  requires a bearer <redacted>; the service re-checks the exact grant, so
  the rule holds even when called directly, bypassing the gateway.
- `GET/PUT /admin/settings`: ADMIN role or the `MANAGE_SETTINGS` grant.
- `GET /admin/overview`, `GET /admin/activity`: ADMIN role or a
  `DEV_BACKEND` / `DEV_FRONTEND` grant (read-only system area).
- `POST /events`, `POST /email`: shared internal bearer token
  (`INTERNAL_SERVICE_TOKEN`), NOT the user JWT, registered outside the
  JWT group and NOT proxied by the gateway — direct service-to-service
  calls only. (The gateway's `POST /events` route stays `requireAuth`
  as today; the internal path is the supported one.)
- `POST /contact`: public.

## Event ingestion (`POST /events`)

Fixed envelope (Worker C's relay builds to this):
`{"event_id", "type", "aggregate", "aggregate_id", "user_id", "payload",
"occurred_at", "consent"}`. `type` is a DOMAIN event (e.g.
`order.completed`), validated against the known domain registry in
`handlers_events.go` — anything else is 400. The registry covers every
event the plan names as emitted (§4.2–§4.6) plus the legacy
`ActivityEvent` names the current Next.js app records
(`src/lib/events.ts`), so history ingested under the old names is
accepted identically.

Behaviour: persist to `activity_events`, deduped by `event_id` (a
duplicate returns the existing row with 200 and `deduped:true`, never
a second row and never a second fan-out; the `UNIQUE` constraint on
`activity_events.event_id` is migration 000002). Fresh events answer
201, both with `{"event_id", "accepted": true, "deduped": bool}`. The
full envelope rides in the row's `metadata` JSONB.

### Meta CAPI fan-out

Only three domain events produce CAPI events (plan §8, "server-side is
the record of truth"): `user.verified` → `CompleteRegistration`,
`order.completed` → `Purchase` (value = order total, currency,
programme slug from the payload), `waitlist.signed_up` → `Lead`
(programme slug). Legacy `EMAIL_VERIFIED` / `CHECKOUT_COMPLETED` map
to the same CAPI events. `PageView` / `ViewContent` / `Search` are
Pixel-only and never server-sent.

Rules: consent=false logs the event but never forwards it
(`skipped: no consent`); when Meta is unconfigured the event is
recorded only (`capi: unconfigured, event recorded only`); a failed
send is recorded as `failed` with the HTTP status. The outcome is
merged into the activity row's `metadata` under `"capi"` — the one
place the outcome lives — as an aggregate (`sent` when every enabled
pixel accepted, `partial` when some did, `failed` when none did)
plus one outcome per pixel under `capi.pixels` (pixel_id, status,
HTTP status). The single-pixel shape is unchanged (one entry in
`pixels`, top-level HTTP status set). A fan-out failure never fails
the ingest. The payload is the exact `buildCapiPayload` shape from
`src/lib/meta.ts` (SHA-256 of the trimmed lowercased email, shared
`event_id` for Pixel dedupe, `test_event_code` when set), posted to
`graph.facebook.com/v19.0/<pixel_id>/events` with a 5s timeout — the
same payload to every pixel, so Meta dedupes per pixel.

## Email dispatch (`POST /email`)

Body `{"to", "subject", "text", "html?"}`. When a Resend key is
configured the email is sent via the Resend HTTP API (`from` is
`EMAIL_FROM`, `reply_to` is `support_email` when set) and the provider
id is returned; when NOT configured the endpoint answers 501
`NOT_CONFIGURED` — never a fake send. A failed provider call is 500
`INTERNAL`. Ported from `src/lib/email.ts`.

## Admin overview (`GET /admin/overview`)

Counts come from this service's own tables only (`activity_events`,
`contact_submissions`); waitlist signups are counted from
`waitlist.signed_up` / `waitlist_signup` activity events. At-risk
students use the heuristic: a user with an `order.completed` (or
legacy `CHECKOUT_COMPLETED`) event but no `lesson.completed` (or
legacy `SESSION_COMPLETED`) event in the last 14 days. This is a
nudge list for student relations, not a diagnosis — a learner may
simply be between modules. No other service is called in this phase.

## Settings (`GET/PUT /admin/settings`)

`PUT` body is a key/value array:
`{"settings": [{"key": "...", "value": "..."}]}`. Keys are the closed
set `meta_pixel_id`, `meta_capi_token`, `meta_test_event_code`,
`resend_api_key`, `support_email`; unknown keys are 400. Every
successful write appends an `audit_log` row (action
`settings.updated`, actor from the JWT; details carry key names only
— never secret values). Settings values are returned in full to
admin callers and never written to logs.

## Contact (`POST /contact`)

Validates name/email/message, stores the row in
`contact_submissions`, returns 201. The submission is then notified
to the support address (`support_email` setting, else
`SUPPORT_EMAIL` env — currently the owner's Yahoo address,
megaman9237@yahoo.com, until a domain email is settled) via the
Resend dispatch. Notification is best-effort: when email is
unconfigured or the send fails, the failure is logged and the 201
still stands — the submission is never lost.

## Gaps / Phase 6 notes

- `GET /admin/contact` (admin list of contact submissions) is NOT in
  the spec and was not added. If the admin UI needs to read
  submissions, that endpoint belongs in Phase 6.

- The outbox table exists (migration 000001) but no relay runs in
  this phase: the platform service is the ingestion target, and the
  outbox-relay decision was deferred to Phase 5's content/platform
  work — the relay itself is a Phase 6/cutover concern.
- Live Meta CAPI delivery and live Resend delivery are unverified by
  design: no Meta Pixel/CAPI or Resend credentials exist in this
  environment. The send paths are covered by stub-server tests
  (httptest servers standing in for graph.facebook.com and
  api.resend.com); verification against the real providers needs
  credentials in staging.

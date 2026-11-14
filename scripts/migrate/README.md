# Phase 6 — Data Migration

One-off migrator: legacy Prisma database (live Neon `neondb`) → the six
Go service databases. Schema mapping: `docs/REBUILD-DATABASE-SCHEMA.md`
§7–§9. **Do not commit or push migration output; do not run this against
production without the owner present and a Neon branch in place.**

## Files

| File | Purpose |
|---|---|
| `migrate.py` | The migrator (stdlib Python + `psql`; no new dependencies). |
| `neon_source.py` | Read-only Neon HTTPS SQL API reader (curl, never urllib). |
| `legacy_schema.sql` | Prisma-shaped source tables — synthetic source only. |
| `synthetic_source.py` | Builds the synthetic legacy DB + `reports/expected-counts.json`. |
| `verify.py` | Counts + the three spot checks + idempotency snapshot/compare. |
| `run_dry_run.sh` | Full dry run against local Postgres (see below). |
| `reports/` | Generated reports (run outputs, never committed). |

## Run order (per service)

```
identity -> catalogue (RECONCILE ONLY, no writes) -> commerce
-> learning -> content (waitlist only; blog reconciled) -> platform
```

Learning needs the user/programme id maps; commerce needs the programme
map; platform needs the user map. Catalogue content and blog posts are
already imported by the services' own import commands — the migrator
never writes them, it only reconciles by slug/code and reports gaps.

## What migrates where

| Legacy | Target | Notes |
|---|---|---|
| `User` | `identity.users` | bcrypt hash byte-for-byte; `emailVerified` → `email_verified_at`; role validated |
| `Account` | `identity.oauth_accounts` | `expires_at` epoch → timestamptz |
| `VerificationToken` | `identity.verification_tokens` | token is already a SHA-256 hex (see `src/lib/tokens.ts`); kind from `verify:`/`reset:` prefix; identifier becomes the user's email; expired rows skipped |
| `StaffPermission` | `identity.staff_permissions` | programme cuid → target programme UUID; unknown permission/programme skipped + reported |
| `Programme/Course/Lesson/CourseDocument` | — (reconcile only) | Must already be in catalogue via `catalogue/cmd/import`; missing rows are reported, never re-imported |
| `DiscountCode` | `commerce.discount_codes` | `redeemedCount` kept as stored; cross-checked vs COMPLETED orders referencing it, mismatches reported |
| `Order` | `commerce.orders` | Float money → `NUMERIC(10,2)` half-up; `idempotency_key` starts NULL |
| `Setting programme_currency` | `commerce.pricing_settings` | key `currency`, uppercased |
| `Setting` (5 known keys) | `platform.settings` | `meta_pixel_id`, `meta_capi_token`, `meta_test_event_code`, `resend_api_key`, `support_email` |
| `Setting` (anything else) | — (listed, not migrated) | Reported in `unmapped_settings`; never invent a mapping |
| completed `Order` rows | `learning.enrolments` | one per (user, programme); `order_id` = earliest COMPLETED order |
| `User.access = true` | `learning.enrolments` | one per (user, each programme in catalogue); `order_id` NULL, `granted_by` NULL |
| `SessionProgress` | `learning.session_progress` | unknown lesson/user skipped + reported |
| `MilestoneProgress` | `learning.milestone_progress` | as-is |
| `CourseScore` | `learning.course_scores` | exact stored values; verify.py recomputes them, never rewrites |
| `ActivityEvent` type `waitlist_signup` | `content.waitlist_signups` | deduped on (email, programme), earliest wins; malformed rows skipped |
| `ActivityEvent` (all) | `platform.activity_events` | types unchanged; unknown user → `user_id` NULL + reported; `event_id` = deterministic UUIDv5 of the legacy id |
| blog `content/blog/*.md` | — (reconcile only) | Slugs compared with `content.blog_posts`; both directions reported, never duplicated |
| `Session` | — (dropped) | Auth.js sessions are not portable; users sign in again once (schema doc §7.4) |

**Not migrated (no legacy source):** `announcements`, `site_pages`
(seeded by the content import), `audit_log`, `contact_submissions`,
`outbox` (services write live events only; migrated rows predate the
system — no backfilled events are emitted).

## Idempotency

Every migrated row gets a deterministic id — UUIDv5 of the legacy id
under a fixed per-entity namespace (`https://ruqqy.academy/migrate/<entity>`).
All inserts are `ON CONFLICT (id) DO NOTHING`. A second run inserts 0
rows and changes nothing (verified by the snapshot compare in the dry
run). This is a deliberate deviation from the schema doc's UUIDv7 note:
v7 ids cannot be regenerated deterministically, and a stable re-runnable
mapping matters more than the version nibble for migrated rows. New rows
created by the services after cutover use UUIDv7 as designed.

## Dry run (local, no production access)

```sh
bash scripts/migrate/run_dry_run.sh
```

Builds a synthetic legacy database (`ruqqy_legacy_synth`) mirroring the
live shape — 1 programme, 12 courses, 288 lessons, 60 documents, 5 users
(admin + 3 learners + 1 OAuth-only), 2 orders, 2 discount codes,
3 scores (including the 80/70/90/60 → 76 probe and the 69.996 →
70.00-but-not-passed edge case), 10 activity events, 7 settings —
then migrates it twice into fresh scratch databases
`ruqqy_*_migrate` on local Postgres :5433 and verifies counts, the
three spot checks, and idempotency. The `*_dev` databases are never
touched (Phase 2–5 verification data lives there).

## Production run procedure

**Owner must provide first:**
1. A Neon branch of the production project (created in the Neon console
   from `neondb` at cutover time), with a connection string for a role
   that can create databases on the branch cluster.
2. Six branch database URLs (one per service), OR one branch cluster
   URL + the six database names. The branch databases must be empty
   except for the service migrations.
3. Confirmation of the cutover window (the legacy app keeps serving
   until the frontend is pointed at the gateway; writes to legacy
   `neondb` after the branch is taken are NOT migrated — freeze or
   accept the delta).

**Steps (run from the repo root, on a machine with `psql`, Go 1.27.3,
and the Neon branch credentials in the environment — never in files):**
1. `NEON_SQL_HOST=<branch host> NEON_CONN=<branch conn string>` — the
   migrator reads the source **from the branch, not from production
   `neondb`** (the branch is the frozen copy; production stays live).
   Alternatively, dump the branch with `pg_dump` and point
   `SOURCE_DATABASE_URL` at a local restore of it.
2. Create the six branch databases. Apply each service's migrations
   with its own runner (the production path — Docker entrypoint /
   `go run ./cmd/migrate` with the branch `DATABASE_URL`).
3. Run the catalogue + content imports against the branch databases
   (`go run ./cmd/import` in `services/catalogue` and
   `services/content`). Verify: 1 programme, 12 courses, 288 lessons,
   60 documents, 15 pathways, 3 blog posts, 4 site pages.
4. `python3 scripts/migrate/migrate.py --source neon --report reports/migration-report-prod.json`
   (or omit `--source neon` when using a local `SOURCE_DATABASE_URL`
   restore). Read the report: every `skipped` list and every entry in
   `unmapped_settings`, `blog_reconcile`, `catalogue_reconcile` must be
   understood before proceeding.
5. `python3 scripts/migrate/verify.py --source neon` — all counts and
   all three spot checks must pass. Fix the source data (in the legacy
   app, then re-branch) or the migrator — never hand-edit the branch
   databases.
6. Run the migrator a second time and re-run `verify.py` with the
   snapshot compare to prove idempotency on the real data.
7. Staging pass: point the staging frontend/gateway at the branch
   databases and run the full journey (signup → verify → enrol →
   learn → score → admin). Only then promote.

**Branch promotion:** in the Neon console, promote the branch to
primary (or re-point the service `DATABASE_URL`s at the branch
databases and rename). Promotion is the only step that makes the
migrated data live.

**Rollback:** the old `neondb` is untouched by every step above — the
migrator only ever reads it (via the branch copy). Rollback = point
the frontend back at the old Next.js API routes / old `DATABASE_URL`.
No data is deleted anywhere by this migration; if the branch is
rejected at verification, drop it and re-branch from `neondb`.

## Troubleshooting

- `order ... has no target programme`: the programme slug in the legacy
  order is not in the target catalogue — run the catalogue import first.
- `NeonSource needs NEON_SQL_HOST and NEON_CONN`: no Neon credentials
  are in this sandbox by design; use the synthetic dry run, or have the
  owner supply branch credentials at run time.
- Second run inserts > 0 rows: the target databases were not the ones
  from run 1, or rows were hand-edited between runs. Investigate before
  proceeding.

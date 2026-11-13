# Content service

Owns blog posts, waitlist signups, marketing-page copy and
information-board announcements. See `docs/REBUILD-BACKEND-PLAN.md`
§4.6, `docs/REBUILD-DATABASE-SCHEMA.md` §5 and
`docs/api/content.yaml`.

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

# There is no psql in this sandbox (neither system nor in the pg16
# bundle) and no Python Postgres driver — use the Go migrate command
# below to create databases, and the service / tests for reads. Do not
# install a psql just for this; the migrate command covers creation.

# 2. Apply migrations (creates the database when missing; idempotent):
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_content_dev
go run ./cmd/migrate

# 3. Import the seed content (idempotent; re-run = 0 changes):
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_content_dev
go run ./cmd/import

# 4. Run (from the repo root, with the Go toolchain on PATH):
export PATH=$HOME/workspace/tools/go/bin:$PATH
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_content_dev
export JWT_SECRET=dev-only-change-me   # must match identity's and the gateway's value
go run ./services/content
```

The service listens on `:8085` by default (`PORT`). `/health` is liveness,
`/ready` checks the database. The gateway forwards the full path, so the
service serves `/api/v1/content/...` directly.

## Environment

See `.env.example`. The only required variable is `DATABASE_URL`.
`JWT_SECRET` falls back to a dev-only value with a warning when unset —
never run production that way. `CATALOGUE_URL` (default
`http://localhost:8082`) is the catalogue service direct — programme
slug → id resolution for board reads/writes. `PUBLIC_BASE_URL`
(default `http://localhost:8080`) is the public site base URL used for
RSS item links.

## API model

- Public reads (blog list/get/feed, general board, site pages,
  waitlist signup) return published rows only; unpublished rows read as
  404.
- Blog workflow: `POST /blog` creates a **draft** (a `status` of
  `"published"` in the create body is 400 — publish only via `PUT`).
  `PUT /blog/:slug` with `status: "published"` publishes (sets
  `published_at`, writes a `blog.published` outbox row in the same
  transaction); publishing an already-published post is a no-op for
  the transition (200, `published_at` unchanged, no second event);
  `status: "draft"` unpublishes (`published_at` cleared). Any other
  status value is 400. Blog and site-page writes are **ADMIN-only**
  (Phase 5 decision — the plan names the routes "Admin" without fixing
  a grant, and no staff grant covers blog/pages; see
  `docs/api/content.yaml`).
- Information boards: one `announcements` table, `programme_id` NULL
  = general board, set = that programme's board. `GET /boards` is
  public; `GET /boards/:programmeSlug` needs an enrolled learner (the
  JWT's `enrolled[]` claim), staff with a `MANAGE_COURSES` grant
  scoped to that programme (or all programmes), or ADMIN — everyone
  else gets 403, including anonymous callers. Announcement writes:
  general board needs ADMIN or `MANAGE_SETTINGS`; a programme board
  needs `MANAGE_COURSES` scoped to that programme (or all programmes)
  or ADMIN. The grant is checked against the announcement's own board
  on PUT/DELETE. Deletes never hard-delete: DELETE unpublishes
  (`published=false`, `published_at` cleared) and returns the row,
  HTTP 200.
- Waitlist: validation matches the current Next.js route
  (`src/app/api/waitlist/route.ts`) exactly (email regex, slug regex,
  email trimmed + lowercased). A duplicate (same email+programme)
  returns the existing signup with 200, never an error. New signups
  write a `waitlist.signed_up` outbox row in the same transaction.
  The pathway interest form submits here with `programme` = the
  pathway slug. `GET /waitlist` (ADMIN) is cursor-paginated.
- Marketing pages: `GET /pages/:slug` for `faq`, `why-ruqqi`,
  `about`, `contact`; any other slug is 404. `PUT /pages/:slug`
  (ADMIN) upserts within those four slugs.
- RSS: `GET /blog/feed` serves RSS 2.0 of the published posts,
  newest first (up to 50).
- Pagination is cursor-based (`?cursor=&limit=`, default 20, max 100);
  the cursor is base64url(`<RFC3339Nano>|<id>`) over the
  (`published_at`|`created_at` DESC, `id` DESC) ordering — see
  `pagination.go`. A malformed cursor is treated as the first page.

## Events

`blog.published` and `waitlist.signed_up` are written to the service's
`outbox` table in the same transaction as the state change (the
identity service's pattern — see `pgstore.go insertOutbox`).

## Outbox relay

One relay goroutine (started in `main.go`, `shared/relay`) delivers
unpublished outbox rows to the platform service's
`POST /api/v1/platform/events`, oldest first, and marks each row
published only after the platform answers 2xx. Delivery is
at-least-once — the platform dedupes by `event_id` — so a failed
delivery is retried on the next tick, never dropped. The relay stays
disabled (with a warning) when `PLATFORM_URL` or
`INTERNAL_SERVICE_TOKEN` is unset. `ListOutbox` exists for
verification and debugging.

## Import

`cmd/import` loads the seed content from the repo's files into the
database, idempotently:

```sh
export DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_content_dev
go run ./cmd/import
```

It imports the 3 blog posts from `content/blog/*.md` (frontmatter:
title, slug, date, category, excerpt, readMinutes; author defaults
to "Ruqqi Academy") as **published** posts with `published_at` = the
frontmatter date, and seeds the 4 marketing pages from the transcribed
live copy in `cmd/import/seed_pages.go` (FAQ + Why Ruqqi from
`src/app/page.tsx`, About from `src/app/layout.tsx`'s mission footer
+ the first-cohort band). Upserts use the natural keys
(`blog_posts(slug)`, `site_pages(slug)`) and update only source-derived
columns when they differ; a post's `status` is never touched on update
(a post unpublished by an admin stays unpublished) and rows are never
deleted. The whole import runs in one transaction and prints a
per-table created/updated/unchanged summary; a second run reports 0
created and 0 updated everywhere.

Note on the contact page: no live contact copy exists — the live site
has no contact page, only a `mailto:` link to `SUPPORT_EMAIL` (unset
in `.env.example`). The page is seeded with its title and empty blocks
so `GET /pages/contact` answers 200 with the expected shape; the owner
supplies the copy before the page is linked anywhere. Do not invent an
address here.

## Tests

```sh
export TEST_DATABASE_URL=postgres://postgres@127.0.0.1:5433/ruqqi_content_test
go test ./...
```

Handler tests use the Store interface (fake store) and run without a
database. Store integration tests need `TEST_DATABASE_URL` and skip
when it is unset; they drop and recreate that database and apply
migrations 000001+000002. The import tests use a separate database
(`ruqqi_content_import_test`, derived from `TEST_DATABASE_URL`'s
server) so `go test ./...` can run the packages in parallel without
racing on the same database.

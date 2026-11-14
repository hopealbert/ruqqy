# Ruqqy — Backend Rebuild Plan (Go microservices)

**Status:** plan, approved direction 2026-11-12. **Owner:** lead engineer (Muse).
**Decisions already made:** Go backend · JS (Next.js) frontend · microservices · concrete plan first, backend before frontend.
**Companion doc:** `REBUILD-FRONTEND-PLAN.md` (the frontend, after this plan).

## 0. Why rebuild, in one paragraph

The live platform grew page by page — homepage, checkout, admin, permissions, design — and the foundations were never laid down first. Auth, authorisation, the schema and the API surface exist, but they accreted: pages reach straight into the database, permission checks are scattered, and there is no API contract anything else (a mobile app, Hermes, a partner) could call. The rebuild lays the foundations properly and rebuilds the site on top of them. The live site, its data and the freeCodeCamp design carry over; this is under the hood, not a redesign.

## 1. Principles

1. **The frontend never touches the database.** Every read/write goes through a versioned HTTP API.
2. **One service owns each fact.** No cross-service table reads, no shared models. Services talk over HTTP or events, never over SQL.
3. **Auth is a service, not a library call.** Identity owns users, credentials, sessions and grants; every other service trusts its tokens and enforces its own policy.
4. **Few services, sharp boundaries.** Six services plus a gateway — enough for real isolation, few enough for one engineer to operate. A service earns its existence by owning data nobody else may write.
5. **Contracts before code.** Each service ships an OpenAPI spec; the frontend is generated/typed against it. A breaking change is a new version, never a silent edit.
6. **Boring technology, chosen once.** Go 1.27.4 (pinned — same as the curriculum), Gin, `pgx` + `sqlc`, `golang-migrate`, Docker. Nothing exotic until a measured need appears.
7. **The monolith is the migration path, not the enemy.** The current Next.js app keeps serving while services come up one by one (strangler pattern). No big-bang cutover, no dark launch window.

## 2. Where we are (honest inventory, 2026-11-12)

- **Stack:** Next.js 15.5 (App Router) + TypeScript + Prisma 6.19 + PostgreSQL on Neon (London, pooled). Auth.js v5 (credentials + Google, env-gated). Deployed: frontend + API on Vercel Hobby; Docker/Coolify option built but unused.
- **Data (17 Prisma models):** `User`, `StaffPermission`, `ActivityEvent`, `Account`, `Session`, `VerificationToken`, `Programme`, `Course`, `Lesson`, `CourseDocument`, `SessionProgress`, `CourseScore`, `Setting`, `DiscountCode`, `Order`, `MilestoneProgress` (+ `Role`, `DiscountType`, `OrderStatus` enums). Content: 1 programme, 12 courses, 288 lessons, 60 documents, 3 blog posts (Markdown files, not DB), 15 pathway definitions (code, not DB).
- **API surface today (14 routes, all inside Next.js):** auth — signup, forgot-password, reset-password, resend-verification, `[...nextauth]`; checkout — validate, complete; `me`; progress — session, milestone, score, state; waitlist. Pages call Prisma directly in many places.
- **Features to preserve:** per-programme commerce (free checkout now, Stripe seam later), staff permissions (scoped per programme), weighted scoring (20/15/35/30, 70% pass), waitlist via `ActivityEvent`, Resend email, Meta Pixel/CAPI events, cookie consent, WCAG AA, public programme pages + previews, search, blog, pathways.
- **What does NOT survive:** direct Prisma access from pages, Auth.js sessions as the auth model, ad-hoc permission checks in page code, Markdown-file blog as the only store (content moves to a service; files remain the authoring format).

## 3. Target architecture

```
                 ┌────────────────────────────────────────────┐
  Browser / app  │  Next.js frontend (Vercel) — no DB access  │
                 └───────────────┬────────────────────────────┘
                                 │ HTTPS, cookies (access+refresh)
                 ┌───────────────▼────────────────────────────┐
                 │  API Gateway (Go) — one public entrypoint  │
                 │  routing · JWT verify · rate limit · CORS  │
                 │  request-id · logging · versioning /v1     │
                 └───────┬──────┬──────┬──────┬──────┬────────┘
            ┌────────────┘      │      │      │      └────────────┐
            ▼                   ▼      ▼      ▼                   ▼
      identity           catalogue learning commerce        content
      service            service   service  service         service
            │                   │      │      │                   │
            └────────────┬──────┴──────┴──────┴─────────┬─────────┘
                         ▼                              ▼
                 platform-service              (events, audit,
                 settings · admin ·           email, webhooks)
                 activity log · outbox
                         │
                         ▼
              PostgreSQL (Neon) — one database PER SERVICE
              (separate DBs on the same cluster; schemas
               isolated; no cross-service SQL, ever)
```

**Deployment:** Go services as Docker images on Coolify (Hostinger VPS, KVM 2 — the option already built and verified in layout; the Docker/Coolify files exist in the repo). Gateway is the only service with a public port; the rest sit on the private Coolify network. Frontend stays on Vercel. Environments: `dev` (docker-compose, local Postgres), `staging` (Coolify, Neon branch), `prod` (Coolify, Neon prod).

**Shared Go module** (`internal/shared` in the monorepo, or a `pkg/` package): HTTP helpers, error envelope, request-id + structured logging, JWT verify, validation helpers, config loader, outbox writer. Services import it; they do **not** import each other.

## 4. Service catalogue

Six services + gateway. Each entry: what it owns (tables), its API, the events it emits.

### 4.1 Gateway — `gateway`
- Owns: nothing (stateless). Routes `/api/v1/*` to services; verifies access JWTs; enforces per-route auth policy (public / authenticated / role); rate-limits (per IP + per user); CORS; request-id generation and propagation; access logging.
- No business logic. A request that needs two services is composed by the frontend or by the owning service — never by the gateway.

### 4.2 Identity service — `identity`
- **Owns:** `users`, `oauth_accounts`, `refresh_tokens` (server-side session records), `verification_tokens`, `staff_permissions`. Roles are a `role` enum on `users`, not a table.
- **Migrates from:** `User`, `Account`, `Session`, `VerificationToken`, `StaffPermission`, `Role`.
- **API (all `/api/v1/identity`):**
  - `POST /auth/signup` — email/username + password → user (unverified) + verification email. 201.
  - `POST /auth/verify-email` — token → verified. Also `POST /auth/resend-verification`.
  - `POST /auth/signin` — identifier + password → access JWT (15 min) + refresh token (rotating, httpOnly cookie). 401 on bad credentials, 403 if unverified.
  - `POST /auth/refresh` — rotating refresh → new access + new refresh; old refresh revoked (reuse = revoke whole family).
  - `POST /auth/signout` — revoke refresh token(s).
  - `POST /auth/forgot-password`, `POST /auth/reset-password` — token flow, single-use, 1h expiry.
  - `GET /auth/google` / `GET /auth/google/callback` — OAuth2 code flow; links or creates user; same token pair out.
  - `GET /me` — current user (id, name, email, role, enrolled programme slugs, staff flag).
  - `PATCH /me` — profile (name); `POST /me/change-password`.
  - `GET /admin/users`, `PATCH /admin/users/:id` (role/access), `GET /admin/users/:id/permissions`, `PUT /admin/users/:id/permissions` — admin only; permission grants are the scoped model from today (see §6).
- **Emits:** `user.created`, `user.verified`, `user.signed_in`, `password.reset`, `permissions.changed`.
- **Auth workflow (detail):** registration creates the user `UNVERIFIED`; nothing that needs a verified email (enrolment, checkout) works until verification. Passwords: bcrypt, cost 12. Google accounts are verified by definition. Sessions are server-side records (refresh token hash + device label + expiry), so sign-out and "sign out everywhere" are real operations. Access JWT is a bearer token carrying `sub`, `role`, `staff`, `enrolled[]` (programme slugs, refreshed on enrolment) and `exp`; it is **not** the session — losing it costs at most 15 minutes.

### 4.3 Catalogue service — `catalogue`
- **Owns:** `programmes`, `courses`, `lessons`, `course_documents`, `programme_documents` (the six programme docs), `pathways`.
- **Migrates from:** `Programme`, `Course`, `Lesson`, `CourseDocument` + the Markdown content files + the pathway definitions in code (they become rows).
- **API (`/api/v1/catalogue`):**
  - `GET /programmes` — list (public, with price/currency, module/session counts).
  - `GET /programmes/:slug` — programme + module list + counts + capstone summary (public sales page data).
  - `GET /programmes/:slug/documents/:docSlug` — member document (authenticated + enrolled, or admin override).
  - `GET /courses/:slug` — module overview (authenticated; enrolled users get progress summary inline).
  - `GET /courses/:slug/lessons/:n` — lesson content (gated: enrolled, or preview n ∈ {1,2} of the first module).
  - `GET /programmes/:slug/preview/:n` — public preview lessons (n = 1, 2).
  - `GET /search?q=` — title search across programmes, courses, lessons, pathways, articles.
  - Admin (staff, programme-scoped): `POST/PUT/DELETE /programmes`, `/courses`, `/lessons`, `/documents` + publish toggles.
- **Emits:** `programme.updated`, `lesson.published`. **Consumes:** `user.enrolled` (to resolve "what can this user see" — via the token's `enrolled[]`, not a lookup).

### 4.4 Learning service — `learning`
- **Owns:** `enrolments`, `session_progress`, `milestone_progress`, `course_scores`.
- **Migrates from:** `SessionProgress`, `MilestoneProgress`, `CourseScore` (+ enrolment, currently derived from `Order` — becomes its own table, see §5).
- **API (`/api/v1/learning`):**
  - `GET /dashboard` — resume target (next incomplete session), per-programme progress %, current lesson, capstone + certificate state.
  - `GET /programmes/:slug/progress` — per-module progress for an enrolled user.
  - `POST /sessions/:lessonId/complete` — mark complete (idempotent; validates enrolment first).
  - `POST /milestones/:id/complete`, `POST /scores` (graded items: exercise/quiz/project/exam) — writes go through the existing weighted-score rules (20/15/35/30, 70% pass) — the maths is unchanged, only the owner changes.
  - `GET /scores` — enrolled courses with component breakdown + pass state (the current /scores page, as an API).
  - `GET /calendar` — study plan derived from enrolment + progress.
- **Emits:** `lesson.completed`, `milestone.completed`, `course.passed`, `capstone.graded`. **Consumes:** `order.completed` → creates enrolment; `user.created` → nothing (lazy).

### 4.5 Commerce service — `commerce`
- **Owns:** `orders`, `discount_codes`, `pricing_settings` (programme price + currency).
- **Migrates from:** `Order`, `DiscountCode`, `Setting` (pricing subset).
- **API (`/api/v1/commerce`):**
  - `GET /programmes/:slug/pricing` — price, currency, active discounts.
  - `POST /checkout/validate` — discount code check (expiry, max redemptions, scope).
  - `POST /checkout/complete` — creates the order; **charge step is the isolated `processCharge()` seam** (free today; Stripe wires in later — payment processing stays deferred until traction, per the owner's decision).
  - `GET /admin/orders`, `GET /admin/discounts`, `POST /admin/discounts` — pricing staff only.
- **Emits:** `order.completed` (→ learning creates the enrolment; → platform logs the Purchase event for Meta CAPI). **Idempotency:** checkout carries an idempotency key; a retried completion returns the original order, never a second enrolment.
- **Rule carried over:** commerce is per programme; one completed order opens the whole programme; modules are never gated individually; `User.access` (owner override) lives in identity.

### 4.6 Content service — `content`
- **Owns:** `blog_posts`, `waitlist_signups`, `site_pages` (marketing-page copy: FAQ, Why Ruqqy, About, Contact), `announcements` (information boards — see below). Pathway pages live in the catalogue service (`pathways` table), not here.
- **Information boards (owner requirement, 2026-11-12):** two boards — a **general board** (academy-wide announcements, public) and a **programme board per programme** (announcements for that programme's learners only; enrolment or staff required to read). One `announcements` table, `programme_id` NULL = general board, set = that programme's board. Admin writes: programme boards via MANAGE_COURSES scoped to the programme; the general board via ADMIN or MANAGE_SETTINGS. Boards are announcement lists (title + body + published date), not discussion threads — no replies, no comments.
- **Migrates from:** Markdown blog files (become rows; files stay the authoring format — publish = import), pathway definitions, `ActivityEvent` rows of type `waitlist_signup` (history stays in platform; new signups write here **and** emit an event).
- **Blog as a system (first-class, not a bolt-on):** `blog_posts` carries `slug, title, excerpt, body, category, author, status (draft/published), published_at, read_minutes, seo_title, seo_description, cover_image`. Authoring flow: write in Markdown → import as **draft** → review → **publish** (publish sets `published_at` and emits `blog.published`). Drafts are never served publicly. The service also serves `GET /blog/feed` (RSS) and feeds the sitemap.
- **API (`/api/v1/content`):**
  - `GET /blog`, `GET /blog/:slug` — public, published posts only (title, excerpt, body, category, read minutes).
  - `GET /pathways/:slug` — pathway page data + interest form target.
  - `GET /pages/:slug` — marketing-page copy for `faq`, `why-ruqqy`, `about`, `contact` (title + structured blocks) — the dedicated pages in the frontend plan read from here, not from hardcoded page text.
  - `GET /boards` — the general board (public, published announcements, newest first).
  - `GET /boards/:programmeSlug` — that programme's board (enrolled learners or staff; others 403).
  - Admin: `POST /announcements`, `PUT /announcements/:id`, `DELETE /announcements/:id` (delete = unpublish, per the catalogue convention).
  - `POST /waitlist` — `{email, programme}` → validated, stored, confirmation.
  - Admin: `POST/PUT /blog` (create/edit/publish), `GET /waitlist` (export), `PUT /pages/:slug`.
- **Emits:** `waitlist.signed_up`, `blog.published`.

### 4.7 Platform service — `platform`
- **Owns:** `settings` (non-pricing), `activity_events`, `audit_log`, `outbox`, `webhook_deliveries`, `contact_submissions` (the /contact form).
- **Migrates from:** `Setting` (non-pricing), `ActivityEvent`.
- **API (`/api/v1/platform`):**
  - `GET /admin/overview` — at-risk students, recent events, counts (admin).
  - `GET /admin/activity` — the event log, filterable (this is the feed Hermes will read for student relations).
  - `POST /events` — internal ingestion endpoint (services post their domain events here; platform persists + fans out to webhooks/email).
  - `GET /admin/settings`, `PUT /admin/settings` — settings staff only (Meta Pixel, Resend, support email…).
- **Owns email dispatch** (Resend) and the Meta Conversions API server events (CompleteRegistration, Purchase) — triggered by consumed events, not by page code.

## 5. Data strategy

- **One database per service** on the Neon cluster (separate databases, not just schemas — the isolation must survive a move). Shared cluster keeps cost at ~zero while the product is pre-traction.
- **Migrations per service** (`golang-migrate`, `migrations/` inside each service repo dir; `migrate up` runs in the Docker entrypoint — the pattern the repo's Dockerfile already uses).
- **No cross-service SQL.** If service B needs a fact from service A, it calls A's API or reads A's event. The one deliberate exception: the gateway trusts JWT claims (`enrolled[]`) — a cached copy, refreshed at enrolment, never a join.
- **Events + outbox (DECIDED Phase 5 — see §12 decision 1):** every state change that another service cares about is written to that service's `outbox` table in the same transaction as the change. Each producing service (identity, catalogue, learning, commerce, content) owns an identical outbox table (`event_id UUID UNIQUE`, `aggregate`, `aggregate_id`, `type`, `payload JSONB`, `created_at`, `published_at`, pending index on `created_at WHERE published_at IS NULL` — schema doc §§1–6); the platform service's own outbox table exists but nothing writes to it (the platform is a consumer, not a producer). A relay goroutine inside each producing service (`shared/relay`, started from the service's `main`) polls its own outbox for unpublished rows, oldest first, and POSTs each to the platform ingestion endpoint `POST /api/v1/platform/events` with the FIXED envelope `{"event_id", "type", "aggregate", "aggregate_id", "user_id" (from the stored payload when present, else null), "payload", "occurred_at" (RFC 3339), "consent" (from the stored payload when present, else false)}`, authenticated with the shared `INTERNAL_SERVICE_TOKEN` bearer token. The relay calls the platform service directly (`PLATFORM_URL`, default `http://localhost:8086`), never through the gateway (the gateway's `/platform/events` route requires a user JWT). A row is marked `published_at` only after the platform answers 2xx; a failed delivery is logged and retried on the next tick — never dropped, never a crash-loop. Delivery is at-least-once and the platform dedupes by `event_id` (201 fresh, 200 `deduped:true` on a repeat), so a redelivery after a crash is safe. Relay contract (same in every service; see each service's README): `PLATFORM_URL`, `INTERNAL_SERVICE_TOKEN`, `RELAY_TICK_SECONDS` (default 5), `RELAY_BATCH_SIZE` (default 50); when the URL or token is unset the relay logs a warning at startup and stays disabled while the service keeps running. If volume ever justifies it, swap the HTTPS transport for NATS without changing producers (the outbox is the seam). Event inventory (writers verified Phase 5): identity `user.created` / `user.verified` / `password.reset` / `permissions.changed`; catalogue `programme.updated` / `lesson.published`; learning `lesson.completed` / `milestone.completed` / `course.passed` (fires once per pass transition); commerce `order.completed` (exactly one per order); content `blog.published` / `waitlist.signed_up`. Content's relay goroutine is still open (Worker A owns `services/content/` — its outbox writers and table exist, the relay start is not wired yet). `capstone.graded` has no writer: no store method grades a capstone today. Webhook delivery retries beyond logging are out of scope: the `webhook_deliveries` table records attempts when the platform fans out to a webhook, and nothing retries them yet.
- **Migration from today's data:** a one-off Go migrator reads the current Prisma database and writes into the new per-service databases (users + grants + orders + progress + scores + catalogue + settings), mapping IDs 1:1 so URLs and references keep working. Run against a Neon branch first, verified by row counts + spot checks; cutover only after the new system reads its own migrated copy in staging.
- **Content files:** the 288 lesson Markdown files + 60 documents remain the content source of truth; the catalogue service imports them at deploy/seed (the current seed logic, ported to Go). Blog posts move to the content service's table; the Markdown files remain the authoring format.

## 6. Authorisation model

Carried over from the current system, made explicit and central:

- **Roles:** `USER`, `ADMIN` (super admin). Staff are users with grants.
- **Grants (`staff_permissions`):** `MANAGE_USERS`; `MANAGE_COURSES` scoped **per programme** (a grant row carries `programme_id`, nullable = all programmes); `MANAGE_PRICING`; `MANAGE_SETTINGS`; `DEV_BACKEND`, `DEV_FRONTEND` (read-only system area + activity log). Only ADMIN grants or revokes.
- **Enforcement, two layers:** the gateway holds a route policy table (which routes need auth, which need which grant) and rejects early; each service re-checks the grant against the resource (e.g. a content edit for programme X requires `MANAGE_COURSES` with `programme_id = X` or null). Never trust the frontend's menu to hide things — hidden menu items are UX, not security.
- **Owner override:** `User.access` (identity) bypasses programme gating for the owner only.
- **Audit:** every admin write lands in `audit_log` (who, what, when, before/after where it matters).

## 7. API contract (all services)

- **Base:** `/api/v1/...` behind the gateway. Version in the URL; breaking changes bump the version.
- **Envelope:** success `{ "data": … }`; error `{ "error": { "code": "VALIDATION_FAILED", "message": "…", "details": […] } }`. Codes are stable strings (`UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `VALIDATION_FAILED`, `CONFLICT`, `RATE_LIMITED`, `INTERNAL`).
- **Auth:** `Authorization: Bearer <access JWT>` for service-to-service and API clients; browser flows use httpOnly cookies set by identity (access 15 min, refresh rotating). CSRF protection on cookie-authenticated mutations (same-site + token).
- **Pagination:** cursor-based (`?cursor=&limit=`, default 20, max 100); responses carry `next_cursor`.
- **Validation:** request bodies validated at the handler (typed structs + validators); unknown fields rejected in strict mode for writes.
- **Idempotency:** `Idempotency-Key` header on `POST /checkout/complete` and `POST /sessions/:id/complete` (safe retries).
- **Rate limits:** auth endpoints 5/min/IP (burst 10); general API 300/min/user; public catalogue 600/min/IP. Gateway returns `429` with `Retry-After`.
- **Docs:** OpenAPI 3.1 per service, generated from handler annotations (`swag`-style or hand-maintained YAML — decision: hand-maintained YAML in each service repo, reviewed in PRs, because generated specs rot silently). Frontend types are generated from the specs.
- **Errors in the frontend:** the gateway never leaks stack traces; 5xx returns `INTERNAL` + request-id only.

## 8. Tracking & analytics — Meta Pixel + Conversions API (first-class)

Tracking is a system, not a snippet pasted into the layout. The frontend owns the browser Pixel; the platform service owns the server-side Conversions API (CAPI); the two are deduplicated by a shared `event_id` so one action is never counted twice.

**Event catalogue** (the complete list — no event fires unless it is on this table):

| Event | Trigger | Fires | Key params |
|---|---|---|---|
| `PageView` | every page load | Pixel | page, referrer |
| `ViewContent` | programme page, pathway page, blog article viewed | Pixel | content_type, content_id |
| `Search` | a search is submitted | Pixel | search_string |
| `Lead` | waitlist signup, pathway interest submitted | Pixel + CAPI | programme slug |
| `CompleteRegistration` | email verified / account created | Pixel + CAPI | — |
| `Purchase` | order completed (free checkout included) | Pixel + CAPI | value (0 while free), currency, programme slug |

**Rules:**
- **Consent first.** No Pixel loads and no CAPI event fires until cookie consent is given (the existing consent gate stays). Declined consent = no tracking at all, and the site works identically.
- **Deduplication.** Client and server events for the same action share one `event_id` (generated at the action, passed through). Meta dedupes on it; the platform service logs both sides for audit.
- **Server-side is the record of truth.** CAPI events are dispatched by the platform service from consumed domain events (`user.verified` → CompleteRegistration, `order.completed` → Purchase, `waitlist.signed_up` → Lead) — never by page code. If the browser blocks the Pixel, the server event still lands.
- **Config lives in settings, at runtime** (platform service): a `meta_pixels` list of ad
  pixels — `[{pixel_id, capi_access_token, label, enabled}]`. A pixel is added, enabled,
  disabled or removed in admin settings any time ads are running, with **no rebuild and
  no redeploy**: the browser fetches the enabled pixel IDs from
  `GET /api/v1/platform/public/meta-pixels` (IDs only — tokens never leave the service)
  on every page load, and the platform service sends server events to every enabled
  pixel with a token. The legacy single keys (`meta_pixel_id` / `meta_capi_token`,
  else the env fallbacks `NEXT_PUBLIC_META_PIXEL_ID` / `META_CAPI_ACCESS_TOKEN`) apply
  only while no pixel list is saved. The build-time env pixel is a local-dev fallback
  only and stays unset in production.
- **Multiple pixels, one event.** Every mapped event is sent to every enabled pixel,
  browser and server-side, with the SAME shared `event_id` — Meta dedupes per pixel,
  so one action is never counted twice per pixel. The CAPI outcome is recorded per
  pixel in the activity row's metadata (`capi.pixels`); the aggregate status is
  `sent` (all), `partial` (some), `failed` (none), plus `skipped_no_consent` and
  `unconfigured` as before.
- **Verification:** every event is checkable in Meta Events Manager (test events in staging, live in prod); the plan's Phase 5 exit criteria include a verified event for each row of the table.
- **Deferred, unchanged:** Meta 2FA and any ad spend wait until the owner is ready to run ads. Tracking is only needed while ads are running — with no pixel configured, nothing loads and nothing is sent.

## 9. Cross-cutting

- **Config:** 12-factor env vars per service; secrets only via Coolify env (never in the repo, never in logs). Required vars documented in each service's README with a `.env.example`.
- **Logging:** structured JSON logs, `request_id` propagated via header, `service`, `user_id` (when known). No PII in logs.
- **Health:** every service exposes `GET /health` (liveness) and `GET /ready` (DB reachable). Gateway aggregates for Coolify health checks.
- **Testing (per service):** unit tests for handlers + domain rules (scoring maths, permission checks, discount validation); contract tests against the OpenAPI spec; integration tests with a real Postgres (testcontainers or docker-compose service). Target: the rules that move money or grades (checkout, scoring, permissions) are covered before any other test is written.
- **CI (GitHub Actions):** per-service `go vet` + `gofmt` + `go test` + Docker build on PR; `main` builds and pushes images; Coolify auto-deploys staging on `main`, prod on tag/release.
- **Observability (Phase 2, not Day 1):** metrics endpoint (request counts/latencies per route) + centralised logs via Coolify; alerts on 5xx rate and gateway latency. No tracing vendor until the second service boundary hurts.

## 10. Build sequence (backend first)

| Phase | What ships | Done when |
|---|---|---|
| **0 — Foundations** | Monorepo layout (`services/*`, `shared/`), Go workspace, CI, docker-compose dev stack, gateway skeleton (routing, JWT verify, rate limit, request-id), shared errors/logging/validation, OpenAPI template | `GET /health` on gateway + one passthrough route; CI green |
| **1 — Identity** | Full auth workflow (§4.2), grants model, `GET /me`; migrator skeleton | Sign-up → verify → sign-in → refresh → sign-out works end-to-end against the service; tests cover password/refresh/revoke paths |
| **2 — Catalogue (read)** | Public programme/course/lesson/preview/search reads; marketing pages (`/programmes`, `/curriculum`, `/why-ruqqy`, `/faq`, `/about`, `/contact`) served from catalogue + content APIs | Homepage + programme page + the new marketing pages can render from the API alone (no Prisma in the frontend) |
| **3 — Learning** | Enrolments (from order events), progress, milestones, scores, dashboard, calendar | A test user can enrol (manually seeded order) and complete sessions with scores computed identically to today (probe: 80/70/90/60 → 76, pass) |
| **4 — Commerce** | Pricing, discount validation, free checkout, idempotent completion, order → enrolment event | Free checkout grants the programme end-to-end through the event chain |
| **5 — Content + Platform** | Blog, pathways, waitlist, information boards (general + per-programme), settings, activity log, email dispatch, Meta CAPI events | Blog + waitlist + boards + admin overview live; events flow service → platform → email/webhook |
| **6 — Cutover** | Frontend switches route by route (strangler); data migration runs on a Neon branch and is verified; staging runs the full system; prod cutover with rollback = point the frontend back at the old API routes | Every page's data comes from Go; old Next.js API routes deleted; a full end-to-end pass (signup → enrol → learn → score → admin) succeeds on prod |

**Ordering rule:** identity first because everything else hangs off tokens; catalogue-read second because it unblocks the frontend early; commerce before content because enrolment is the product's spine.

## 11. Risks (stated plainly)

- **Microservices cost is real.** Six services + gateway is six deploys, six logs, six failure modes — for a pre-traction product. Mitigation: few services, one repo, one deploy pipeline, one Postgres cluster; the boundaries are the point (identity and commerce must be independently trustworthy), the count is kept low on purpose.
- **Distributed consistency.** An order completing and an enrolment appearing are two writes in two services. Mitigation: outbox + idempotent consumers; the UI treats "order complete, enrolment provisioning" as a visible state, never as an error.
- **Auth complexity is the blast radius.** A bug in identity locks everyone out. Mitigation: identity ships first, is tested hardest, and the old Auth.js path remains as the rollback until Phase 6.
- **Ops load on one engineer.** Mitigation: Coolify manages the containers; health checks + auto-restart; staging mirrors prod so surprises happen there first.

## 12. Open decisions (need the owner, not the plan)

1. **Events transport — DECIDED (Phase 5):** outbox + HTTPS to the platform service. Each service writes domain events to its own outbox table in the same transaction as the state change, and a relay goroutine in the service (`shared/relay`) POSTs them to the platform's `POST /api/v1/platform/events` with the fixed envelope, authenticated by `INTERNAL_SERVICE_TOKEN`. Reasons: the plan already chose this provisionally and nothing measured against it — no broker to operate, no new failure mode, delivery is at-least-once with platform dedupe by `event_id`, and the outbox stays the seam for a later NATS swap if volume ever justifies it. Live-verified Phase 5: a free checkout's `order.completed` and a signup's `user.created` both land in the platform activity log. (NATS from day one was rejected as one more moving part before event volume proves otherwise.)
2. **File storage for uploads** (avatars, future lesson files): S3-compatible bucket (e.g. Cloudflare R2) vs local volume on the VPS? (Recommendation: R2 — the VPS disk is not a backup strategy.)
3. **Email provider:** Resend stays (already wired) — confirm.
4. **Google OAuth client:** reuse the existing OAuth client (needs the redirect URIs updated to the gateway) — confirm access.
5. **Rate-limit store:** in-memory per gateway instance to start (single gateway replica) vs Redis now? (Recommendation: in-memory; Redis only when a second gateway replica is needed.)

## 13. What this plan deliberately does NOT include

- No redesign (design system + freeCodeCamp model carry over — see `REBUILD-FRONTEND-PLAN.md`).
- No new features (no community, no certificates, no interactive quizzes — those are the post-launch iteration, unchanged).
- No payment processing (Stripe stays deferred until traction; the seam is preserved in commerce).
- No changes to the curriculum content itself (the programme's 12 courses are a content question, separate from this rebuild).

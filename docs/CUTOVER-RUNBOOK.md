# Ruqqy — Cutover Runbook (Phase 6)

**Status:** written 2026-11-13 (Worker 4, Phase 6). **Do not execute without
the owner present for the Neon branch steps and the DNS change.**
**Companions:** `docs/REBUILD-BACKEND-PLAN.md` (§10 Phase 6, §5 events,
§12 decisions), `docs/REBUILD-FRONTEND-PLAN.md` (§9 cutover sequence),
`scripts/migrate/README.md` (the data-migration production procedure —
cited here, not duplicated), `README-DEPLOY.md` (Coolify section).

## 0. What "cutover" means here

The live site (`https://ruqqy.vercel.app`, Vercel Hobby, Neon
`neondb`, Auth.js v5 + Prisma) keeps serving throughout. The Go backend
(6 services + gateway) is deployed beside it, the data is migrated to a
Neon branch and verified, and then the frontend is switched route by
route — public first, then authed, then checkout, then admin — with one
env flag per route. Nothing is deleted until every route has run on Go
in production: Auth.js and the old Prisma paths stay in the repo as the
rollback until the final step (§7).

**Preconditions (all verified in staging 2026-11-13, see §8):** all 6
services + gateway build and pass CI; the full journey (signup → verify
→ enrol → learn → score → admin) passes through the Next.js dev server
against the local gateway; `npm run build` is green from a clean
`.next`; `tsc --noEmit` is clean.

## 1. The one flag system

There is exactly **one** cutover flag system: `src/lib/api/flags.ts`,
`apiEnabled('<FLAG>')`, env vars named `API_<FLAG>`, server-side only
(no `NEXT_PUBLIC_` prefix — a deploy can flip one route without a
client rebuild). Every flag defaults to `true` (Go path); set one to
`false` (or `0`) to roll that route back to the old Prisma/Auth.js path
independently. (Worker 2's `RUQQI_GO_*` / `src/lib/api/switches.ts`
scheme was retired 2026-11-13 and deleted; `RUQQI_GO_MENU` was dead
code — the menu reads `/api/me`, gated by `API_ME` — and has no
replacement.)

| Flag | Route / flow |
|---|---|
| `API_HOMEPAGE` | `/` homepage catalogue/blog data |
| `API_PROGRAMMES` | `/programmes` |
| `API_PROGRAMME` | `/programme/[slug]` sales page |
| `API_PREVIEW` | `/programme/[slug]/preview/[n]` |
| `API_SEARCH` | `/search` |
| `API_BLOG` | `/blog`, `/blog/[slug]` |
| `API_PAGES` | `/curriculum`, `/why-ruqqy`, `/faq`, `/about`, `/contact` |
| `API_BOARDS` | `/board`, `/programme/[slug]/board` |
| `API_PATHWAYS` | `/pathways/[slug]` |
| `API_AUTH` | sign-in / sign-up / forgot / reset / verify (identity BFF) |
| `API_WAITLIST` | `/api/waitlist` |
| `API_ME` | `/api/me` (also feeds the role-adaptive menu) |
| `API_DASHBOARD` | `/dashboard` |
| `API_COURSES` | `/courses/[code]`, `/courses/[code]/sessions/[n]`, `/api/progress/session`, `/score`, `/state` |
| `API_SCORES` | `/scores` |
| `API_CALENDAR` | `/calendar`, `/api/progress/milestone` |
| `API_ACCOUNT` | `/account` |
| `API_CHECKOUT` | `/checkout/[programme]`, `/api/checkout/*` |
| `API_ADMIN` | `/admin` layout + overview |
| `API_ADMIN_USERS` | `/admin/users` (+ `[id]`) |
| `API_ADMIN_CONTENT` | `/admin/content` |
| `API_ADMIN_PRICING` | `/admin/pricing` |
| `API_ADMIN_SYSTEM` | `/admin/system` |

**Rollback caveat — read before flipping an authed flag off:** the
legacy path needs an Auth.js session. Once sign-in itself has moved to
the identity service (`API_AUTH` on) there is no Auth.js session to fall
back to, so rolling an authed route back also needs `API_AUTH` off
(legacy sign-in). Verified in staging: with `API_DASHBOARD=false` and
a Go session, `/dashboard` answers 307 → `/signin`; with
`API_HOMEPAGE=false` the homepage renders its old file/code path
(200, "Get started" CTA, no resume link — the Go session is invisible
to the old path). The old Prisma path itself could **not** be exercised
end-to-end in this sandbox: the dev `DATABASE_URL` points at
`ruqqi_prisma_dev`, which does not exist here (only the empty
`ruqqi_prisma_build` used for builds), and there is no Postgres on
:5432. The old paths are preserved verbatim in the code; their live
behaviour against real Neon data is unverified until staging (§5).

## 2. Sequence

### Step 1 — Gateway public host + DNS (owner decision §9.1)

1. Choose the gateway host. **Recommendation: `api.ruqqy.com`.**
2. Deploy the gateway + services first (§3), then create the DNS record
   pointing at the VPS/Coolify host and let Coolify provision the Let's
   Encrypt certificate for it. The gateway is the **only** service with
   a public port; identity, catalogue, learning, commerce, content and
   platform sit on the private Coolify network.
3. Smoke-test the public gateway before anything points at it:
   `GET https://<gateway-host>/healthz` → 200, and one public read,
   e.g. `GET https://<gateway-host>/api/v1/catalogue/programmes` → 200
   with the Go programme listed.

### Step 2 — Deploy the services (VPS / Coolify)

- **Images:** one image per service from `services/Dockerfile`,
  selected by build arg:
  `docker build -f services/Dockerfile --build-arg SERVICE=<name>
  --build-arg PORT=<port> -t ruqqi-<name> .` with the repo root as
  build context (go.work + shared/ + services/ must all be visible).
  Valid `SERVICE` values: `gateway` (8080), `identity` (8081),
  `catalogue` (8082), `learning` (8083), `commerce` (8084),
  `content` (8085), `platform` (8086). CI already smoke-builds the
  gateway image this way (`docker build -f services/Dockerfile
  --build-arg SERVICE=gateway -t ruqqi-gateway:ci .`).
- **Coolify:** follow the Coolify section in `README-DEPLOY.md`
  (project from this GitHub repo; Coolify builds the images and
  manages the containers; health checks + auto-restart on). The
  frontend stays on Vercel — Coolify hosts the Go services only.
  Sizing per the plan: Hostinger KVM 2 (2 vCPU / 8 GB) is comfortable
  for Coolify + all services.
- **Per-service env (secrets via Coolify env, never in the repo):**
  every service needs `DATABASE_URL` (its own Neon database, §4),
  `PORT`, `JWT_SECRET` (one shared secret — the gateway verifies the
  tokens identity signs), and `INTERNAL_SERVICE_TOKEN` (shared bearer
  token for the outbox relay and internal calls). Identity also needs
  `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`,
  `GOOGLE_REDIRECT_URI=https://<gateway-host>/api/v1/identity/auth/google/callback`,
  `FRONTEND_URL=https://ruqqy.vercel.app`,
  `RESEND_API_KEY`, `EMAIL_FROM`; the relay needs `PLATFORM_URL`
  (private platform URL, e.g. `http://platform:8086`). Each service's
  README documents its own required vars — read it at deploy time;
  this list is the cross-service minimum, not the whole table.
- **Migrations:** each service applies its own migrations on boot
  (Docker entrypoint / `go run ./cmd/migrate` with the branch
  `DATABASE_URL` first, then the production `DATABASE_URL` after
  promotion). Verify `GET /health` and `GET /ready` on every service
  (ready = DB reachable) before proceeding.

### Step 3 — Data migration on a Neon branch (owner present)

Follow `scripts/migrate/README.md` **exactly** — the procedure is
there and is not duplicated here. In outline, and only in outline:

1. Owner creates a **Neon branch** of the production project from
   `neondb` at cutover time and supplies branch credentials (a role
   that can create databases) + six branch database URLs (one per
   service). The migrator reads the source **from the branch, never
   from production `neondb`**.
2. Create the six branch databases; apply each service's migrations;
   run the catalogue + content imports; verify 1 programme, 12
   courses, 288 lessons, 60 documents, 15 pathways, 3 blog posts,
   4 site pages.
3. Run `scripts/migrate/migrate.py` (twice, for the idempotency
   proof) and `scripts/migrate/verify.py` — all counts and all three
   spot checks must pass, including the 80/70/90/60 → 76 probe and
   the 69.996 → 70.00-but-not-passed edge case. Every `skipped` list
   and every `unmapped_settings` / `blog_reconcile` /
   `catalogue_reconcile` entry must be understood before proceeding.
   Never hand-edit the branch databases; fix source data in the
   legacy app and re-branch.
4. **Freeze warning:** writes to legacy `neondb` after the branch is
   taken are NOT migrated. Either freeze legacy writes for the
   cutover window or accept and reconcile the delta.

### Step 4 — Staging pass on the branch

Point the staging frontend/gateway at the branch databases and run the
full journey (§8 checklist) against staging with a fresh test user.
Only a green staging pass authorises promotion.

### Step 5 — Promote the branch

In the Neon console, promote the branch to primary (or re-point the
service `DATABASE_URL`s at the branch databases and rename).
Promotion is the only step that makes the migrated data live. The old
`neondb` is untouched by every step above — the migrator only ever
reads it via the branch copy — so dropping a rejected branch and
re-branching is always safe.

### Step 6 — Vercel env vars, then the per-route switch

Set in Vercel → Project → Settings → Environment Variables
(Production), then redeploy:

| Var | Value / note |
|---|---|
| `NEXT_PUBLIC_GATEWAY_URL` | `https://<gateway-host>` (e.g. `https://api.ruqqy.com`). This is the only new var the frontend needs to reach Go. |
| `RESEND_API_KEY` | Resend key (already connected; the key must be copied into Vercel — the connector credential does not become a Vercel env var by itself). Without it, account flows still complete but verification/reset/welcome/order emails are skipped. |
| `EMAIL_FROM` | From address on a domain verified in Resend, e.g. `Courses <hello@ruqqy.com>` (see §9.4 — the domain is still undecided). |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | Keep set while `API_AUTH` is off (legacy Auth.js Google). Once `API_AUTH` is on, Google goes through the gateway/identity service, which holds its own copy of the client — the Vercel pair becomes unused but harmless; remove it only with Auth.js (§7). |
| `NEXTAUTH_URL` | **Do NOT remove yet.** It must stay set to the production site URL (`https://ruqqy.vercel.app`) through the whole cutover: the new verify-email path uses it as its redirect base and the email helpers use it for links. Remove it only in §7, when Auth.js is deleted. |
| `DATABASE_URL`, `AUTH_SECRET` | Keep set through the cutover — the old paths still need them while any flag is off. Remove only in §7. |
| `NEXT_PUBLIC_META_PIXEL_ID`, `META_CAPI_ACCESS_TOKEN`, `META_TEST_EVENT_CODE` | Dev fallbacks only — leave unset. Ad pixels are managed at runtime in admin settings (`meta_pixels` list); a pixel added there is live on the next page load with no rebuild or redeploy. Nothing loads when no pixel is configured. |

**Switch order — one group at a time, verified before the next
moves** (frontend plan §9; never a big-bang flip):

1. **Public first (lowest risk):** `API_HOMEPAGE`, `API_PROGRAMMES`,
   `API_PROGRAMME`, `API_PREVIEW`, `API_SEARCH`, `API_BLOG`,
   `API_PAGES`, `API_BOARDS`, `API_PATHWAYS` — these are already `true`
   by default, so this step is: deploy with the gateway URL set and
   confirm each public page renders from Go (checklist §5).
2. **Auth:** `API_AUTH`, `API_ME`, `API_WAITLIST`. Sign-up → verify →
   sign-in with a fresh test account on production; confirm the menu
   shows the student variant with Continue Learning.
3. **Authed:** `API_DASHBOARD`, `API_COURSES`, `API_SCORES`,
   `API_CALENDAR`, `API_ACCOUNT`. Confirm dashboard resume, a lesson
   completion, and the score probe (80/70/90/60 → 76, pass).
4. **Checkout:** `API_CHECKOUT`. Free checkout on production with a
   test account; confirm the order + enrolment + dashboard resume.
5. **Admin last:** `API_ADMIN`, `API_ADMIN_USERS`,
   `API_ADMIN_CONTENT`, `API_ADMIN_PRICING`, `API_ADMIN_SYSTEM`.
   Confirm the admin overview, users, content, pricing and system
   pages load with the owner's grants.

Each group is a Vercel redeploy (env change) or, if the flags are set
in Vercel env, a single deploy with the group turned on. Wait for the
verification checklist (§5) to pass before starting the next group.

## 3. Verification checklist (after each step)

Run through with a fresh test account on the live site; record the
HTTP status / observed result for each line (the staging run of this
checklist is §8).

- [ ] Gateway `GET /healthz` → 200; each service `GET /ready` → 200.
- [ ] Homepage, `/programmes`, `/programme/go-backend-development`,
      `/programme/go-backend-development/preview/1` → 200 from Go;
      preview `/3` → 404.
- [ ] `/search?q=concurrency` returns grouped results.
- [ ] `/blog` and one article render; `/board` renders; a programme
      board renders for an enrolled user and 403s for anonymous.
- [ ] Signup → verification email arrives → verify → sign-in → 200,
      cookies set.
- [ ] `/api/me` shows the user; after free checkout it shows
      `resumeUrl` for GO101 lesson 1.
- [ ] Free checkout → order created (total 0, USD), enrolment visible,
      dashboard resume pointer correct.
- [ ] Open GO101 lesson 1 → mark complete → 200; dashboard resume
      moves to lesson 2.
- [ ] Submit score 80/70/90/60 → `weightedTotal` 76, `passed` true.
- [ ] Waitlist signup stores; contact form submits.
- [ ] Admin overview / users / content / pricing / system load (owner
      grants).
- [ ] Platform activity log shows the chain (`user.created`,
      `user.verified`, `order.completed`, `lesson.completed`).
- [ ] No 5xx in the gateway logs for the pass; no outbox rows left
      unpublished.

## 4. Rollback

**Per route (first resort):** set that route's `API_*` flag to `false`
in Vercel and redeploy. The route serves the old Prisma/Auth.js path
again. Remember the §1 caveat: rolling an authed route back also
needs `API_AUTH=false` (legacy sign-in), because the old path needs
an Auth.js session and a Go session does not count. Rolling checkout
back needs `API_AUTH=false` too, for the same reason. Public routes
roll back independently with no other flag.

**Full rollback (nuclear option):** redeploy the pre-cutover frontend
build (the last commit before Phase 6 frontend changes — all flags
off / old code path) and, if the branch was promoted, re-point the
services at the old `neondb` — or simply leave the services idle:
the old frontend talks to `neondb` directly and does not touch the
Go databases at all. No data is deleted anywhere by the migration,
and the old `neondb` was never written to by the cutover, so a full
rollback loses nothing except sign-ups / orders made on the Go side
after promotion (reconcile those from the platform activity log if
any exist).

**If the branch is rejected at verification:** drop it and re-branch
from `neondb` (§2 Step 3). Do not hand-edit branch data to force a pass.

## 5. Known pre-production gap — Google sign-in cannot complete in a browser as built

**Do not work around this at cutover; it is a backend design decision
for the coordinator, recorded here so it is not discovered live.**

`GET /api/v1/identity/auth/google/callback`
(`services/identity/handlers_auth.go`, `GoogleCallback`) verifies the
state, exchanges the code, finds-or-creates the user, signs them in
via `newSession` (which sets the httpOnly token cookies) — and then
finishes with `apierr.WriteData(w, http.StatusOK, tokens)`: a **200
JSON response** with the token pair in the body. It never redirects
the browser anywhere. A user who clicks "Sign in with Google" lands
on a raw JSON page on the gateway origin instead of back in the
academy, so Google sign-in cannot complete as a browser flow as
built. (Credential sign-in is unaffected — it goes through the BFF,
which sets the cookies on a same-origin response.)

**Fixed in review 2026-11-13 (commit with Phase 6):** the identity
callback now finishes with `302` to `FRONTEND_URL + /dashboard` after
setting the cookies (`services/identity/handlers_auth.go`,
`GoogleCallback`; covered by `TestGoogleCallbackRedirectsToFrontend`
in `handlers_test.go`, which also made the test fake track OAuth
links). The spec (`docs/api/identity.yaml`) now documents the 302.

**Remaining production condition — cookie domain.** The token cookies
are host-only (no `Domain` attribute). In local development the
frontend (`localhost:3100`) and the gateway (`localhost:8080`) share
the `localhost` host, so the cookies set at the callback reach the
frontend and the redirect completes sign-in. In production the
frontend is `ruqqy.vercel.app` and the gateway will be
`api.ruqqy.com` — different hosts, so gateway-set cookies
never reach the frontend and the user would land on `/dashboard`
signed out. Before turning Google on in production, EITHER serve the
frontend from a `ruqqy.com` subdomain and set the cookie
domain to `.ruqqy.com`, OR add a one-time exchange code: the
callback redirects to a frontend BFF endpoint with a single-use code,
and the BFF exchanges it server-side with the gateway for the session
cookies. Until one of those lands, keep Google off in production
(leave `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` unset on the
identity service — the button then does not appear — and tell users
to use email sign-in). The production callback URI, once the fix is
in, is `https://<gateway-host>/api/v1/identity/auth/google/callback`
(local: `http://localhost:8080/api/v1/identity/auth/google/callback`).

## 6. Build-time DATABASE_URL requirement

`npm run build` still needs a reachable `DATABASE_URL`, because the
session page's `generateStaticParams` calls the legacy Prisma helper.
In the sandbox the build used an empty local DB
(`ruqqi_prisma_build` on 127.0.0.1:5433); Vercel provides
`DATABASE_URL` in production, so production builds are unaffected —
but do not remove `DATABASE_URL` from Vercel until §7, or the build
itself breaks. (Worker 2 also verified a build with `DATABASE_URL`
unset succeeds via the `generateStaticParams` try/catch — do not rely
on that until it is re-verified on the production build.)

## 7. After every route is on Go (final step)

Only when the §3 checklist has passed in production with all flags on:

1. Delete Prisma, Auth.js and the old API routes from the frontend
   repo (frontend plan §9 step 5); the repo becomes frontend-only.
2. Remove `DATABASE_URL`, `AUTH_SECRET`, `NEXTAUTH_URL` and the
   Vercel `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` from Vercel.
3. Remove the `API_*` flags (they will all be permanently on — or
   keep them one release as a safety net, then remove).
4. Run the full end-to-end pass once more (signup → enrol → learn →
   score → admin) on prod.

## 8. Staging verification already done (2026-11-13, Worker 4)

Through the Next.js dev server on :3000 against the local gateway
(:8080–8086), fresh user `w4journey` / `w4journey@example.com`
(all test data deleted from the six local dev DBs afterwards; no
production data touched):

| # | Step | Result |
|---|---|---|
| 1 | Signup `POST /api/auth/signup` | 200 `{"ok":true}` |
| 2 | Verify `GET /verify-email?token=…` | 307 → `/account?verify=done` (see note) |
| 3 | Signin `POST /api/auth/signin` | 200 `{"ok":true}`, access + refresh cookies set |
| 4 | Browse `GET /programme/go-backend-development` | 200, 241,301 bytes, programme title present |
| 5 | `GET /api/me` before checkout | 200, `resumeUrl: null` |
| 6 | Free checkout `POST /api/checkout/complete` | 200, order `d39cd263-…`, total 0 USD, `alreadyEnrolled: false` |
| 7 | `GET /api/me` after checkout | 200, `resumeUrl: "/courses/go101/sessions/1"` |
| 8 | Lesson `GET /courses/go101/sessions/1` | 200, "Anatomy of a Go program" present |
| 9 | Mark complete `POST /api/progress/session` | 200 `{"ok":true,"completed":true}` |
| 10 | Score `POST /api/progress/score` 80/70/90/60 | 200 `{"ok":true,"weightedTotal":76,"passed":true}` |
| 11 | Dashboard `GET /dashboard` | 200, resume "Continue with session 2" (GO101) |
| 12 | Blog `GET /blog/your-first-week-of-go` | 200, article title present |
| 13 | General board `GET /board` | 200, "Welcome to Ruqqi" present |
| 14 | Programme board `GET /programme/go-backend-development/board` (enrolled) | 200, honest empty state "No announcements yet" (no programme announcements seeded in dev) |
| 15 | Waitlist `POST /api/waitlist` (youtube-automation) | 200 `{"ok":true}`; row confirmed in `content.waitlist_signups` |
| 16 | Contact `POST /api/contact` | 200 `{"ok":true}`; row confirmed in `platform.contact_submissions` |

**Rollback spot-check (same day):** with `API_HOMEPAGE=false` +
`API_DASHBOARD=false` the homepage rendered the old file/code path
(200, "Get started" → `/signup`, no resume link for the Go session)
and `/dashboard` answered 307 → `/signin` (old path needs an Auth.js
session); with flags on, the homepage showed "Continue learning" →
`/courses/go101/sessions/2` and the dashboard 200. Flag unification
verified by `tsc --noEmit` (clean) and `npm run build` green from a
clean `.next`.

**Notes / not verified in this sandbox:** the verify redirect went to
`http://localhost:3100/account?verify=done` because the sandbox
`.env` has `NEXTAUTH_URL=http://localhost:3100` (a Worker 1
leftover) — the verification itself succeeded; set `NEXTAUTH_URL` to
the real frontend origin in staging/production. The old Prisma path
could not be exercised against real data here (see §1). The Google
callback redirect (§5) was fixed in review and is covered by a unit
test, but is not verified by a live Google sign-in (no OAuth client
in the sandbox).

## 9. Owner decisions still open

| # | Decision | Recommendation | Status |
|---|---|---|---|
| 9.1 | Gateway public host | `api.ruqqy.com` (gateway is the only public service; DNS + Let's Encrypt via Coolify) | Open |
| 9.2 | Google OAuth client reuse | Reuse the existing OAuth client; owner checks Google Cloud Console and adds the production redirect URI `https://<gateway-host>/api/v1/identity/auth/google/callback` (local callback `http://localhost:8080/api/v1/identity/auth/google/callback`). The callback redirect itself is fixed (§5); production Google still needs the §5 cookie-domain decision (frontend on a ruqqy.com subdomain, or a one-time exchange code via the BFF). | Open |
| 9.3 | Neon branch credentials for the migration | Owner creates the branch from `neondb` at cutover time and supplies the branch connection string(s) + cutover window (see `scripts/migrate/README.md` — no branch credentials exist in this sandbox by design) | Open — needed at Step 3 |
| 9.4 | Domain email replacing `megaman9237@yahoo.com` as support | Settle a domain name + domain email, verify the domain in Resend, then set `EMAIL_FROM` (and the support address) to it. Until then the Yahoo address stays as the stopgap contact address. | Open |
| 9.5 | Meta Pixel / CAPI + Resend keys at deploy time | Meta pixels are NOT a deploy-time step: an admin adds them in admin settings (`meta_pixels` list) any time ads are running — no rebuild, no redeploy. Set `RESEND_API_KEY` + `EMAIL_FROM` in both Vercel and the platform/identity service env at deploy time. Meta 2FA / ad spend stays deferred until the owner is ready to run ads. | Open — keys needed at Step 6 |
| 9.6 | Cutover window + legacy-write freeze | Owner confirms the window; writes to legacy `neondb` after the branch is taken are not migrated (freeze or accept the delta) | Open — needed at Step 3 |

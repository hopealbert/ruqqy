# Deploying the Go Backend Engineering Curriculum platform

Stack: Next.js (App Router, TypeScript) + Prisma + PostgreSQL + Auth.js (NextAuth v5).
One auth system, one data layer, no PDF downloads — the full curriculum content lives in the
database and is editable in `/admin`.

## 1. Create the database (Neon)

1. Create a project at https://neon.tech and copy its pooled connection string
   (`postgresql://…?sslmode=require`). That is your `DATABASE_URL`.

## 2. Environment variables

Set these in Vercel → Project → Settings → Environment Variables (and in `.env` locally):

| Variable | Notes |
| --- | --- |
| `DATABASE_URL` | Neon connection string |
| `AUTH_SECRET` | `openssl rand -base64 32` |
| `NEXTAUTH_URL` | Your site URL, no trailing slash, e.g. `https://your-app.vercel.app` |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | Optional — Google sign-in (step 3) |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | The seeded administrator (step 4). Never commit real values. |
| `ADMIN_EMAIL` | Optional; defaults to a placeholder address |
| `NEXT_PUBLIC_META_PIXEL_ID` | Optional — Meta pixel (step 5). Read at **build time**: set it before deploying; changing it needs a redeploy |
| `META_CAPI_ACCESS_TOKEN` | Optional — Meta Conversions API token (step 5) |
| `META_TEST_EVENT_CODE` | Optional — Meta Test Events code while testing |
| `RESEND_API_KEY` | Optional — transactional email (step 6). Without it, email flows complete but messages are skipped |
| `EMAIL_FROM` | The From address for transactional email, e.g. `Courses <hello@yourdomain>` |
| `SUPPORT_EMAIL` | Public contact address shown on the privacy/terms pages and used as reply-to |

## 3. Google sign-in (optional)

In Google Cloud Console → APIs & Services → Credentials, create an OAuth 2.0 client (Web
application) with this authorised redirect URI:

```
<NEXTAUTH_URL>/api/auth/callback/google
```

Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` and redeploy. The "Continue with Google"
button only appears when both are set; email/username + password sign-in always works.

## 4. Migrate and seed (run once, locally, against the Neon URL)

```bash
npm install
DATABASE_URL="<your Neon URL>" npx prisma migrate deploy
DATABASE_URL="<your Neon URL>" ADMIN_USERNAME="<admin username>" ADMIN_PASSWORD="<admin password>" npm run db:seed
```

The seed does three things:

- **Admin account** — creates/ensures the administrator from `ADMIN_USERNAME` / `ADMIN_PASSWORD`
  (role ADMIN, access granted). Idempotent: safe to re-run.
- **Programme** — creates the flagship programme "Go Backend Development"
  (slug `go-backend-development`, price 0) if it does not exist yet. The migration backfills
  the same programme on an existing database and assigns every existing module to it.
- **Content import** — loads the 12-module curriculum into the `Course` / `Lesson` /
  `CourseDocument` tables **insert-missing only**, inside the Go programme. Re-running
  migrations or the seed on a redeploy never overwrites lessons, documents, programme
  details or prices you have edited in `/admin`.

## 5. Meta (Facebook) advertising (optional)

1. In Meta Business Settings, create a Pixel (dataset) and copy its ID →
   `NEXT_PUBLIC_META_PIXEL_ID`.
2. In Events Manager → Settings, generate a Conversions API access token →
   `META_CAPI_ACCESS_TOKEN`.
3. Set the variables in Vercel and redeploy (the pixel ID is baked in at build time).
4. Verify in Events Manager → Test Events (set `META_TEST_EVENT_CODE` while testing).

What fires: `PageView` on route changes; `ViewContent` when a signed-in learner opens a
lesson; `CompleteRegistration` on sign-up (both paths) **and** at checkout completion;
`Purchase` at checkout completion with the order total, currency and the programme identity
(`content_ids` = the programme slug, `content_name` = the programme title,
`content_type: "product"`). Browser and server
events share an `event_id` per event so Meta deduplicates them. Nothing loads when the
pixel is unconfigured. `/admin` shows whether Pixel and CAPI are configured (status only).

**Consent:** the pixel does not load, and server-side CAPI events are not sent, until the
visitor accepts cookies in the consent banner. Declining (or not choosing) keeps all Meta
tracking off. The choice is stored in a first-party cookie and can be changed at any time
via “Cookie settings” in the footer.

## 6. Transactional email (Resend, optional but recommended)

Email powers password reset, email verification, the welcome message and order
confirmations. Without it, every flow still completes — the sends are simply skipped
(logged as skipped), and password reset links cannot reach users.

1. Create an account at https://resend.com and verify your sending domain (add the DNS
   records Resend gives you).
2. Create an API key → `RESEND_API_KEY`.
3. Set `EMAIL_FROM` to an address on the verified domain and `SUPPORT_EMAIL` to your
   public contact inbox.
4. Set the variables in Vercel and redeploy.

## 7. Deploy to Vercel

Import the repository in Vercel, set the environment variables (step 2), and deploy. The
build runs `prisma generate && next build`. No custom build settings are needed.

## Programmes, pricing, discounts and payments

- **The sellable unit is a programme.** A programme (e.g. "Go Backend Development") is a
  complete course product containing modules (the `Course` rows: GO101–GO206 are the Go
  programme's modules). Modules are never priced or gated individually. Future products —
  YouTube automation, Facebook ads, business automation — are added as their own
  programmes, each with its own modules.
- Pricing is **per programme**: each programme carries its own price, set in `/admin` →
  Pricing & discounts, currently **0 (free)** while the product gains traction. The
  currency is a single global setting on the same page. Changing prices needs no redeploy.
- Every programme has its **own checkout** (`/checkout/<programme-slug>`) and its **own
  enrolment**: a completed order opens **every module in that programme**. The
  admin-granted `access` flag on a user remains a platform-wide override that opens every
  programme, as does the ADMIN role.
- Discount codes (percent or fixed amount, optional expiry and redemption cap) are managed
  in `/admin`. A code is either **global** (valid on every programme) or **scoped to one
  programme**; a scoped code used at another programme’s checkout is rejected with a clear
  message. Redemption counts are live in `/admin`, alongside the orders list (which shows
  the programme each order belongs to).
- Checkout always recomputes totals server-side from the programme’s price.
- **Stripe seam:** all charging goes through `processCharge()` in `src/lib/payments.ts`.
  Today it succeeds only when the total is 0 and otherwise explains that online payment is
  not enabled. When a real price is set, wire Stripe into that one function — create/confirm
  the PaymentIntent there and return its result; orders then move through `PENDING_PAYMENT`
  → `COMPLETED`. Nothing else in checkout changes.

## Legal pages

`/privacy` and `/terms` are honest template pages for a UK-operated online course product:
what data is held and why, how cookies and the Meta Pixel are used, and the contact
address (from `SUPPORT_EMAIL`). They are linked from the footer, the sign-up form and the
checkout page. Review them before launch — they describe the operator generically and
contain no registration details.

## Activity log

The `ActivityEvent` table is an append-only history of account and learning events
(`SIGNUP`, `SIGNIN`, `EMAIL_VERIFIED`, password-reset events, `SESSION_COMPLETED` /
`SESSION_REOPENED`, `SCORE_SAVED`, `MILESTONE_COMPLETED`, `CHECKOUT_COMPLETED`,
`DISCOUNT_REDEEMED`), each with a timestamp and small JSON metadata (including the
programme slug for checkout events). An admin can see a user’s recent activity on their user-detail
page. The log exists so a future student-relations integration (Hermes) can read progress
history — who is advancing, who has stalled — without schema changes; event writes never
block or break the user-facing flow.

## Content editing

`/admin` → Content manages everything the site serves: create/edit/delete programmes and,
inside them, modules, lessons (with a Markdown editor + preview) and module documents;
publish/unpublish toggles; lesson reordering; modules can be reassigned between
programmes. Pages render from the database; session and material pages are statically
generated with a one-hour revalidate, module overview pages render per request (they show
the signed-in user’s enrolment state), and admin edits call `revalidatePath`, so changes
appear without a rebuild. Dashboard totals, the calendar and navigation all derive from
the database catalogue — a programme or module added in `/admin` simply appears and is
fully trackable.

## Regenerating the bundled content

The Markdown content under `content/` and `src/data/videos.json` was produced from the
curriculum pack sources by `npm run convert` (see `scripts/`). It is a one-way import:
after seeding, the database — not these files — is the source of truth, and the seed only
imports files for rows that do not exist yet.

## Staff permissions (co-admins)

There is one **super admin** — the owner (role `ADMIN`, the seeded `admin`
account). The super admin can give any other user scoped **staff access**
from that user's page in `/admin/users` ("Staff access" panel — tick the
grants, save; saving replaces the previous set exactly). Only super admins
can open or submit that panel, promote/demote admins, or change grants.

Grants:

- **Manage users** — the `/admin/users` area (grant/revoke learner access,
  reset progress, delete users). Staff cannot change roles or permissions,
  and cannot modify or delete super-admin accounts.
- **Manage programmes** — content management, always scoped at programme
  level: either specific programmes or **All programmes**. A programme-scoped
  manager can edit, update and delete modules, lessons and documents across
  **all modules of their granted programmes**, and sees nothing outside them
  in `/admin/content`; every content action re-checks the target module's
  programme server-side. Creating a new programme or module requires the
  All-programmes grant.
- **Manage pricing** — `/admin/pricing`: per-programme prices, currency,
  discount codes (global or programme-scoped) and the orders list.
- **Manage settings** — integration status and the `/admin/system` area.
- **Backend developer** / **Frontend developer** — designations that open
  the read-only `/admin/system` page (build info, integration status as
  booleans, database reachability). Backend developers also see the recent
  activity event log there; frontend developers see aggregate event counts
  only.

Every grant change is recorded as a `PERMISSIONS_CHANGED` activity event.

**Code-level developer access is separate:** these in-app grants record
responsibility and gate the admin UI only. Actual code access stays with
this GitHub repository and its collaborator settings.

Note on the legal pages: `/privacy` and `/terms` are static pages, so the
`SUPPORT_EMAIL` shown on them is the value present **at build time** — set
it before deploying (see the env table above), or the pages fall back to
referring readers to "the support email address shown in your account
emails" instead of printing an address.

## Option B — Self-host with Coolify on a VPS (Docker)

The repo ships a production `Dockerfile` (multi-stage, Next.js standalone
output) and a `docker-compose.yml` (app + PostgreSQL). Vercel deployment
(above) is unaffected — `output: 'standalone'` is ignored by Vercel.

**Coolify, step by step:**

1. Install Coolify on the VPS (see coolify.io) and point your domain at the
   server.
2. In Coolify, create a project and add a resource from this GitHub
   repository — either **Dockerfile** mode (Coolify builds the `Dockerfile`;
   add a separate PostgreSQL database in the same project and set
   `DATABASE_URL` to it) or **Docker Compose** mode (Coolify uses the
   repo's `docker-compose.yml`, which starts the database for you).
3. Set the environment variables from the table in step 2 above in Coolify's
   environment settings (in Compose mode they are read from the project's
   env/`​.env`). `NEXT_PUBLIC_META_PIXEL_ID` must be set **before** the
   build (Coolify: mark it as a build-time variable) — same rule as Vercel.
4. Set the domain on the app service and let Coolify provision the free
   Let's Encrypt certificate. The app listens on port **3000**.
5. Deploy. On every boot the container entrypoint runs
   `prisma migrate deploy` first, so schema migrations apply automatically
   with each deploy.
6. **Seed once** (creates the admin account and the Go Backend Development
   programme with all 12 modules). Open a terminal in the running app
   container from Coolify, or from the host:
   `docker compose exec app node prisma/seed.mjs`
   (Dockerfile mode: use Coolify's container terminal with the same
   command.) The seed is insert-only — re-running it later never
   overwrites admin edits or prices.

**Backups are your responsibility on a VPS.** In Coolify, enable scheduled
backups for the PostgreSQL database (it can push them to S3-compatible
storage off the box) before you take real learners. A single VPS is also a
single point of failure — keep the Hostinger snapshot option in mind for
whole-server recovery.

**Sizing note:** 2 vCPU / 8 GB RAM (e.g. Hostinger KVM 2) is comfortable
for Coolify + this app + PostgreSQL together, including build headroom.
4 GB works but builds will be slow while the database shares the box.

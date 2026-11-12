# Ruqqi Academy — Frontend Rebuild Plan (Next.js on the Go APIs)

**Status:** plan, approved direction 2026-11-12. **Owner:** lead engineer (Muse).
**Companion doc:** `REBUILD-BACKEND-PLAN.md` — read it first; this plan is the frontend half of the same rebuild.
**Decisions already made:** Go backend (microservices) · JS frontend · the frontend is a thin client of the Go APIs.

## 0. The frontend's job, in one paragraph

The frontend is the academy's face and nothing else: pages, design, and user interaction. It holds no business rules, no database access, and no auth logic of its own. Every fact it shows comes from the Go APIs behind the gateway; every action it takes is an API call. The current Next.js app becomes this frontend — its pages, routes and design carry over; its API routes, Prisma access and Auth.js sessions are removed in phases as the backend lands.

## 1. Stack (deliberately unchanged)

- **Next.js 15.5** (App Router) + **React 19** + **TypeScript** — the current stack, kept. The rebuild changes where data comes from, not the rendering model.
- **Styling:** the existing globals + design tokens (ink `#0A2540`, amber `#FFB224`, paper `#FAF9F6`, Fraunces + Inter self-hosted). No new CSS framework, no redesign.
- **No client state library.** Server components fetch; mutations go through route handlers; the only client state is UI state (menu open, form status, toasts). If a page ever needs shared client state, that is a decision, not a dependency to add pre-emptively.
- **Fonts:** self-hosted variable woff2 (the `next/font/local` fix from 2026-11-11 stays — Google Fonts fetching at build time is banned on this project after it broke two production deploys).

## 2. How the frontend talks to the backend

- **One API client** (`src/lib/api/client.ts`): typed `fetch` wrapper against the gateway (`/api/v1/...`), generated types from the backend OpenAPI specs. Every service call goes through it — no ad-hoc `fetch` in pages.
- **Server components call the gateway directly** with the request's cookies (access token in an httpOnly cookie; the client forwards it). No token handling in page code.
- **Mutations go through thin route handlers** (`src/app/api/*` becomes a BFF layer: validate → forward to gateway → return). The handlers hold no business logic; they exist so the browser never needs the access token in JS.
- **Auth cookies:** access token (15 min, httpOnly, same-site, secure in prod) + rotating refresh token (httpOnly). A `401` from the gateway triggers one silent refresh and a retry; a second `401` sends the user to `/signin` with a `?next=` return URL.
- **Errors:** the API envelope (`{ error: { code, message } }`) maps to UI states — `UNAUTHENTICATED` → sign-in, `FORBIDDEN` → "you don't have access" page, `NOT_FOUND` → 404, `VALIDATION_FAILED` → inline field errors, anything else → a generic error state with the request-id (never a stack trace).
- **Caching:** public pages (homepage catalogue data, programme pages, blog posts, pathways) use ISR/revalidation against the catalogue/content APIs; authenticated pages are dynamic, no caching of personal data.

## 3. Auth on the frontend

- **Middleware** (`src/middleware.ts`, rewritten): protects `/dashboard`, `/account`, `/scores`, `/calendar`, `/checkout`, `/courses/*`, `/admin/*` by checking for a valid access token (refresh attempted once at the edge of the app, not in middleware itself — middleware only redirects to `/signin` when no usable token exists; the gateway is the authority on validity).
- **Menus stay role-adaptive** (the settled design: visitor / student / admin, permission-scoped admin section, Continue Learning first for students). The menu data comes from `GET /api/v1/identity/me` — role, grants and resume URL — fetched once per navigation, not per page.
- **Menu links are pages, not anchors.** Visitor menu: All Programmes → `/programmes`, Curriculum → `/curriculum`, Why Ruqqi → `/why-ruqqi`, Blog → `/blog`, FAQ → `/faq`, About → `/about`, Contact → `/contact`. The header Blog link → `/blog`. No menu item points at a homepage `/#anchor`.
- **Sign-in / sign-up / forgot / reset / verify pages** keep their current routes and design; their forms now call the identity service through the BFF handlers instead of Auth.js.
- **Google sign-in** keeps its button; the OAuth flow lands on the gateway's callback and returns the same cookie pair.

## 4. Route map (current routes → API dependencies)

**Multi-page, not anchors.** Every menu link is its own page with its own route, data and SEO — no `/#section` navigation in the menu. The homepage keeps its sections (freeCodeCamp model), but they are summaries that link out to the full pages ("See the full curriculum →").

| Route | Purpose | Depends on |
|---|---|---|
| `/` | Academy homepage (FCC model) — sections summarise and link to the pages below | catalogue (programmes), content (latest posts) |
| `/programmes` | Full catalogue page — all four schools, every certification row, with filters by school | catalogue |
| `/curriculum` | How the curriculum works — pathway structure, grading, capstone, the full certification list | catalogue, content (site pages) |
| `/why-ruqqi` | The academy's principles + mission (the "Why learn with Ruqqi" band, as a full page) | content (site pages) |
| `/faq` | Full FAQ page (all questions, grouped) | content (site pages) |
| `/about` | About the academy | content (site pages) |
| `/contact` | Contact page — form (→ platform/email) + support email | platform (contact submission) |
| `/programme/[slug]` | Public sales page + member docs (gated server-side) | catalogue |
| `/programme/[slug]/preview/[n]` | Public previews 1–2 | catalogue |
| `/pathways/[slug]` | Interest pages | content, waitlist |
| `/blog`, `/blog/[slug]` | Blog index + articles | content |
| `/board` | General information board (academy-wide announcements, public) | content |
| `/programme/[slug]/board` | Programme information board (that programme's announcements; enrolled learners or staff) | content, learning (enrolment check via token claim) |
| `/search` | Title search | catalogue search |
| `/dashboard` | Continue learning, per-module progress | learning |
| `/courses/[slug]`, `/courses/[slug]/sessions/[n]` | Module overview, lesson pages (mark complete, next session) | catalogue + learning |
| `/scores` | Weighted score breakdown | learning |
| `/calendar` | Study plan | learning |
| `/checkout/[programmeSlug]` | Free checkout (Stripe seam later) | commerce |
| `/account` | Profile, password, sign-out everywhere | identity |
| `/admin`, `/admin/users`, `/admin/content`, `/admin/pricing`, `/admin/system` | Admin (permission-gated) | platform + identity + catalogue + commerce |
| `/signin`, `/signup`, `/forgot-password`, `/reset-password`, `/verify-email` | Auth pages | identity |
| `/privacy`, `/terms` | Static | none |

**Removed in the rebuild:** `src/app/api/*` business routes (replaced by the BFF handlers above, then by direct gateway calls where the browser can), all Prisma imports in the frontend, Auth.js.

## 5. Pages: what changes, what doesn't

- **Public pages (homepage, programme, pathways, blog, search):** visually unchanged. Underneath, data comes from the APIs; the programme page's member-document gating calls catalogue with the user's token instead of checking Prisma.
- **New marketing pages (`/programmes`, `/curriculum`, `/why-ruqqi`, `/faq`, `/about`, `/contact`):** each is a full page with its own title/meta (SEO), its own data from catalogue/content/platform, and the same header/footer. The homepage sections that previously carried this content become summaries linking to them.
- **Dashboard + lesson pages:** the FCC-model redesign from the pending design pass applies here (resume card, per-module progress, scores snapshot; lesson body with mark-complete-and-continue and next-session path). The rebuild is the right moment to carry that design in — same pages, new data source.
- **Scores, calendar, account, admin:** same screens, new data source. Admin permission gating in the UI mirrors the backend policy (hiding is UX; the API still enforces).
- **Checkout:** same flow (free until traction); the completion call goes to commerce with an idempotency key; the success page confirms enrolment from the learning service.
- **Header/menu:** the compact FCC header and settled role menus are unchanged; only their data source changes (`/me` from identity).

## 6. Design standards (carried forward, not re-decided)

- FreeCodeCamp model: compact header (search, centred wordmark, Blog link, Menu dropdown, Sign in/Join free), one promise + one repeated CTA, curriculum as stacked rows, alumni cards, mission footer.
- The 2026-11-11 fix set is now the standard: justified running text, no edge borders, responsive 360–1440px with no horizontal scroll, `:focus-visible`-only rings, current-page highlight (amber + `aria-current`).
- Accessibility: WCAG 2.2 AA (contrast, keyboard navigation, skip link, cookie consent gating the Pixel).
- No fake social proof on live pages: testimonials stay the mock set from the design until real alumni exist; no "mentor feedback" claim anywhere.

## 7. Testing (frontend)

- **E2E (Playwright, against staging):** the golden path — sign-up → verify → enrol (free checkout) → open a lesson → mark complete → scores update → admin sees the activity. Plus: anonymous programme page 200, preview 1/2 = 200, preview 3 = 404, gated lesson redirects, waitlist signup stores, search returns grouped results.
- **Visual checks:** homepage, programme page, dashboard, lesson page at 360 / 768 / 1440px (no overflow, header fits, hero stacks).
- **Contract tests:** the generated API types must match the backend specs in CI — a spec change that breaks the frontend fails the build before it reaches staging.

## 8. Deployment

- **Vercel** (current project). Hobby now; Pro when the product goes commercial (Vercel's own expectation). Env: `GATEWAY_URL` (public gateway origin), `NEXT_PUBLIC_*` only for non-secrets (site URL, Pixel ID). No database URL, no auth secret in the frontend at all.
- **Preview deployments** per PR against staging gateway — every frontend change is reviewable live before merge.
- **Rollback:** frontend deploys are independent of backend deploys; the API is versioned, so a frontend rollback never needs a backend rollback.

## 9. Cutover sequence (follows the backend phases)

1. **Backend Phase 0–1:** frontend adds the API client + BFF auth handlers; sign-in/sign-up switch to identity. Old Auth.js stays as fallback until identity proves itself.
2. **Backend Phase 2:** homepage + programme + search + blog switch to catalogue/content reads (public pages first — lowest risk).
3. **Backend Phase 3–4:** dashboard, lessons, scores, calendar, checkout switch to learning/commerce.
4. **Backend Phase 5:** admin + waitlist + settings switch to platform/content.
5. **Backend Phase 6:** Prisma, Auth.js and the old API routes are deleted from the frontend repo; the repo is frontend-only. Full E2E pass on prod.

**Rule:** one route at a time, each verified on staging before the next moves. The live site never goes dark for this rebuild.

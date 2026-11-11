# Ruqqi Academy — App Architecture & Design Brief

Prepared 2026-11-10 from research into Udemy, Coursera, Teachable, Thinkific, Kajabi, Skool, Circle and Maven.
Purpose: define the target structure before the v0 + Penpot design phase, and sequence the features the research says matter.

## 1. What the popular platforms agree on

Every successful platform, marketplace or creator-owned, uses the same skeleton:

**Public:** Home → Catalogue → Product sales page → Checkout (sign-in → pay) → Thank-you → (student area)

**Student:** Dashboard / "My Learning" → Module page → Lesson player (curriculum sidebar always visible) → Scores/Grades → Account (certificates, orders)

**Admin:** Products · People · Sales · Marketing · Site/Design · Analytics · Settings — with a contextual sub-menu inside a single product.

Two structural ideas recur everywhere and validate decisions already made here:

- **Coursera's Specialization = our programme.** Ordered modules + capstone + ONE certificate at the end, sold as a single product. Our per-programme commerce is exactly this model.
- **Kajabi's Product ≠ Offer.** Content (programme/modules) is a separate object from packaging (price, discount, bundle). We already separate them; keep it that way so future bundles/offers need no rebuild.

## 2. Where Ruqqi Academy stands today (live, 2026-11-10)

Public: `/` landing · `/programme/[slug]` · `/checkout/[programme]` · `/signin` `/signup` `/forgot-password` `/reset-password` `/verify-email` · `/privacy` `/terms`
Student: `/dashboard` (continue-where-you-left-off, overall progress) · `/courses/[code]` module page · `/courses/[code]/sessions/[n]` lesson page · `/courses/[code]/materials/[kind]` · `/calendar` · `/account`
Admin: `/admin` · `/admin/users` (+ detail) · `/admin/content` (programmes, modules, lessons, documents) · `/admin/pricing` · `/admin/system` (dev read-only)
APIs: auth (signup, reset, verify), checkout (validate, complete), progress (session, score, milestone, state).
Already in place: weighted scoring (20/15/35/30, 70% pass), capstone milestones, discount codes, staff permissions per programme, ActivityEvent log, cookie consent, Meta events, Resend email layer.

## 3. Gaps the research exposes (ranked by impact)

1. **The programme sales page is thin.** Every platform's converting page has: a sticky purchase card, a "This programme includes:" checklist, the FULL curriculum accordion with per-session durations, "What you'll learn" outcomes, skills chips, instructor card, testimonials, FAQ and a guarantee line. Ours has the content data (12 modules, 288 sessions, durations derivable) but doesn't present most of it pre-purchase.
2. **No preview sessions.** Udemy/Teachable/Thinkific all flag a few lessons "Preview" — the top trust device and (Thinkific) the lead magnet. We have no public sampling.
3. **No Scores page.** Coursera's Grades tab — every assessment, its weight, status and score on one page — is how students understand a weighted pass bar like ours (70%). Our scores exist in the data but have no home.
4. **No certificates yet.** Agreed post-launch item; the research adds the important detail: a public verification URL + "Add to LinkedIn" (Coursera) is what turns a certificate into referrals.
5. **Thank-you page wasted.** Thinkific treats it as an "After Purchase Flow": deep link to Session 1 + one next-step slot. Ours is a dead end.
6. **Dashboard is overall-only.** Thinkific/Udemy pattern: progress % per course/module with In-progress/Completed filters. We have the resume hero; the per-module % is the missing motivator.
7. **No notes/bookmarks.** The feature learners cite most for returning (Udemy timestamped notes, Coursera Notes tab). Small data model. Already in the agreed first post-launch iteration.
8. **Coupon friction.** Teachable's coupon-by-link (`/checkout/…?code=LAUNCH`) removes code-typing from ads/YouTube descriptions. Our codes exist; the link form doesn't.
9. **No abandoned-checkout recovery.** One automated email; near-zero build cost on all three creator platforms.
10. **No community/retention layer (yet).** Deliberately phase 3 — see §5.

## 4. Target architecture (what we design now)

### Public
- `/` — landing: hero, programme catalogue (cards with duration/session counts from data), outcomes, how it works (26-week pace), testimonials, FAQ, final CTA. Different hero state when logged in ("jump back in" → dashboard), per Teachable.
- `/programme/[slug]` — the sales page: sticky enrol card (price, includes checklist, guarantee, CTA), What-you'll-learn grid, skills chips, full curriculum accordion (modules → sessions, durations, Preview flags), capstone section, instructor/about card, testimonials, FAQ, repeated CTAs.
- `/preview/[session]` — public preview lessons (2–3 sessions) with email capture.
- `/checkout/[programme]` — supports `?code=` auto-applied discounts; one optional order-bump slot (dormant until a second product exists).
- `/checkout/success` — After Purchase Flow: "Start Session 1" deep link, what happens next, calendar download for the study pace.
- `/verify/[certificateId]` — public certificate verification (phase 2 build; design the page now).
- Legal: `/privacy`, `/terms` (exist).

### Student
- `/dashboard` — resume hero card; per-module progress rings with status filters; this-week pace panel (target sessions from the 26-week calendar, Coursera-style soft deadlines, resettable); scores snapshot; announcements slot.
- `/courses/[code]` — module page: sessions list with completion/lock states, module materials, module score summary.
- `/courses/[code]/sessions/[n]` — lesson page: curriculum sidebar (module tree, ticks), content, prev/next, mark-complete, notes panel (design now, build in iteration 1), resources/downloads.
- `/scores` — NEW: Coursera Grades pattern — every quiz/project/exam per module with weight, status, score; programme total vs the 70% bar; capstone milestones M1–M6 with the 75% graduation bar.
- `/account` — profile, certificates tab (phase 2), orders, notification settings.
- `/calendar` — study calendar (exists) + live-session events later (phase 3).

### Admin (reorganise labels to the universal buckets; routes mostly exist)
- Overview — setup checklist (price set? pixel set? email key set?) + key numbers + **at-risk students** (silent 7+ days, from ActivityEvent — Circle's Activity Score idea).
- Products (content) · People (users + staff) · Sales (pricing, discounts, orders) · Insights (activity log, completion analytics) · Settings (integrations, site).

## 5. Phase 3 — community & the Hermes layer (design later, log events now)

Borrow Skool's restraint, not Kajabi's sprawl:
- ONE feed, ≤5 categories (Start Here, Questions, Wins, Announcements, Resources), 2–3 pinned posts.
- Points for contribution AND learning (Circle's fix to Skool): likes received + lesson completions + event attendance → levels shown next to names; bonus content (replays, resource packs) gated by level, not payment.
- Weekly live Q&A on the calendar with per-student timezone display + 24h reminder.
- Maven reflections: prompted posts at programme start (goals), midpoint (takeaways), end (wrap-up) — free community content + testimonial material.
- Weekly digest email.
- **Hermes runs it:** every mechanic is event-driven (joined, posted, completed, went quiet, RSVP'd). The ActivityEvent log already records the learning events; community events join the same log, and the agent owns welcome messages, day-3/day-7 check-ins, milestone celebrations and at-risk outreach. No platform rebuild needed when we get there — which is why the event log stays sacred.

## 6. Feature sequencing

**Design now (v0 + Penpot phase):** landing, programme sales page, preview lesson, checkout + success, dashboard, module page, lesson page, scores page, account, admin overview. Design system first (brand, type, components) in Penpot.
**Build next (iteration 1, already agreed + research additions):** interactive quizzes w
…[truncated 2086 chars]
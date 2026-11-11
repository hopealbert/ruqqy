# Design Research — UI Snapshots, Homepage Concept, Repo Architecture Insights

Companion to `APP-ARCHITECTURE.md`. Prepared 2026-11-10.
Visual references live in `../design-refs/` (captures of the public pages of Udemy, Coursera, Teachable, Thinkific, Kajabi, Skool, Circle, Maven — plus Ruqqi Academy's own current pages as the "before" baseline).

## 1. UI snapshot findings

Capture set in `../design-refs/` (11 real captures). Method note: this VM's local browser cannot reach the public web (sandbox proxy rejects Chromium), so captures were rendered by a screenshot service. **Udemy and Thinkific bot-wall such services (Cloudflare verification page) — no usable captures; their UI is covered by the research text in APP-ARCHITECTURE.md instead.** Maven's course page also failed; its homepage captured fine.

What each capture teaches:

- **coursera-home.png** — the academy-homepage template: utility bar for audiences (Individuals/Businesses/Universities/Governments), logo + Explore menu + giant search pill, twin promo hero cards, then **"New and popular" grouped card columns** (Most popular / Hot new releases / Trending) where every card carries provider mark, type label (Professional Certificate / Specialization / Course) and a star rating; partner logo strip below for trust.
- **coursera-programme.png** — the programme sales page anatomy: breadcrumb; provider wordmark; very large title; one-line promise + outcome line ("beginner learners to job readiness in about three-to-six months"); instructor line with a "Recently updated" badge; **one giant full-width enrol CTA** with start date; enrolled-count social proof; then a plain fact stack — "6 course series", 4.8★ from 216k reviews, Beginner level, Flexible schedule "3 months at 10 hours a week" — before "What you'll learn" begins.
- **kajabi-home.png / kajabi-home-full.png** — warm minimalism: slim nav, enormous two-line headline, inline email-capture + button as the only hero action, a stat strip ($12B+ / 100K+ / 75M+) as instant credibility, a creator-story photo card, then a black section ("All-in-one…") with product-type tabs.
- **teachable-home.png** — bold single accent (lime on black/white), oversized serif headline, twin pill CTAs, and a **layered collage of the actual product UI** as the hero visual — the product screenshot IS the marketing art.
- **skool-home.png** — discovery grid: centred headline + search, category pill rail, 3-column cards; each card = bold thumbnail art, icon + name, a two-line **outcome promise** as the description, and a bottom row of members • rating • price. The programme-card pattern in its purest form.
- **maven-home.png** — dark navy + serif display type with a gradient accent word; **format tabs** (Cohort courses / 1-day workshops / Free lessons) as catalogue structure; then a **numbered "Trending this week" list** (rank, title, duration + start date, instructor faces). A ranked list makes a *small* catalogue look curated instead of empty — directly relevant to us.
- **circle-home.png** — aurora-gradient hero, centred: a **social-proof pill ABOVE the headline** (store badges + "70k+ reviews"), huge two-line headline, one subline, single email + CTA pill, "Trusted by" logo strip at the fold.
- **ruqqi-home.png / ruqqi-signin.png (ours, the "before")** — the header brands the *programme* ("Go Backend Engineering Curriculum"), not Ruqqi Academy; flat navy hero, text-only, no imagery, no stats, no programme cards; the free-enrolment note sits under the buttons at near-invisible contrast; "How it works" is three plain bordered boxes; long empty white sections. Functional, honest — and visually a course page, not an academy. This is what the redesign replaces.

**Cross-cutting patterns (the design system should encode these):**
1. One accent colour, used sparingly, on a calm base (Teachable lime, Kajabi black/cream, Circle gradient, Maven navy).
2. Oversized display headline (serif is back: Teachable, Maven) + exactly ONE hero action (email capture or enrol CTA).
3. Social proof appears within the first screen: proof pill, stat strip, logo strip, or enrolled count — pick at least two.
4. Catalogue = cards with a strict anatomy: art, type label, title, outcome line, meta row (duration • level • rating/price).
5. Sales page = promise → giant CTA → social proof → fact stack → curriculum → outcomes → FAQ.
6. Product UI shown as imagery (Teachable collage) beats stock photography for a learning platform.

## 2. Ruqqi Academy homepage concept (beyond the single programme)

The homepage sells the **academy**, not the Go course. The Go programme becomes the featured flagship *inside* it. Structure (top → bottom):

1. **Header** — Ruqqi Academy brand (replacing the programme-branded header); nav: Programmes, Why Ruqqi, FAQ; Sign in / Join free. Logged-in state swaps in Dashboard + avatar.
2. **Hero** — academy-level promise (working line: "Practical programmes that take you to job-ready — with the certificate to prove it."); proof pill above the headline once we have students/reviews (until then: "288 guided sessions • graded projects • capstone"); single action: *Browse programmes* (+ email capture variant for ads traffic); stat strip with honest, data-derived numbers (1 flagship programme, 12 modules, 288 sessions, 26-week pathway).
3. **Programme catalogue** — Coursera grouping + Skool cards: sections by category (Engineering today; Marketing and Business Automation as they arrive). Each card: art, type label (Flagship Programme), title, outcome line, meta row (26 weeks • 288 sessions • Beginner-friendly for experienced devs • Free). **"Coming soon" cards for YouTube Automation, Facebook Ads and Business Automation with a Notify-me email capture** — the homepage is future-proof from day one and builds a waitlist per programme.
4. **Featured flagship spotlight** — a Coursera-programme-style block for Go Backend Development (fact stack + mini curriculum preview + enrol CTA) lower on the page.
5. **How Ruqqi works** — 4 steps with product-UI imagery (Teachable collage idea): learn in the browser → graded projects & exams → production capstone → verifiable certificate. Community + personal support (the Hermes layer) joins this strip in phase 3.
6. **Outcomes/testimonials** — slots designed now, filled when real students exist (never fake reviews).
7. **FAQ + final CTA + footer** (Programmes, About, Privacy, Terms, Contact).

Logged-in visitors get Teachable's trick: the hero swaps to "Jump back in" with their resume card, so returning students never wade through marketing.

## 3. Deep architecture insights from public e-learning repos

Scouted via GitHub (repos inspected in depth: Frappe LMS, ClassroomIO, LearnHouse, Open edX; Next.js/Sanity LMS starters were surveyed and discarded — uniformly tutorial-grade).

### What each codebase teaches

- **Frappe LMS** (github.com/frappe/lms, 3.4k★) — the closest structural cousin: first-class `LMS Program` above courses, with `enforce_course_order`. Its `LMS Enrollment` row carries denormalised `progress`, `current_lesson`, payment link and certificate state. **Steal: the enrolment row as the student's living summary.**
- **ClassroomIO** (github.com/classroomio/classroomio, 1.7k★) — modern TypeScript monorepo (SvelteKit + Hono + Drizzle/Postgres). Strict layering: routes (HTTP+auth) → services (business logic) → queries (pure DB), Zod schemas shared front/back, and **scoped API/MCP keys** (cohort/course/certificate/analytics scopes) built early. Lessons are being migrated to ordered typed `block`s — late, and painfully. **Steal: service layer + scoped keys for the future agent; typed lesson blocks early.**
- **LearnHouse** (github.com/learnhouse/learnhouse, 2.5k★) — FastAPI + Next.js, multi-org. Content is **versioned** (`ActivityVersion` — edits don't change what enrolled students saw). Deliberate four-stream event spine: `user_activity`, `user_audit_events`, `webhooks`, `nudges`. **Steal: content versioning + splitting our ActivityEvent log into learner activity / admin audit / outbound webhooks / agent actions before Hermes both reads and writes it.**
- **Open edX** (8.2k★) — the scale reference. **Completion and grades are separate subsystems** (block completion vs weighted graders), and enrolment carries a **mode** (audit/verified/…) that gates certificate eligibility. Their commerce service was their most-replaced component — externalise payments (validates our single `processCharge()` seam). **Steal: keep completion ≠ score (already our design); add an enrolment tier/mode field; persist a programme grade snapshot for certificate checks.**

### The 7 applied insights (summary)

1. Denormalise progress %, current lesson, capstone state and certificate state onto the enrolment row; update transactionally on lesson completion.
2. Completion and score stay separate systems; add a persisted programme grade snapshot.
3. Split the event spine into four streams before the AI agent arrives (avoid the agent reacting to its own actions).
4. Thin routes over a service layer; when Hermes connects, give it scoped keys over services — never raw DB access.
5. Version lesson content (or pin published revisions) before heavy content-manager use.
6. Model all access as grant rows (enrolment, staff scope, agent scope, certificate tier) with source/scope/timestamps — we already do this twice; unify it.
7. Introduce `LessonBlock` (type: markdown | video | quiz | file, order, payload JSON) as the minimal step that makes interactive quizzes clean instead of hacked into Markdown.

**Nothing in the current core needs reversing** — programmes→modules→lessons, per-programme checkout, server-side weighted scores and an event log are all validated. The changes are additive.

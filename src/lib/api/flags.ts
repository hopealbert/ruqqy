// Per-route cutover switches (Phase 6, strangler pattern) — the SINGLE
// source of truth for the cutover. Every switched route (public, authed,
// checkout, admin) reads its flag from here via apiEnabled().
//
// Env names are server-side only (no NEXT_PUBLIC_ prefix) so a deploy can
// flip one route without a client rebuild. Each flag defaults to "true"
// (new Go backend path); set one to "false" (or "0") to roll that route
// back to the old Prisma/Auth.js path independently.
//
//   API_HOMEPAGE       — homepage catalogue/blog data
//   API_PROGRAMMES     — /programmes catalogue page
//   API_PROGRAMME      — /programme/[slug] sales page
//   API_PREVIEW        — /programme/[slug]/preview/[n]
//   API_SEARCH         — /search
//   API_BLOG           — /blog + /blog/[slug]
//   API_PAGES          — /curriculum, /why-ruqqy, /faq, /about, /contact
//   API_BOARDS         — /board + /programme/[slug]/board
//   API_PATHWAYS       — /pathways/[slug]
//   API_AUTH           — sign-in/sign-up/forgot/reset/verify via identity BFF
//   API_WAITLIST       — /api/waitlist via content service
//   API_ME             — /api/me via identity (+ learning resume; also feeds
//                        the role-adaptive menu, so there is no separate
//                        menu flag)
//   API_DASHBOARD      — /dashboard
//   API_COURSES        — /courses/[code] + /courses/[code]/sessions/[n]
//                        and /api/progress/session, /score, /state
//   API_SCORES         — /scores
//   API_CALENDAR       — /calendar and /api/progress/milestone
//   API_ACCOUNT        — /account
//   API_CHECKOUT       — /checkout/[programme] and /api/checkout/*
//   API_ADMIN          — /admin layout + overview
//   API_ADMIN_USERS    — /admin/users (+ [id])
//   API_ADMIN_CONTENT  — /admin/content
//   API_ADMIN_PRICING  — /admin/pricing
//   API_ADMIN_SYSTEM   — /admin/system
//
// Rollback caveat: the legacy path needs an Auth.js session. Once sign-in
// itself has moved to the identity service (API_AUTH on) there is no
// Auth.js session to fall back to, so rolling an authed route back also
// needs API_AUTH off (legacy sign-in) — see docs/CUTOVER-RUNBOOK.md.

export type ApiFlag =
  | 'HOMEPAGE'
  | 'PROGRAMMES'
  | 'PROGRAMME'
  | 'PREVIEW'
  | 'SEARCH'
  | 'BLOG'
  | 'PAGES'
  | 'BOARDS'
  | 'PATHWAYS'
  | 'AUTH'
  | 'WAITLIST'
  | 'ME'
  | 'DASHBOARD'
  | 'COURSES'
  | 'SCORES'
  | 'CALENDAR'
  | 'ACCOUNT'
  | 'CHECKOUT'
  | 'ADMIN'
  | 'ADMIN_USERS'
  | 'ADMIN_CONTENT'
  | 'ADMIN_PRICING'
  | 'ADMIN_SYSTEM';

export function apiEnabled(flag: ApiFlag): boolean {
  const raw = process.env[`API_${flag}`];
  if (raw === undefined || raw === '') return true;
  return raw.toLowerCase() !== 'false' && raw !== '0';
}

# Meta Pixel & Google AdSense — the Go way

The Go backend owns all tracking logic and config; the Next.js frontend is a
thin loader only. No GTM, no sGTM, no CAPI Gateway. The legacy Next.js CAPI
sender (`src/lib/meta.ts` + its 3 callers) is the rollback fallback and must
stay byte-identical — it is not part of this design.

## Architecture at a glance

```
Admin settings (platform service, settings table)
  meta_pixels[]          pixel_id, capi_access_token, label, enabled
  adsense_publisher_id   "ca-pub-…"
  adsense_enabled        "true" = advertising on
  adsense_slot_blog_list / adsense_slot_blog_post   real ad-unit slot IDs
        │                (validated at admin-save AND at render)
        ▼
Gateway (Go) ── GET /tracking.js ── renders Meta's VERBATIM base code
  (one fbq('init',id) per enabled pixel + PageView) + the AdSense loader
  only when enabled AND a valid publisher ID is set. ETag from the
  settings hash — a settings change is live on the next page load, no
  rebuild, no redeploy. No pixel + AdSense off → a valid no-op script
  (200), never an error, so the frontend include never breaks the page.
Gateway (Go) ── GET /ads.txt ── "google.com, pub-<digits>, DIRECT,
  f08c47fec0942fa0" when a valid publisher ID is set, else 404.
        │
        ▼
Frontend (Next.js, thin loader only)
  root layout: one static <script src="https://api.ruqqy.com/tracking.js" async />
  <PageViewTracker />: fires fbq('track','PageView') on client-side
  navigations only, SKIPPING the first load (tracking.js already fired it).
  AdSlot: the <ins> unit + (adsbygoogle).push({}), fed the publisher ID
  and slot ID as props from the blog page server component — no config
  fetch, no next/script loader.
        │
        ▼
Events: browser fires with the event_id the Go response returned;
  the platform service fires the server CAPI event with the SAME
  event_id (see "Dedup contract").
```

No consent gate (user decision 2026-11-14): the Pixel and AdSense load on
visit. AdSense is OFF by default and needs an explicit admin opt-in; blog
list + blog post only; manual units only; Auto ads OFF.

## Settings keys (platform service)

| Key | Value | Notes |
|---|---|---|
| `meta_pixels` | JSON list: `{pixel_id, capi_access_token, label, enabled}` | Admin UI (`/admin/system`) manages it. Pixel IDs validated `^[0-9]{15,16}$` at admin-save; invalid IDs are dropped at render. Tokens are never exposed — the public endpoint returns IDs only. |
| `adsense_publisher_id` | `ca-pub-<digits>` | Validated `^ca-pub-\d+$`. |
| `adsense_enabled` | `"true"` / `"false"` | Explicit opt-in; the ID alone never turns ads on. |
| `adsense_slot_blog_list` | digits | Real ad-unit slot ID for the blog index. |
| `adsense_slot_blog_post` | digits | Real ad-unit slot ID for a blog article. |

Slot IDs are validated at admin-save (400 on a placeholder or malformed
value) and at render (a missing/placeholder slot is never returned by the
public endpoint and never rendered). The placeholder denylist is
`0000000000`, `1234567890`, `0987654321`, `1111111111` (see
`shared/tracking.PlaceholderSlotIDs`). A placeholder slot is a hard
failure: HTTP 400 at save, and Google rejects the site for "Low value
content" if one ever renders.

## Endpoints

### GET /tracking.js (gateway, public, no auth)

Renders Meta's VERBATIM official base code (including the
`if(f.fbq)return;` guard) templated with the current enabled pixel IDs,
plus the AdSense loader only when enabled AND a valid publisher ID is set.
`Content-Type: application/javascript`. Cache: an ETag derived from the
settings hash, so a settings change is live on the next load. A pixel
added in admin is live on the next page load — no rebuild, no redeploy.
If no pixel is configured and AdSense is off, returns a minimal valid
no-op script (200), never an error.

The AdSense loader is Google's exact markup, emitted once, with
`crossorigin="anonymous"`:
`<script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-…" crossorigin="anonymous"></script>`

### GET /ads.txt (gateway, public, no auth)

Serves the authorised-sellers file with the real publisher ID:
`google.com, pub-<digits>, DIRECT, f08c47fec0942fa0`. Served even when
advertising is off (AdSense review needs it first). 404 when no valid
publisher ID is set.

### GET /api/v1/platform/public/meta-pixels (gateway → platform)

Public ID-only endpoint: `{ "pixel_ids": ["…"] }`. Tokens are never
returned. Used by the gateway to render /tracking.js (the frontend no
longer calls it — the old BFF route `/api/public/meta-pixels` is deleted).

### GET /api/v1/platform/public/adsense (gateway → platform)

Public config: `{ "publisher_id", "enabled", "slot_blog_list",
"slot_blog_post" }`. Slot IDs are only ever returned when valid. Used by
the blog page server components (`getAdSenseConfig()` in
`src/lib/adsense.ts`) to feed the AdSlot props. The old BFF route
`/api/public/adsense` is deleted.

## Dedup contract (CAPI)

Every conversion is ONE domain event, emitted by the service that owns
the record, with a DETERMINISTIC event_id — `tracking.EventID(domainType,
aggregateID)`, a UUIDv5 in the DNS namespace, fixed forever for that
record. The browser fires the same event with the SAME event_id, so Meta
deduplicates the pair on (event_name, event_id) within 48h instead of
double-counting it. **Never a fresh UUID per route.**

| Domain event | CAPI event | Browser fire site | event_id |
|---|---|---|---|
| `user.verified` | CompleteRegistration | `/account?verify=done&eid=…` (VerifyCompleteRegistration) | `EventID("user.verified", userID)` |
| `order.completed` | Purchase | CheckoutForm, from the checkout-complete response (`purchaseEventId`) | `EventID("order.completed", orderID)` |
| `waitlist.signed_up` | Lead | WaitlistForm, from the waitlist response (`eventId`) | `EventID("waitlist.signed_up", signupID)` |

One CAPI request = one event (under Meta's 1000 limit). `event_time` is
the envelope `occurred_at` (the action time), not the send time.

- `event_name` is identical on the browser and the server.
- `user_data`: `em` = SHA-256(trim + lowercase email); `ph` = SHA-256
  (digits-only phone, country code kept). `fbp`, `fbc`,
  `client_ip_address`, `client_user_agent` are sent RAW, never hashed.
- The browser forwards `_fbp` / `_fbc` (cookies) and `fbclid` (query
  param) with each event as `tracking`; Go synthesises `fbc` as
  `fb.1.<unixMs>.<fbclid>` when `_fbc` is absent but `fbclid` is present.
- Retries reuse the same event_id: one retry, 500ms, transport failure
  or 5xx only, same payload. 4xx is never retried.
- `test_event_code` only in non-production (`ENVIRONMENT` config,
  default `production`; the box runs production, local dev sets
  `ENVIRONMENT=development`).
- A duplicate waitlist signup returns no event_id (no new event) — the
  browser must not fire a Lead for it.
- A Google sign-in verification (`markVerifiedViaToken`) gets an empty
  tracking context — no browser event, the server event fires with the
  email only. The browser CompleteRegistration fires only for the
  email-link verification flow.

## The consent gap (known, user-undecided)

The browser Pixel fires on visit (no consent gate, user decision
2026-11-14), but server-side CAPI forwarding still respects the consent
flag carried in the event envelope, and no outbox payload carries
consent — so the relay defaults consent to false and CAPI is currently
inert in the Go path. This rebuild deliberately did NOT change that.
The user has been told twice (UK/EU law requires consent first for
advertising cookies; Google's AdSense policy requires it too) and has
not decided. Re-ask deliberately, not repeatedly.

## Frontend contract (the five rules)

1. One static `<script src>` of the Go-served `/tracking.js` in the root
   layout. No runtime fetch of pixel IDs, no hand-rolled fbq bootstrap.
2. The SPA PageView hook fires `fbq('track','PageView')` on client-side
   navigations, SKIPPING the first load.
3. The `<ins>` units keep their `data-ad-client` / `data-ad-slot` /
   `data-ad-format="auto"` / `data-full-width-responsive="true"`
   attributes, fed slot IDs from Go (server component), never from a
   constant.
4. Conversion events fire only with the event_id the Go response
   returned for that conversion — never a client-generated one.
5. No pixel/AdSense logic in the frontend beyond the thin loader. No
   GTM, no sGTM, no CAPI Gateway, no consent gate.

## CSP

`deploy/aws/Caddyfile` (ruqqy.com block) allows the tracking origins —
`script-src` includes `https://api.ruqqy.com` (tracking.js) and
`https://pagead2.googlesyndication.com` (AdSense loader); `frame-src`
includes `https://googleads.g.doubleclick.net` and
`https://tpc.googlesyndication.com` (AdSense ad iframes); `connect-src`
includes the AdSense domains. `default-src 'self'` alone would block
the ad iframes. The api.ruqqy.com block carries no CSP — the page's CSP
is what gates the script load.

## Tests

- `shared/tracking`: event IDs, validators, hashing, fbc synthesis.
- `services/platform/capi_tracking_test.go`: dedup contract, hashing
  rules, retry, test-code gating, ID validation.
- `services/gateway/tracking_test.go`: /tracking.js renders init lines
  for valid IDs, drops invalid IDs, AdSense loader only when enabled;
  /ads.txt.
- `services/content/handlers_test.go` (TestWaitlist): the response
  carries the deterministic event_id on a new signup, none on a
  duplicate.
- Frontend: `tsc --noEmit` from the repo root.

## Files

- Go: `shared/tracking/`, `services/platform/capi.go`,
  `services/platform/handlers_events.go`,
  `services/platform/handlers_public.go`,
  `services/platform/handlers_admin.go`,
  `services/gateway/tracking.go`, `services/gateway/routes.go`,
  `services/commerce/handlers_checkout.go`,
  `services/identity/handlers_auth.go`,
  `services/content/handlers_waitlist.go` (+ stores/types).
- Frontend: `src/app/layout.tsx` (script tag + PageViewTracker),
  `src/lib/tracking.ts` (fbqTrack, readTrackingContext),
  `src/components/PageViewTracker.tsx`,
  `src/components/AdSlot.tsx`,
  `src/components/VerifyCompleteRegistration.tsx`,
  `src/lib/adsense.ts` (getAdSenseConfig, validators — no placeholders),
  `src/app/blog/page.tsx`, `src/app/blog/[slug]/page.tsx`,
  `src/components/CheckoutForm.tsx`, `src/components/WaitlistForm.tsx`,
  `src/components/SignUpForm.tsx`, `src/components/LessonViewTracker.tsx`,
  `src/app/api/checkout/complete/route.ts`,
  `src/app/api/waitlist/route.ts`, `src/app/verify-email/route.ts`,
  `src/app/account/page.tsx`, `src/app/admin/system/page.tsx`,
  `src/app/admin/go-actions.ts`.
- Deleted: `src/components/MetaPixel.tsx`,
  `src/components/GoogleAdsense.tsx`,
  `src/app/api/public/meta-pixels/route.ts`,
  `src/app/api/public/adsense/route.ts`.
- Deploy: `deploy/aws/Caddyfile` (CSP).

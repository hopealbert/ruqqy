# Google AdSense — prepared, not yet live

Ruqqi is ready to earn from Google AdSense when the site moves to **ruqqy.com**.
Nothing is live yet: no AdSense account exists, no publisher ID is configured,
and advertising is **off by default**. It needs an explicit opt-in — setting the
publisher ID alone never turns ads on. With advertising off, the integration is
completely inert — no script loads, no ad unit renders, no visual change, no
errors.

## What was prepared

- **Platform service** (`services/platform/`): settings keys
  `adsense_publisher_id` (a single string, e.g. `ca-pub-1234567890123456`;
  empty or malformed = no ID) and `adsense_enabled` (the explicit opt-in
  switch; `"true"` switches advertising on, anything else — including unset —
  means off). Public endpoint `GET /api/v1/platform/public/adsense` returns
  `{"data": {"publisher_id": "...", "enabled": true}}` — an empty ID and
  `enabled: false` when unset or switched off. A ca-pub ID is public (it
  appears in the page source of every AdSense site), never a secret. Both
  keys are in the closed `KnownSettingKeys` set, so only admin settings
  writes can change them. Tests: `TestPublicAdSense` (unconfigured, ID
  without the flag, flag without an ID, both set, malformed ID, flag
  spelling variants).
- **Gateway** (`services/gateway/routes.go`): proxies it publicly as
  `GET /api/v1/platform/public/adsense` under the same public rate limiter as
  `/public/meta-pixels` (600/min/IP).
- **Frontend**:
  - `src/app/api/public/adsense/route.ts` — server-side BFF proxy (no CORS,
    empty ID when the gateway is unreachable).
  - `src/components/GoogleAdsense.tsx` — the loader (mounted in the root layout
    next to `MetaPixel`) plus the `AdSlot` component. The AdSense library loads
    via `next/script` (`afterInteractive`) only when advertising is switched on
    in admin settings **and** a valid publisher ID is set at runtime — the one
    check the frontend makes from the public endpoint's two fields. **No
    consent gate (user decision 2026-11-14):** visiting the site means agreeing
    to the terms, including tracking, so once advertising is switched on, the
    Meta Pixel and AdSense both load on visit. `AdSlot` renders nothing — no
    element, no empty box, no layout shift — while advertising is off.
  - `src/lib/adsense.ts` — publisher-ID validation (`^ca-pub-\d+$`) and the
    ad-unit slot IDs. The slot IDs are **placeholders** (`0000000000`); real ones
    come from the AdSense account after approval.
  - Ad placements: blog index (below the article grid) and blog article pages
    (below the article body) only. Never in lessons, the dashboard, admin,
    checkout, auth, or programme pages.
- **Admin** (`src/app/admin/system/` + `go-actions.ts`): the publisher ID is set
  through the generic settings editor (MANAGE_SETTINGS) like the other
  integration keys; a dedicated "Switch advertising on/off" button writes the
  `adsense_enabled` flag (the ID stays saved when switching off, so switching
  back on needs no re-entry). The System page shows whether AdSense is
  configured and whether advertising is on or off.
- **Privacy** (`src/app/privacy/page.tsx`): discloses plainly that the Meta
  Pixel loads when you visit the site (when pixel IDs are configured), while
  AdSense loads only when advertising is switched on in the site settings —
  not on every visit by default — plus what each does, and links to Google's
  partner-sites information page and Ads Settings opt-out and to Meta's Privacy
  Policy and ad preferences. (User decision 2026-11-14 for the Pixel: no
  consent wait — visiting means agreeing to the terms, including tracking.
  Note: this is the owner's stated position, not a legal opinion; UK/EU law
  requires consent first for advertising cookies, and Google's AdSense policy
  requires it too, so an account limitation is a known risk of this choice.)

## Go-live steps

1. **Move the site to ruqqy.com.** AdSense does not approve a `vercel.app`
   subdomain; the application is made against the site's own domain.
2. **Create the AdSense account** (adsense.google.com) with the owner's Google
   account; add the site `ruqqy.com`; complete the site verification AdSense
   asks for (it gives a snippet to add — that is a one-off verification step
   in the account, separate from this integration).
3. **Set the publisher ID in admin settings**: copy the publisher ID
   (`ca-pub-…`, shown in the AdSense account under Account > Settings) and
   paste it into **Admin > System > Google AdSense publisher ID**. Setting the
   ID alone changes nothing visible — advertising is still off.
4. **Switch advertising on**: **Admin > System > "Switch advertising on"**.
   Ads are live on blog pages on the next page load — no rebuild, no redeploy.
5. **Wait for Google's review** of the site (days to a few weeks). Approval is
   stronger with more public content: the review sees the blog and public
   pages only — the 288 lessons are behind enrolment and do not count — so keep
   publishing blog posts.
6. In AdSense, create ad units (**Ads > Ad units**) and replace the placeholder
   slot IDs in `src/lib/adsense.ts` (`ADSENSE_SLOTS.blogList` / `.blogPost`)
   with the real ones. Until then the units render with the placeholder slot
   and serve nothing.
7. **To switch ads off** at any time: Admin > System > "Switch advertising off".
   The publisher ID stays saved, so switching back on needs no re-entry. No
   rebuild, no redeploy.

## Notes

- Earnings are paid monthly by bank transfer once the balance reaches $100;
  payment and tax details are entered in the AdSense account, not in this repo.
- At low traffic the revenue is small — it grows with the audience. Ads sit
  alongside course sales; they are deliberately kept off every learning and
  buying surface.
- The pattern mirrors the Meta Pixel multi-pixel integration (commit `c6d0bca`):
  runtime config in the platform service, public ID-only endpoint, frontend
  loader. Both loaders run with **no consent gate** (user decision 2026-11-14);
  the Meta Pixel loader was changed in the same work to init fbq + PageView as
  soon as the pixel list resolves. The cookie-consent banner still exists and
  still records the visitor's choice, but it no longer gates either loader.
  Server-side CAPI event forwarding still respects the consent flag carried in
  the event envelope (see `services/platform/capi.go`) — that was deliberately
  left untouched; it means the browser Pixel fires on visit while server-side
  event forwarding waits for the consent flag, which is an inconsistency to
  decide on if it matters.

# Google AdSense — the Go way, not yet live

Ruqqy is ready to earn from Google AdSense on **ruqqy.com**. Nothing is live
yet: no AdSense account exists, no publisher ID is configured, and
advertising is **off by default**. It needs an explicit opt-in — setting the
publisher ID alone never turns ads on. With advertising off, the integration
is completely inert — no script loads, no ad unit renders, no visual change,
no errors.

The full tracking architecture (Pixel + AdSense, the Go way) is in
`docs/TRACKING-GO.md`; this page is the AdSense-specific part.

## How it works now

- **Platform service** (`services/platform/`): settings keys
  `adsense_publisher_id` (`ca-pub-…`, validated `^ca-pub-\d+$`),
  `adsense_enabled` (the explicit opt-in switch; `"true"` switches
  advertising on, anything else — including unset — means off), and the
  two real ad-unit slot IDs `adsense_slot_blog_list` and
  `adsense_slot_blog_post` (digits only, validated at admin-save, 400 on
  a placeholder or malformed value; a missing/placeholder slot is never
  returned and never rendered). Public endpoint
  `GET /api/v1/platform/public/adsense` returns
  `{"data": {"publisher_id": "...", "enabled": true, "slot_blog_list": "…",
  "slot_blog_post": "…"}}` — slots only when valid. A ca-pub ID is public
  (it appears in the page source of every AdSense site), never a secret.
  All four keys are in the closed `KnownSettingKeys` set, so only admin
  settings writes can change them. Tests: `TestPublicAdSense`
  (unconfigured, ID without the flag, flag without an ID, both set,
  malformed ID, flag spelling variants, slot validation).
- **Gateway** (`services/gateway/`): `GET /tracking.js` renders the AdSense
  loader (Google's exact markup, `crossorigin="anonymous"`, once) only
  when advertising is on AND a valid publisher ID is set; `GET /ads.txt`
  serves `google.com, pub-<digits>, DIRECT, f08c47fec0942fa0` when a valid
  publisher ID is set (404 otherwise, and served even while advertising
  is off — AdSense review needs it first). Both are public, under the
  same public rate limiter as `/public/meta-pixels` (600/min/IP).
- **Frontend** (thin loader only):
  - The root layout includes one static
    `<script src="https://api.ruqqy.com/tracking.js" async />` — no
    runtime config fetch, no `next/script` loader. The old
    `GoogleAdsense.tsx` loader and the BFF route
    `/api/public/adsense` are deleted.
  - `src/components/AdSlot.tsx` — one display ad unit: the `<ins>` with
    `data-ad-client` / `data-ad-slot` / `data-ad-format="auto"` /
    `data-full-width-responsive="true"` plus `(adsbygoogle).push({})`.
    The publisher ID and slot ID arrive as props from the blog page
    server component (`getAdSenseConfig()` in `src/lib/adsense.ts`,
    which reads the public endpoint server-side) — never from a
    constant. The old placeholder slot IDs (`0000000000`) are gone.
  - `AdSlot` renders nothing — no element, no empty box, no layout
    shift — while advertising is off, the publisher ID is missing, or
    the slot ID is missing/placeholder.
  - Ad placements: blog index (below the article grid) and blog article
    pages (below the article body) only. Never in lessons, the
    dashboard, admin, checkout, auth, or programme pages.
  - **No consent gate (user decision 2026-11-14):** visiting the site
    means agreeing to the terms, including tracking, so once advertising
    is switched on, the Meta Pixel and AdSense both load on visit.
- **Admin** (`src/app/admin/system/` + `go-actions.ts`): the publisher ID
  and the two slot IDs are set through the generic settings editor
  (MANAGE_SETTINGS) like the other integration keys; a dedicated
  "Switch advertising on/off" button writes the `adsense_enabled` flag
  (the ID and slots stay saved when switching off, so switching back on
  needs no re-entry). The System page shows whether AdSense is
  configured, whether advertising is on or off, and flags "on but no
  slot IDs set" (no ads render in that state).
- **CSP** (`deploy/aws/Caddyfile`, ruqqy.com block): `script-src` allows
  `https://pagead2.googlesyndication.com` (the loader); `frame-src`
  allows `https://googleads.g.doubleclick.net` and
  `https://tpc.googlesyndication.com` (the ad iframes — `default-src
  'self'` alone would block them); `connect-src` allows the AdSense
  domains.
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

1. **The site is on ruqqy.com.** AdSense does not approve a `vercel.app`
   subdomain; the application is made against the site's own domain.
2. **Create the AdSense account** (adsense.google.com) with the owner's Google
   account; add the site `ruqqy.com`; complete the site verification AdSense
   asks for (it gives a snippet to add — that is a one-off verification step
   in the account, separate from this integration). `/ads.txt` is already
   served once the publisher ID is set, which the review needs.
3. **Set the publisher ID in admin settings**: copy the publisher ID
   (`ca-pub-…`, shown in the AdSense account under Account > Settings) and
   paste it into **Admin > System > Google AdSense publisher ID**. Setting the
   ID alone changes nothing visible — advertising is still off.
4. **Create the ad units** in AdSense (**Ads > Ad units**) and set the two
   slot IDs in **Admin > System** ("AdSense ad-unit slot ID — blog index"
   and "— blog article"). A placeholder or malformed slot is rejected at
   save (400). Until the slots are set, no ad unit renders even with
   advertising on.
5. **Switch advertising on**: **Admin > System > "Switch advertising on"**.
   Ads are live on blog pages on the next page load — no rebuild, no redeploy.
6. **Wait for Google's review** of the site (days to a few weeks). Approval is
   stronger with more public content: the review sees the blog and public
   pages only — the 288 lessons are behind enrolment and do not count — so keep
   publishing blog posts.
7. **To switch ads off** at any time: Admin > System > "Switch advertising off".
   The publisher ID and slot IDs stay saved, so switching back on needs no
   re-entry. No rebuild, no redeploy.

## Notes

- Earnings are paid monthly by bank transfer once the balance reaches $100;
  payment and tax details are entered in the AdSense account, not in this repo.
- At low traffic the revenue is small — it grows with the audience. Ads sit
  alongside course sales; they are deliberately kept off every learning and
  buying surface.
- Both loaders (Pixel + AdSense) run with **no consent gate** (user decision
  2026-11-14); the cookie-consent banner still exists and still records the
  visitor's choice, but it no longer gates either loader. Server-side CAPI
  event forwarding still respects the consent flag carried in the event
  envelope (see `services/platform/capi.go`) — that was deliberately left
  untouched; it means the browser Pixel fires on visit while server-side
  event forwarding waits for the consent flag, which is an inconsistency
  to decide on if it matters. See `docs/TRACKING-GO.md`.

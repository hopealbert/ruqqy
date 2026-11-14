// Google AdSense runtime config — the publisher ID and the explicit
// opt-in flag are held by the platform service (settings keys
// adsense_publisher_id and adsense_enabled) and fetched at runtime
// from /api/public/adsense; they are never baked in at build time.
// A ca-pub publisher ID is public (it appears in the page source of
// every AdSense site), never a secret.
//
// AdSense is OFF by default: with no config, or with the flag off,
// nothing AdSense-related loads and no ad unit renders anywhere —
// the integration is inert until the site owner sets the publisher
// ID and switches advertising on in admin settings.

/** The shape of a Google AdSense publisher ID: "ca-pub-" + digits. */
export function isValidPublisherId(value: string | undefined): value is string {
  return typeof value === 'string' && /^ca-pub-\d+$/.test(value);
}

/** The AdSense library URL for a publisher ID. */
export function adsenseScriptUrl(publisherId: string): string {
  return `https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=${publisherId}`;
}

/**
 * Ad-unit (slot) IDs for each placement. These are PLACEHOLDERS —
 * "0000000000" is not a real ad unit. Real slot IDs come from the
 * AdSense account (Ads > Ad units) after the site is approved;
 * replace the values here and the units start serving. Ads only
 * ever appear on public blog pages — never in lessons, the
 * dashboard, admin, checkout or auth flows.
 */
export const ADSENSE_SLOTS = {
  /** Blog index, below the article grid. */
  blogList: '0000000000',
  /** Blog article, below the article body. */
  blogPost: '0000000000',
} as const;

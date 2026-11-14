// Google AdSense config — held by the platform service (settings keys
// adsense_publisher_id, adsense_enabled, adsense_slot_blog_list and
// adsense_slot_blog_post) and read SERVER-SIDE from the public
// endpoint. Nothing AdSense is baked in at build time and nothing lives
// as a constant in the frontend — the old ADSENSE_SLOTS placeholders
// ('0000000000') are gone; real slot IDs come from the AdSense account
// (Ads > Ad units) and are set in admin settings. A ca-pub publisher
// ID is public (it appears in the page source of every AdSense site),
// never a secret.
//
// AdSense is OFF by default: with no config, or with the flag off,
// nothing AdSense-related loads and no ad unit renders anywhere —
// the integration is inert until the site owner sets the publisher ID,
// the slot IDs and switches advertising on in admin settings. Slot IDs
// are validated at admin-save AND at render time — a missing or
// placeholder slot is never rendered (a placeholder slot ID is a hard
// failure: HTTP 400 at save, and Google rejects the site for "Low
// value content").
//
// Ads only ever appear on public blog pages — never in lessons, the
// dashboard, admin, checkout or auth flows.

import { gatewayFetch } from './api/client';

/** The shape of a Google AdSense publisher ID: "ca-pub-" + digits. */
export function isValidPublisherId(value: string | undefined): value is string {
  return typeof value === 'string' && /^ca-pub-\d+$/.test(value);
}

/** Placeholder slot values that must never be rendered or saved
 *  (mirrors shared/tracking.PlaceholderSlotIDs in the Go backend). */
const PLACEHOLDER_SLOTS = new Set(['0000000000', '1234567890', '0987654321', '1111111111']);

/** A real ad-unit slot ID is digits only and never a placeholder. */
export function isValidSlotId(value: string | undefined): value is string {
  return typeof value === 'string' && /^\d+$/.test(value) && !PLACEHOLDER_SLOTS.has(value);
}

export interface AdSenseConfig {
  publisherId: string;
  enabled: boolean;
  /** Real slot ID for the blog index, or '' when unset/placeholder. */
  slotBlogList: string;
  /** Real slot ID for a blog article, or '' when unset/placeholder. */
  slotBlogPost: string;
}

const OFF: AdSenseConfig = { publisherId: '', enabled: false, slotBlogList: '', slotBlogPost: '' };

/** Server-side only: read the AdSense config from the Go platform
 *  service (public endpoint, via the gateway). Returns OFF when the
 *  gateway is unreachable or the config is incomplete — the caller
 *  then renders no ad unit. */
export async function getAdSenseConfig(): Promise<AdSenseConfig> {
  let data: {
    publisher_id?: unknown;
    enabled?: unknown;
    slot_blog_list?: unknown;
    slot_blog_post?: unknown;
  };
  try {
    const res = await gatewayFetch<{
      publisher_id?: unknown;
      enabled?: unknown;
      slot_blog_list?: unknown;
      slot_blog_post?: unknown;
    }>('/api/v1/platform/public/adsense');
    data = res.data;
  } catch {
    return OFF;
  }
  const publisherId = typeof data.publisher_id === 'string' && isValidPublisherId(data.publisher_id) ? data.publisher_id : '';
  const slotBlogList = typeof data.slot_blog_list === 'string' && isValidSlotId(data.slot_blog_list) ? data.slot_blog_list : '';
  const slotBlogPost = typeof data.slot_blog_post === 'string' && isValidSlotId(data.slot_blog_post) ? data.slot_blog_post : '';
  return {
    publisherId,
    enabled: data.enabled === true && publisherId !== '',
    slotBlogList,
    slotBlogPost,
  };
}

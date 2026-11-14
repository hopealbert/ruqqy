// Browser-side tracking helpers — the thin end of the Go tracking
// architecture. The Go backend owns all tracking logic and config
// (pixel IDs, AdSense settings, the Conversions API); the frontend
// only (a) includes the Go-served /tracking.js (root layout), (b)
// fires browser Pixel events with the event_ids the Go responses
// return, and (c) forwards the browser's tracking identifiers
// (_fbp/_fbc/fbclid) with each event so the server CAPI event carries
// the same browser identity. No pixel or AdSense logic lives here
// beyond that — no runtime config fetch, no fbq bootstrap, no loader.
//
// No consent gate (user decision 2026-11-14): visiting the site means
// agreeing to the terms, including tracking, so the Pixel and AdSense
// load on visit.

declare global {
  interface Window {
    fbq?: (...args: unknown[]) => void;
    _fbq?: unknown;
  }
}

/** The browser's Meta tracking identifiers, read from the _fbp/_fbc
 *  cookies and the fbclid query param. Sent with an event to the Go
 *  backend as `tracking` so the server CAPI event carries the same
 *  browser identity. Empty fields are omitted — Go synthesises fbc
 *  as fb.1.<unixMs>.<fbclid> when _fbc is absent but fbclid is present. */
export interface TrackingContext {
  fbp?: string;
  fbc?: string;
  fbclid?: string;
}

export function readTrackingContext(): TrackingContext {
  if (typeof window === 'undefined' || typeof document === 'undefined') return {};
  const ctx: TrackingContext = {};
  for (const part of document.cookie.split(';')) {
    const [name, ...rest] = part.trim().split('=');
    const value = decodeURIComponent(rest.join('='));
    if (name === '_fbp' && value) ctx.fbp = value;
    if (name === '_fbc' && value) ctx.fbc = value;
  }
  const fbclid = new URLSearchParams(window.location.search).get('fbclid');
  if (fbclid) ctx.fbclid = fbclid;
  return ctx;
}

/** Fire a browser Pixel event. No-ops until /tracking.js has loaded
 *  fbq (the script tag in the root layout). eventId is the
 *  deterministic event_id the Go backend returned for the same
 *  conversion — the SAME event_id the server CAPI event carries, so
 *  Meta deduplicates the pair (event_name + event_id) instead of
 *  double-counting it. Never fire a conversion event without the
 *  event_id the backend returned for it. */
export function fbqTrack(event: string, data?: Record<string, unknown>, eventId?: string) {
  if (typeof window !== 'undefined' && typeof window.fbq === 'function') {
    if (eventId) window.fbq('track', event, data || {}, { eventID: eventId });
    else window.fbq('track', event, data || {});
  }
}

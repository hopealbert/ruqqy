import crypto from 'node:crypto';
import { CONSENT_ACCEPTED, consentFromHeader } from '@/lib/consent';

// Meta Conversions API (server-side events). Configured purely by env:
//   NEXT_PUBLIC_META_PIXEL_ID, META_CAPI_ACCESS_TOKEN, META_TEST_EVENT_CODE
// Nothing is sent when the pixel or token is not configured, and nothing is
// sent without the visitor's cookie consent: callers pass the consent state
// (from their request cookies) and events are skipped when it is not
// "accepted".

export const pixelId = process.env.NEXT_PUBLIC_META_PIXEL_ID || '';
export const pixelConfigured = () => pixelId.length > 0;
export const capiConfigured = () => pixelConfigured() && (process.env.META_CAPI_ACCESS_TOKEN || "").length > 0;

export function hashEmail(email: string): string {
  return crypto.createHash('sha256').update(email.trim().toLowerCase()).digest('hex');
}

export interface CapiEventInput {
  eventName: string;
  email?: string | null;
  eventId: string;
  eventSourceUrl?: string;
  customData?: Record<string, unknown>;
  /** The visitor's cookie-consent state; events are skipped unless true. */
  consent?: boolean;
}

/** Consent check for route handlers, from a raw Cookie header. */
export function consentFromCookies(cookieHeader: string | null | undefined): boolean {
  return consentFromHeader(cookieHeader) === CONSENT_ACCEPTED;
}

/** Build the exact payload that would be POSTed to the Graph API. */
export function buildCapiPayload(input: CapiEventInput, nowSeconds = Math.floor(Date.now() / 1000)) {
  const userData: Record<string, unknown> = {};
  if (input.email) userData.em = [hashEmail(input.email)];
  const payload: Record<string, unknown> = {
    data: [
      {
        event_name: input.eventName,
        event_time: nowSeconds,
        event_id: input.eventId,
        event_source_url: input.eventSourceUrl || '',
        action_source: 'website',
        user_data: userData,
        ...(input.customData ? { custom_data: input.customData } : {}),
      },
    ],
  };
  if (process.env.META_TEST_EVENT_CODE) payload.test_event_code = process.env.META_TEST_EVENT_CODE;
  return payload;
}

/** Fire-and-log: never throws into the caller's request path. */
export async function sendCapiEvent(input: CapiEventInput): Promise<boolean> {
  if (!capiConfigured()) return false;
  if (input.consent !== true) return false; // no consent, no event
  try {
    const res = await fetch(`https://graph.facebook.com/v21.0/${pixelId}/events?access_token=${process.env.META_CAPI_ACCESS_TOKEN}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(buildCapiPayload(input)),
      // A slow or unreachable Meta endpoint must never hang a user request.
      signal: AbortSignal.timeout(5000),
    });
    if (!res.ok) {
      console.error('Meta CAPI event failed', input.eventName, res.status);
      return false;
    }
    return true;
  } catch (err) {
    console.error('Meta CAPI event error', input.eventName, err);
    return false;
  }
}

// Cookie-consent constants shared by client and server code.
// Consent lives in a first-party cookie; the Meta Pixel must not load and
// server-side Conversions API events must not fire before the visitor has
// accepted. "Absent" is treated the same as "declined".

export const CONSENT_COOKIE = 'cookie-consent';
export const CONSENT_ACCEPTED = 'accepted';
export const CONSENT_DECLINED = 'declined';
export const CONSENT_EVENT = 'cookie-consent-open';

export type ConsentValue = typeof CONSENT_ACCEPTED | typeof CONSENT_DECLINED;

/** Parse a raw Cookie header (server) for the consent choice. */
export function consentFromHeader(header: string | null | undefined): ConsentValue | null {
  if (!header) return null;
  for (const part of header.split(';')) {
    const [name, ...rest] = part.trim().split('=');
    if (name === CONSENT_COOKIE) {
      const value = decodeURIComponent(rest.join('=') || '');
      if (value === CONSENT_ACCEPTED || value === CONSENT_DECLINED) return value;
    }
  }
  return null;
}

/** Read the consent choice in the browser. */
export function readConsentCookie(): ConsentValue | null {
  if (typeof document === 'undefined') return null;
  return consentFromHeader(document.cookie);
}

export function writeConsentCookie(value: ConsentValue) {
  if (typeof document === 'undefined') return;
  const maxAge = 60 * 60 * 24 * 180; // 180 days
  document.cookie = `${CONSENT_COOKIE}=${value}; path=/; max-age=${maxAge}; SameSite=Lax`;
}

'use client';
import { useEffect, useState } from 'react';
import Link from 'next/link';
import {
  CONSENT_ACCEPTED,
  CONSENT_DECLINED,
  CONSENT_EVENT,
  readConsentCookie,
  writeConsentCookie,
  type ConsentValue,
} from '@/lib/consent';

// Restrained consent banner (no modal). Shows when no choice is stored, and
// re-opens when the footer "Cookie settings" control fires CONSENT_EVENT.
// The choice is stored in the cookie-consent cookie and the server reads it
// for server-side advertising measurement (Conversions API forwarding).
// Note (user decision 2026-11-14): the browser loaders — Meta Pixel and
// Google AdSense — load when you visit the site and do not wait for this
// choice; that is disclosed in the privacy policy.
export default function CookieConsent() {
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (readConsentCookie() === null) setVisible(true);
    const open = () => setVisible(true);
    window.addEventListener(CONSENT_EVENT, open);
    return () => window.removeEventListener(CONSENT_EVENT, open);
  }, []);

  function choose(value: ConsentValue) {
    writeConsentCookie(value);
    window.dispatchEvent(new CustomEvent('cookie-consent-changed', { detail: value }));
    setVisible(false);
  }

  if (!visible) return null;
  return (
    <div className="cookie-banner" role="region" aria-label="Cookie consent">
      <p>
        We use cookies to keep you signed in. Visiting the site also loads the Meta Pixel for
        advertising measurement; Google AdSense runs on our blog only when advertising is
        switched on. See the{' '}
        <Link href="/privacy">privacy policy</Link>.
      </p>
      <div className="cookie-actions">
        <button type="button" className="btn btn-primary btn-sm" onClick={() => choose(CONSENT_ACCEPTED)}>
          Accept cookies
        </button>
        <button type="button" className="btn btn-secondary btn-sm" onClick={() => choose(CONSENT_DECLINED)}>
          Decline
        </button>
      </div>
    </div>
  );
}

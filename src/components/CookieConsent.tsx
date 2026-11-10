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
// The choice is announced via a window CustomEvent so the Meta Pixel loader
// can react without a page reload.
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
        We use cookies to keep you signed in and — with your consent — to measure advertising
        with the Meta Pixel. See the <Link href="/privacy">privacy policy</Link>.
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

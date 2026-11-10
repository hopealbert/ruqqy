'use client';
import { useEffect, useState } from 'react';

// Dismissible reminder shown to credentials users whose email is not yet
// verified. Dismissal is kept for the browser session only.
export default function VerifyEmailBanner() {
  const [visible, setVisible] = useState(false);
  const [sent, setSent] = useState(false);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!sessionStorage.getItem('verify-banner-dismissed')) setVisible(true);
  }, []);

  async function resend() {
    setBusy(true);
    const res = await fetch('/api/auth/resend-verification', { method: 'POST' });
    if (res.ok) setSent(true);
    setBusy(false);
  }

  function dismiss() {
    sessionStorage.setItem('verify-banner-dismissed', '1');
    setVisible(false);
  }

  if (!visible) return null;
  return (
    <div className="notice verify-banner" role="region" aria-label="Email verification">
      <p>
        <strong>Please verify your email address.</strong>{' '}
        {sent
          ? 'A fresh verification link is on its way — check your inbox.'
          : 'We sent a verification link when you signed up. Verifying keeps account recovery available if you ever forget your password.'}
      </p>
      <div className="cookie-actions">
        {!sent && (
          <button type="button" className="btn btn-secondary btn-sm" onClick={resend} disabled={busy}>
            {busy ? 'Sending…' : 'Resend verification email'}
          </button>
        )}
        <button type="button" className="btn btn-ghost btn-sm" onClick={dismiss}>
          Dismiss
        </button>
      </div>
    </div>
  );
}

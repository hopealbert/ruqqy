'use client';
import { useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useSession } from 'next-auth/react';
import { fbqTrack } from './MetaPixel';

interface Totals {
  subtotal: number;
  discountAmount: number;
  total: number;
  currency: string;
}

interface ProgrammeInfo {
  slug: string;
  title: string;
}

const fmt = (n: number, currency: string) =>
  new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

export default function CheckoutForm({ programme, initial }: { programme: ProgrammeInfo; initial: Totals }) {
  const router = useRouter();
  const { update } = useSession();
  // One idempotency key per checkout attempt, stable across retries of
  // the same attempt (double-clicks, network retries) so commerce never
  // creates a second order or enrolment.
  const idempotencyKey = useRef<string>(crypto.randomUUID());
  const [code, setCode] = useState('');
  const [appliedCode, setAppliedCode] = useState<string | null>(null);
  const [totals, setTotals] = useState<Totals>(initial);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function applyCode() {
    setError('');
    setMessage('');
    const res = await fetch('/api/checkout/validate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ programmeSlug: programme.slug, code }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setError(data.error || 'That code could not be applied.');
      return;
    }
    setTotals({ subtotal: data.subtotal, discountAmount: data.discountAmount, total: data.total, currency: data.currency });
    setAppliedCode(data.appliedCode);
    setMessage(`Code ${data.appliedCode} applied.`);
  }

  async function complete() {
    setBusy(true);
    setError('');
    const res = await fetch('/api/checkout/complete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ programmeSlug: programme.slug, code: appliedCode || '', idempotencyKey: idempotencyKey.current }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setError(data.error || 'Checkout could not be completed.');
      setBusy(false);
      return;
    }
    // Browser Pixel fires only when the BFF returns deduplication event
    // ids (legacy path). In the Go path the platform service fires the
    // server-side CompleteRegistration/Purchase from the order.completed
    // event, so no browser fire here — firing without a shared event_id
    // would double-count the conversion.
    if (!data.alreadyEnrolled) {
      if (data.registrationEventId) fbqTrack('CompleteRegistration', {}, data.registrationEventId);
      if (data.purchaseEventId)
        fbqTrack(
          'Purchase',
          {
            value: data.total,
            currency: data.currency,
            content_ids: [programme.slug],
            content_name: programme.title,
            content_type: 'product',
          },
          data.purchaseEventId,
        );
    }
    // Refresh the session token so the enrolment granted by this order is in
    // the cookie before any content route is requested. The Go BFF already
    // rotates and sets the fresh pair on its response; the legacy path
    // needs the Auth.js session refresh. Either way this is best-effort.
    try {
      await update();
    } catch {}
    router.push('/dashboard?enrolled=1');
    router.refresh();
  }

  return (
    <div className="checkout-box">
      <dl className="totals">
        <div><dt>Programme price — {programme.title}</dt><dd>{fmt(totals.subtotal, totals.currency)}</dd></div>
        {totals.discountAmount > 0 && (
          <div><dt>Discount{appliedCode ? ` (${appliedCode})` : ''}</dt><dd>−{fmt(totals.discountAmount, totals.currency)}</dd></div>
        )}
        <div className="totals-total"><dt>Total due</dt><dd>{fmt(totals.total, totals.currency)}</dd></div>
      </dl>

      <div>
        <label htmlFor="discount-code">Discount code</label>
        <div className="discount-row">
          <input
            id="discount-code"
            type="text"
            value={code}
            onChange={(e) => setCode(e.target.value)}
            aria-describedby={error ? 'checkout-error' : undefined}
            autoComplete="off"
          />
          <button type="button" className="btn btn-secondary" onClick={applyCode} disabled={!code.trim()}>Apply</button>
        </div>
      </div>
      {message && <p className="form-note" role="status">{message}</p>}
      {error && <p className="form-error" role="alert" id="checkout-error">{error}</p>}

      <button type="button" className="btn btn-primary" onClick={complete} disabled={busy}>
        {busy ? 'Completing…' : totals.total === 0 ? 'Complete enrolment — no payment due' : 'Complete enrolment'}
      </button>
      {totals.total > 0 && (
        <p className="form-note">Online payment is not enabled yet; enrolment completes when the total is zero (for example with a full discount code).</p>
      )}
    </div>
  );
}

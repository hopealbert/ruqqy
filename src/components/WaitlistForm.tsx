'use client';
import { useState } from 'react';
import { fbqTrack, readTrackingContext } from '@/lib/tracking';

/** Notify-me form for a coming-soon programme card. Posts to /api/waitlist,
 *  which records an ActivityEvent; shows an inline confirmation on success. */
export default function WaitlistForm({ programme, title }: { programme: string; title: string }) {
  const [email, setEmail] = useState('');
  const [status, setStatus] = useState<'idle' | 'sending' | 'done' | 'error'>('idle');
  const [error, setError] = useState('');

  if (status === 'done') {
    return (
      <p className="waitlist-done" role="status">
        You&rsquo;re on the list — we&rsquo;ll email you when {title} opens.
      </p>
    );
  }

  return (
    <form
      className="waitlist-form"
      onSubmit={async (e) => {
        e.preventDefault();
        setStatus('sending');
        setError('');
        try {
          const res = await fetch('/api/waitlist', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              email,
              programme,
              // The browser's tracking identifiers (_fbp/_fbc/fbclid),
              // so the server CAPI event carries the same browser identity.
              tracking: readTrackingContext(),
            }),
          });
          const data = (await res.json().catch(() => null)) as { error?: string; eventId?: string } | null;
          if (!res.ok) throw new Error(data?.error || 'Something went wrong — please try again.');
          // Browser Lead with the SAME event_id the content service
          // returned for the signup (the platform fires the server-side
          // Lead from the waitlist.signed_up event with it), so Meta
          // deduplicates the pair. A duplicate signup returns no
          // event_id — no new event, no browser fire.
          if (data?.eventId) fbqTrack('Lead', {}, data.eventId);
          setStatus('done');
        } catch (err) {
          setStatus('error');
          setError(err instanceof Error ? err.message : 'Something went wrong — please try again.');
        }
      }}
    >
      <label className="sr-only" htmlFor={`waitlist-${programme}`}>
        Email address for the {title} launch notification
      </label>
      <input
        id={`waitlist-${programme}`}
        type="email"
        required
        autoComplete="email"
        placeholder="you@example.com"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
      />
      <button type="submit" className="btn btn-primary" disabled={status === 'sending'}>
        {status === 'sending' ? 'Joining…' : 'Notify me'}
      </button>
      {status === 'error' && (
        <p className="waitlist-error" role="alert">{error}</p>
      )}
    </form>
  );
}

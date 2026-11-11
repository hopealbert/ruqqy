'use client';
import { useState } from 'react';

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
            body: JSON.stringify({ email, programme }),
          });
          const data = (await res.json().catch(() => null)) as { error?: string } | null;
          if (!res.ok) throw new Error(data?.error || 'Something went wrong — please try again.');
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

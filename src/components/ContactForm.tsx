'use client';
import { useState } from 'react';

// Contact form → POST /api/contact (BFF → platform service, stored in
// contact_submissions). Shows an inline confirmation on success.
export default function ContactForm() {
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [message, setMessage] = useState('');
  const [status, setStatus] = useState<'idle' | 'sending' | 'done' | 'error'>('idle');
  const [error, setError] = useState('');

  if (status === 'done') {
    return (
      <p className="form-status" role="status">
        Thank you — your message is sent. We read every message and will get back to you.
      </p>
    );
  }

  return (
    <form
      className="auth-form"
      onSubmit={async (e) => {
        e.preventDefault();
        setStatus('sending');
        setError('');
        try {
          const res = await fetch('/api/contact', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, email, message }),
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
      <div>
        <label htmlFor="contact-name">Your name</label>
        <input id="contact-name" type="text" value={name} onChange={(e) => setName(e.target.value)} required autoComplete="name" />
      </div>
      <div>
        <label htmlFor="contact-email">Email</label>
        <input id="contact-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" />
      </div>
      <div>
        <label htmlFor="contact-message">Message</label>
        <textarea id="contact-message" value={message} onChange={(e) => setMessage(e.target.value)} required rows={6} />
      </div>
      {status === 'error' && (
        <p className="form-error" role="alert">{error}</p>
      )}
      <button type="submit" className="btn btn-primary" disabled={status === 'sending'}>
        {status === 'sending' ? 'Sending…' : 'Send message'}
      </button>
    </form>
  );
}

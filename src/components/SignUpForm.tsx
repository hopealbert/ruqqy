'use client';
import { useState } from 'react';
import { signIn } from 'next-auth/react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { fbqTrack } from './MetaPixel';

export default function SignUpForm({ googleEnabled }: { googleEnabled: boolean }) {
  const router = useRouter();
  const [name, setName] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    const res = await fetch('/api/auth/signup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, username, email, password }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setError(data.error || 'Could not create the account.');
      setBusy(false);
      return;
    }
    // Browser CompleteRegistration sharing the server's event_id (dedupe).
    if (data.registrationEventId) fbqTrack('CompleteRegistration', {}, data.registrationEventId);
    const login = await signIn('credentials', { identifier: email, password, redirect: false });
    if (login?.error) {
      router.push('/signin');
      return;
    }
    router.push('/dashboard');
    router.refresh();
  }

  return (
    <div className="auth-box">
      <form onSubmit={submit} className="auth-form">
        <div>
          <label htmlFor="signup-name">Your name</label>
          <input id="signup-name" type="text" value={name} onChange={(e) => setName(e.target.value)} required autoComplete="name" aria-describedby={error ? 'signup-error' : undefined} />
        </div>
        <div>
          <label htmlFor="signup-username">Username</label>
          <input id="signup-username" type="text" value={username} onChange={(e) => setUsername(e.target.value)} required autoComplete="username" pattern="[A-Za-z0-9_.-]{3,32}" title="3–32 characters: letters, numbers, dot, dash or underscore" aria-describedby={error ? 'signup-error' : undefined} />
        </div>
        <div>
          <label htmlFor="signup-email">Email</label>
          <input id="signup-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" aria-describedby={error ? 'signup-error' : undefined} />
        </div>
        <div>
          <label htmlFor="signup-password">Password (at least 8 characters)</label>
          <input id="signup-password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required minLength={8} autoComplete="new-password" aria-describedby={error ? 'signup-error' : undefined} />
        </div>
        {error && <p className="form-error" role="alert" id="signup-error">{error}</p>}
        <button type="submit" className="btn btn-primary" disabled={busy}>
          {busy ? 'Creating account…' : 'Create account'}
        </button>
        <p className="form-note">
          By creating an account you agree to our <Link href="/terms">terms of use</Link> and{' '}
          <Link href="/privacy">privacy policy</Link>.
        </p>
      </form>
      {googleEnabled && (
        <>
          <div className="auth-divider"><span>or</span></div>
          <button type="button" className="btn btn-secondary btn-block" onClick={() => signIn('google', { callbackUrl: '/dashboard' })}>
            Continue with Google
          </button>
        </>
      )}
    </div>
  );
}

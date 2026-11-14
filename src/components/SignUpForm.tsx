'use client';
import { useState } from 'react';
import { signIn } from 'next-auth/react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { fbqTrack } from '@/lib/tracking';

interface SignUpFormProps {
  googleEnabled: boolean;
  /** Gateway Google entry point (new path) — null when Google is not configured. */
  googleUrl?: string | null;
  /** New path: sign up through the identity BFF instead of the old route. */
  useApiAuth?: boolean;
}

export default function SignUpForm({ googleEnabled, googleUrl, useApiAuth }: SignUpFormProps) {
  const router = useRouter();
  const [name, setName] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [created, setCreated] = useState(false);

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
    // Browser CompleteRegistration sharing the server's event_id
    // (dedupe) — legacy path only. In the Go path signup creates an
    // UNVERIFIED account and returns no event_id, so nothing fires
    // here: CompleteRegistration belongs to the verification, and the
    // browser fires it on /account?verify=done from the event_id the
    // verify flow returns.
    if (data.registrationEventId) fbqTrack('CompleteRegistration', {}, data.registrationEventId);
    if (useApiAuth) {
      // The identity service creates the account UNVERIFIED and issues no
      // tokens: sign-in refuses unverified emails, so there is no automatic
      // sign-in here — the user verifies first, then signs in.
      setCreated(true);
      setBusy(false);
      return;
    }
    const login = await signIn('credentials', { identifier: email, password, redirect: false });
    if (login?.error) {
      router.push('/signin');
      return;
    }
    router.push('/dashboard');
    router.refresh();
  }

  function googleSignIn() {
    if (useApiAuth && googleUrl) {
      window.location.href = googleUrl;
      return;
    }
    signIn('google', { callbackUrl: '/dashboard' });
  }

  if (created) {
    return (
      <div className="auth-box">
        <p className="form-status" role="status">
          Your account is created. We sent a verification link to <strong>{email}</strong> —
          open it, then <Link href="/signin">sign in</Link>.
        </p>
      </div>
    );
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
          <button type="button" className="btn btn-secondary btn-block" onClick={googleSignIn}>
            Continue with Google
          </button>
        </>
      )}
    </div>
  );
}

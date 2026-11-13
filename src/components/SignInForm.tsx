'use client';
import { useState } from 'react';
import { signIn } from 'next-auth/react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';

interface SignInFormProps {
  googleEnabled: boolean;
  /** Gateway Google entry point (new path) — null when Google is not configured. */
  googleUrl?: string | null;
  /** New path: sign in through the identity BFF instead of next-auth. */
  useApiAuth?: boolean;
  /** Where to land after sign-in (from ?next=, validated server-side). */
  next?: string;
}

export default function SignInForm({ googleEnabled, googleUrl, useApiAuth, next }: SignInFormProps) {
  const router = useRouter();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    if (useApiAuth) {
      const res = await fetch('/api/auth/signin', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ identifier, password }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data.error || 'Could not sign in. Please try again.');
        setBusy(false);
        return;
      }
      router.push(next || '/dashboard');
      router.refresh();
      return;
    }
    const res = await signIn('credentials', { identifier, password, redirect: false });
    if (res?.error) {
      setError('Those details did not match an account. Check your email or username and password.');
      setBusy(false);
      return;
    }
    router.push(next || '/dashboard');
    router.refresh();
  }

  function googleSignIn() {
    if (useApiAuth && googleUrl) {
      // The OAuth flow lands on the gateway callback (the registered
      // redirect URI); the gateway is the authority for that flow.
      window.location.href = googleUrl;
      return;
    }
    signIn('google', { callbackUrl: next || '/dashboard' });
  }

  return (
    <div className="auth-box">
      <form onSubmit={submit} className="auth-form">
        <div>
          <label htmlFor="signin-identifier">Email or username</label>
          <input id="signin-identifier" type="text" value={identifier} onChange={(e) => setIdentifier(e.target.value)} required autoComplete="username" aria-describedby={error ? 'signin-error' : undefined} />
        </div>
        <div>
          <label htmlFor="signin-password">Password</label>
          <input id="signin-password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required autoComplete="current-password" aria-describedby={error ? 'signin-error' : undefined} />
        </div>
        {error && <p className="form-error" role="alert" id="signin-error">{error}</p>}
        <button type="submit" className="btn btn-primary" disabled={busy}>
          {busy ? 'Signing in…' : 'Sign in'}
        </button>
        <p className="form-note">
          <Link href="/forgot-password">Forgot your password?</Link>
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

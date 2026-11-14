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
  // Shown when sign-in fails because the email is not verified yet:
  // the resend block below lets the user request a fresh link without
  // leaving the page. (The resend endpoint and BFF route already exist;
  // only the sign-in page offered no way to reach them.)
  const [notVerified, setNotVerified] = useState(false);
  const [resendEmail, setResendEmail] = useState('');
  const [resendState, setResendState] = useState<'idle' | 'sending' | 'sent'>('idle');

  async function resendVerification() {
    if (!resendEmail.includes('@')) return;
    setResendState('sending');
    const res = await fetch('/api/auth/resend-verification', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: resendEmail }),
    });
    // The endpoint always answers 200 (it never reveals whether an
    // account exists), so any ok response means the request was accepted.
    if (res.ok) setResendState('sent');
    else setResendState('idle');
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    setNotVerified(false);
    if (useApiAuth) {
      const res = await fetch('/api/auth/signin', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ identifier, password }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data.error || 'Could not sign in. Please try again.');
        if (res.status === 403) {
          setNotVerified(true);
          setResendEmail(identifier.includes('@') ? identifier : '');
          setResendState('idle');
        }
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
      {notVerified && (
        <div className="verify-resend">
          <p>Didn&rsquo;t get the email? Enter the address and we&rsquo;ll send a fresh verification link.</p>
          {resendState === 'sent' ? (
            <p className="form-note">
              If an account exists for that email, a new verification link is on its way — check your inbox (and spam).
            </p>
          ) : (
            <div className="auth-form">
              <div>
                <label htmlFor="resend-email">Email address</label>
                <input
                  id="resend-email"
                  type="email"
                  value={resendEmail}
                  onChange={(e) => setResendEmail(e.target.value)}
                  autoComplete="email"
                />
              </div>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={resendVerification}
                disabled={resendState === 'sending' || !resendEmail.includes('@')}
              >
                {resendState === 'sending' ? 'Sending…' : 'Resend verification link'}
              </button>
            </div>
          )}
        </div>
      )}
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

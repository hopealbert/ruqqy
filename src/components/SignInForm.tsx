'use client';
import { useState } from 'react';
import { signIn } from 'next-auth/react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';

export default function SignInForm({ googleEnabled }: { googleEnabled: boolean }) {
  const router = useRouter();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    const res = await signIn('credentials', { identifier, password, redirect: false });
    if (res?.error) {
      setError('Those details did not match an account. Check your email or username and password.');
      setBusy(false);
      return;
    }
    router.push('/dashboard');
    router.refresh();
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
          <button type="button" className="btn btn-secondary btn-block" onClick={() => signIn('google', { callbackUrl: '/dashboard' })}>
            Continue with Google
          </button>
        </>
      )}
    </div>
  );
}

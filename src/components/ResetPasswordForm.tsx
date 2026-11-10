'use client';
import { useState } from 'react';
import Link from 'next/link';

export default function ResetPasswordForm({ token }: { token: string }) {
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [done, setDone] = useState(false);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    if (password !== confirm) {
      setError('The two passwords do not match.');
      return;
    }
    setBusy(true);
    const res = await fetch('/api/auth/reset-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token, password }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setError(data.error || 'Could not reset the password.');
      setBusy(false);
      return;
    }
    setDone(true);
    setBusy(false);
  }

  if (!token) {
    return (
      <p className="form-error" role="alert">
        This page needs a reset link. Please use the link from your email, or{' '}
        <Link href="/forgot-password">request a new one</Link>.
      </p>
    );
  }
  if (done) {
    return (
      <p className="form-status" role="status">
        Your password has been changed. You can now <Link href="/signin">sign in</Link> with it.
      </p>
    );
  }

  return (
    <div className="auth-box">
      <form onSubmit={submit} className="auth-form">
        <div>
          <label htmlFor="reset-password">New password (at least 8 characters)</label>
          <input
            id="reset-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={8}
            autoComplete="new-password"
            aria-describedby={error ? 'reset-error' : undefined}
          />
        </div>
        <div>
          <label htmlFor="reset-confirm">Confirm new password</label>
          <input
            id="reset-confirm"
            type="password"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
            required
            minLength={8}
            autoComplete="new-password"
            aria-describedby={error ? 'reset-error' : undefined}
          />
        </div>
        {error && <p className="form-error" role="alert" id="reset-error">{error}</p>}
        <button type="submit" className="btn btn-primary" disabled={busy}>
          {busy ? 'Saving…' : 'Set new password'}
        </button>
      </form>
    </div>
  );
}

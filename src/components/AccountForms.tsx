'use client';
import { useState } from 'react';
import { useRouter } from 'next/navigation';

// Account forms for the Go path: profile name via PATCH /api/me, password
// via POST /api/me/change-password. A password change revokes every
// session server-side, so success sends the user back to sign-in.
export function ProfileForm({ initialName }: { initialName: string }) {
  const [name, setName] = useState(initialName);
  const [status, setStatus] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setStatus('');
    setError('');
    const res = await fetch('/api/me', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: name.trim() }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) setError(data.error || 'Could not update your profile.');
    else setStatus('Name updated.');
    setBusy(false);
  }

  return (
    <form onSubmit={submit} className="admin-form">
      <h2>Profile</h2>
      <div className="form-row">
        <label>
          Name
          <input value={name} onChange={(e) => setName(e.target.value)} required />
        </label>
      </div>
      <button type="submit" className="btn btn-primary btn-sm" disabled={busy}>
        {busy ? 'Saving…' : 'Save name'}
      </button>
      {status && <p className="form-status" role="status">{status}</p>}
      {error && <p className="form-error" role="alert">{error}</p>}
    </form>
  );
}

export function ChangePasswordForm() {
  const router = useRouter();
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    const res = await fetch('/api/me/change-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ currentPassword, newPassword }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setError(data.error || 'Could not change your password.');
      setBusy(false);
      return;
    }
    router.push('/signin?password=changed');
    router.refresh();
  }

  return (
    <form onSubmit={submit} className="admin-form">
      <h2>Change password</h2>
      <p className="form-note">
        Changing your password signs you out everywhere — you will need to sign in again on every device.
      </p>
      <div className="form-row">
        <label>
          Current password
          <input type="password" value={currentPassword} onChange={(e) => setCurrentPassword(e.target.value)} required autoComplete="current-password" />
        </label>
        <label>
          New password
          <input type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} required autoComplete="new-password" />
        </label>
      </div>
      <button type="submit" className="btn btn-primary btn-sm" disabled={busy}>
        {busy ? 'Saving…' : 'Change password'}
      </button>
      {error && <p className="form-error" role="alert">{error}</p>}
    </form>
  );
}

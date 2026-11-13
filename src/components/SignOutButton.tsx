'use client';
import { signOut } from 'next-auth/react';

export default function SignOutButton({ everywhere = false }: { everywhere?: boolean }) {
  async function handleSignOut() {
    // Clear the BFF token pair first (no-op on the old path), then the
    // next-auth session. `everywhere` revokes every identity session.
    try {
      await fetch('/api/auth/signout', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ allDevices: everywhere }),
      });
    } catch {}
    await signOut({ callbackUrl: '/' });
  }

  return (
    <button type="button" className="btn btn-secondary" onClick={handleSignOut}>
      {everywhere ? 'Sign out everywhere' : 'Sign out'}
    </button>
  );
}

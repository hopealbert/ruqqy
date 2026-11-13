// BFF: change own password (identity POST /me/change-password).
// The identity service revokes ALL sessions on a password change, so a
// success clears the token pair and the caller must sign in again.
import { NextResponse } from 'next/server';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import { clearAuthCookies } from '@/lib/api/auth';

export async function POST(req: Request) {
  const { currentPassword, newPassword } = await req.json().catch(() => ({}));
  if (typeof currentPassword !== 'string' || typeof newPassword !== 'string') {
    return NextResponse.json({ error: 'Current and new passwords are required.' }, { status: 400 });
  }
  try {
    await gatewayFetch('/api/v1/identity/me/change-password', {
      method: 'POST',
      body: { current_password: currentPassword, new_password: newPassword },
    });
    await clearAuthCookies();
    return NextResponse.json({ ok: true, signedOut: true });
  } catch (e) {
    const err = e as ApiError;
    return NextResponse.json(
      { error: err.message || 'Could not change your password.' },
      { status: err.status || 500 },
    );
  }
}

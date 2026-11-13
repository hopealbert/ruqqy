import { NextResponse } from 'next/server';
import { cookies } from 'next/headers';
import { clearTokensOnResponse, gatewayPost } from '@/lib/api/bff';

// BFF sign-out: revoke the refresh token server-side (idempotent — the
// identity service answers 200 with no usable token) and clear the token
// pair. The browser also signs out of next-auth (old path) via
// SignOutButton, so this is safe to call under either flag.
// Body { allDevices: true } revokes every session (sign out everywhere).
export async function POST(req: Request) {
  const store = await cookies();
  const refresh = store.get('refresh_token')?.value;
  const { allDevices } = await req.json().catch(() => ({}));
  if (refresh) {
    await gatewayPost('/api/v1/identity/auth/signout', {
      refresh_token: refresh,
      ...(allDevices === true ? { all_devices: true } : {}),
    });
  }
  const out = NextResponse.json({ ok: true });
  clearTokensOnResponse(out);
  return out;
}

import { NextResponse } from 'next/server';
import { errorJson, gatewayPost, setTokensOnResponse } from '@/lib/api/bff';
import type { AuthTokens } from '@/lib/api/types';

// BFF sign-in: validate, forward to the identity service, set the httpOnly
// token pair on the response. Only used when the API_AUTH flag is on; the
// old path signs in through next-auth (SignInForm) instead.
export async function POST(req: Request) {
  const body = (await req.json().catch(() => ({}))) as { identifier?: unknown; password?: unknown };
  const identifier = String(body.identifier || '').trim();
  const password = String(body.password || '');
  if (!identifier || !password) {
    return errorJson('Email or username and password are required.', 400);
  }
  const res = await gatewayPost<AuthTokens>('/api/v1/identity/auth/signin', { identifier, password });
  if (!res.ok || !res.data) {
    if (res.status === 401) {
      return errorJson('Those details did not match an account. Check your email or username and password.', 401);
    }
    if (res.status === 403) {
      return errorJson('Your email is not verified yet. Check your inbox for the verification link.', 403);
    }
    return errorJson(res.message || 'Could not sign in. Please try again.', res.status);
  }
  const out = NextResponse.json({ ok: true });
  setTokensOnResponse(out, res.data);
  return out;
}

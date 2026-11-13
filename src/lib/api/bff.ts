// Shared helpers for the BFF route handlers (src/app/api/*). A handler
// validates its input, forwards to the gateway, and returns — no business
// logic lives here. Error responses keep the old flat { error: string }
// shape so the existing forms need no changes.
import { NextResponse } from 'next/server';
import { gatewayUrl } from './client';
import type { AuthTokens } from './types';

export interface GatewayPostResult<T> {
  ok: boolean;
  status: number;
  data?: T;
  message?: string;
  code?: string;
}

/** Plain POST to the gateway (no tokens — used by the auth endpoints). */
export async function gatewayPost<T>(path: string, body: unknown, extraHeaders: Record<string, string> = {}): Promise<GatewayPostResult<T>> {
  let res: Response;
  try {
    res = await fetch(`${gatewayUrl()}${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...extraHeaders },
      body: JSON.stringify(body),
      cache: 'no-store',
    });
  } catch {
    return { ok: false, status: 502, message: 'The academy service is unreachable. Please try again.' };
  }
  const json = (await res.json().catch(() => null)) as { data?: T; error?: { code?: string; message?: string } } | null;
  if (!res.ok) {
    return { ok: false, status: res.status, message: json?.error?.message || 'Something went wrong.', code: json?.error?.code };
  }
  return { ok: true, status: res.status, data: json?.data as T | undefined };
}

export function errorJson(message: string, status: number): NextResponse {
  return NextResponse.json({ error: message }, { status });
}

/** Set the identity token pair on a BFF response (same attributes as the
 *  identity service: httpOnly, SameSite=Lax, Path /, Secure in prod). */
export function setTokensOnResponse(res: NextResponse, tokens: AuthTokens): void {
  const secure = process.env.NODE_ENV === 'production';
  res.cookies.set('access_token', tokens.access_token, {
    httpOnly: true,
    sameSite: 'lax',
    secure,
    path: '/',
    maxAge: tokens.expires_in > 0 ? tokens.expires_in : 900,
  });
  res.cookies.set('refresh_token', tokens.refresh_token, {
    httpOnly: true,
    sameSite: 'lax',
    secure,
    path: '/',
    maxAge: 30 * 24 * 60 * 60,
  });
}

export function clearTokensOnResponse(res: NextResponse): void {
  const secure = process.env.NODE_ENV === 'production';
  res.cookies.set('access_token', '', { httpOnly: true, sameSite: 'lax', secure, path: '/', maxAge: -1 });
  res.cookies.set('refresh_token', '', { httpOnly: true, sameSite: 'lax', secure, path: '/', maxAge: -1 });
}

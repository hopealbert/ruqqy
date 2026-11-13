// Identity + learning reads through the gateway, plus the cookie
// helpers the BFF route handlers use to set/clear the token pair.
// Cookie attributes mirror what the identity service sets
// (services/identity/middleware.go): httpOnly, SameSite=Lax, Path /,
// Secure in production, access 15 min, refresh 30 days.
import { cookies } from 'next/headers';
import { ACCESS_COOKIE, REFRESH_COOKIE, gatewayFetch } from './client';
import type { AuthTokens, Dashboard, MeResponse } from './types';

export const ACCESS_MAX_AGE = 15 * 60; // 900s, matches AccessTokenTTL
export const REFRESH_MAX_AGE = 30 * 24 * 60 * 60; // matches RefreshTokenTTL

function cookieSecure(): boolean {
  return process.env.NODE_ENV === 'production';
}

export async function setAuthCookies(tokens: AuthTokens): Promise<void> {
  const store = await cookies();
  store.set(ACCESS_COOKIE, tokens.access_token, {
    httpOnly: true,
    sameSite: 'lax',
    secure: cookieSecure(),
    path: '/',
    maxAge: tokens.expires_in > 0 ? tokens.expires_in : ACCESS_MAX_AGE,
  });
  store.set(REFRESH_COOKIE, tokens.refresh_token, {
    httpOnly: true,
    sameSite: 'lax',
    secure: cookieSecure(),
    path: '/',
    maxAge: REFRESH_MAX_AGE,
  });
}

export async function clearAuthCookies(): Promise<void> {
  const store = await cookies();
  store.set(ACCESS_COOKIE, '', { httpOnly: true, sameSite: 'lax', secure: cookieSecure(), path: '/', maxAge: -1 });
  store.set(REFRESH_COOKIE, '', { httpOnly: true, sameSite: 'lax', secure: cookieSecure(), path: '/', maxAge: -1 });
}

/** Current user from the identity service, or null when anonymous / the
 *  token is unusable (a 401 after the one silent refresh). */
export async function getCurrentUser(): Promise<MeResponse | null> {
  try {
    const { data } = await gatewayFetch<MeResponse>('/api/v1/identity/me');
    return data;
  } catch (e) {
    if ((e as { status?: number })?.status === 401) return null;
    throw e;
  }
}

/** Resume target for the signed-in user (learning dashboard), or null. */
export async function getResumeUrl(): Promise<string | null> {
  try {
    const { data } = await gatewayFetch<Dashboard>('/api/v1/learning/dashboard');
    return data?.resume_target?.lesson_url ?? null;
  } catch {
    return null;
  }
}

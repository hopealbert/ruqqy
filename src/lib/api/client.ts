// Typed fetch wrapper against the Go gateway (frontend plan §2).
// Server-side only: server components call the gateway directly with the
// request's cookies; mutations go through the BFF route handlers under
// src/app/api/*, which use this same wrapper and persist refreshed tokens
// as cookies on their response. No token ever reaches browser JS.
//
// Auth model: the access token is sent as `Authorization: Bearer ...` —
// the gateway only reads the Bearer header, never the access_token
// cookie (its auth middleware uses shared/auth.ParseBearer). The cookie
// is also forwarded so the service behind the gateway can read it.
// A 401 triggers ONE silent refresh (rotating refresh token) and a retry;
// a second 401 surfaces as an ApiError with status 401, and the caller
// sends the user to /signin with ?next=.
//
// Limitation (by design, plan §3): a server component that refreshes
// cannot persist the rotated refresh token — cookies can only be set in
// a route handler or server action. The retry still succeeds for that
// render; the next client-side /api/me call (Nav) persists the fresh
// pair. Route handlers MUST persist `refreshed` when present.

import { cookies } from 'next/headers';
import type { AuthTokens, JwtClaims } from './types';

export const ACCESS_COOKIE = 'access_token';
export const REFRESH_COOKIE = 'refresh_token';

export function gatewayUrl(): string {
  const raw =
    process.env.NEXT_PUBLIC_GATEWAY_URL ||
    process.env.GATEWAY_URL ||
    'http://localhost:8080';
  return raw.replace(/\/+$/, '');
}

/** Public (browser-safe) gateway origin, for the Google sign-in button. */
export function publicGatewayUrl(): string {
  return gatewayUrl();
}

export class ApiError extends Error {
  status: number;
  code: string;
  details?: { field?: string; message?: string }[];

  constructor(status: number, code: string, message: string, details?: { field?: string; message?: string }[]) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.details = details;
  }

  get unauthenticated(): boolean {
    return this.status === 401;
  }
  get forbidden(): boolean {
    return this.status === 403;
  }
  get notFound(): boolean {
    return this.status === 404;
  }
}

export interface GatewayResult<T> {
  data: T;
  /** Set when a refresh happened during this call: the caller (a route
   *  handler) must persist these as cookies on its response. */
  refreshed?: AuthTokens;
  nextCursor?: string | null;
}

interface CallOptions {
  method?: string;
  body?: unknown;
  /** Explicit tokens override the request cookies (used by BFF handlers
   *  that already hold them, and by tests). */
  accessToken?: string | null;
  refreshToken?: string | null;
  /** Extra headers (e.g. Idempotency-Key). */
  headers?: Record<string, string>;
}

async function readRequestTokens(): Promise<{ access?: string; refresh?: string }> {
  try {
    const store = await cookies();
    return {
      access: store.get(ACCESS_COOKIE)?.value,
      refresh: store.get(REFRESH_COOKIE)?.value,
    };
  } catch {
    return {};
  }
}

async function doFetch<T>(
  path: string,
  opts: CallOptions,
  accessToken: string | undefined,
): Promise<{ status: number; json: unknown }> {
  const res = await fetch(`${gatewayUrl()}${path}`, {
    method: opts.method ?? 'GET',
    headers: {
      ...(opts.body !== undefined ? { 'Content-Type': 'application/json' } : {}),
      ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
      ...(opts.headers ?? {}),
    },
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    cache: 'no-store',
  });
  const text = await res.text();
  let json: unknown = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = null;
  }
  return { status: res.status, json };
}

function toApiError(status: number, json: unknown): ApiError {
  const err = (json as { error?: { code?: string; message?: string; details?: { field?: string; message?: string }[] } } | null)?.error;
  if (err?.code) return new ApiError(status, err.code, err.message || 'Request failed', err.details);
  return new ApiError(status, status === 401 ? 'UNAUTHENTICATED' : status === 403 ? 'FORBIDDEN' : status === 404 ? 'NOT_FOUND' : 'INTERNAL', `Gateway request failed with status ${status}`);
}

/** Call the gateway and unwrap the { data } envelope. */
export async function gatewayFetch<T>(path: string, opts: CallOptions = {}): Promise<GatewayResult<T>> {
  const reqTokens = await readRequestTokens();
  const access = opts.accessToken !== undefined ? opts.accessToken ?? undefined : reqTokens.access;
  const refresh = opts.refreshToken !== undefined ? opts.refreshToken ?? undefined : reqTokens.refresh;

  let res = await doFetch<T>(path, opts, access);

  if (res.status === 401 && refresh) {
    // One silent refresh, then one retry.
    const refreshed = await refreshTokens(refresh);
    if (refreshed) {
      res = await doFetch<T>(path, opts, refreshed.access_token);
      if (res.status < 400) {
        return unwrap<T>(res, refreshed);
      }
    }
  }
  if (res.status >= 400) throw toApiError(res.status, res.json);
  return unwrap<T>(res);
}

function unwrap<T>(res: { status: number; json: unknown }, refreshed?: AuthTokens): GatewayResult<T> {
  const body = res.json as { data?: T; next_cursor?: string | null } | null;
  return { data: (body?.data ?? null) as T, refreshed, nextCursor: body?.next_cursor ?? null };
}

/** Rotate the refresh token via the identity service. Returns the new
 *  token pair, or null when the refresh fails (revoked/expired/reused). */
export async function refreshTokens(refreshToken: string): Promise<AuthTokens | null> {
  try {
    const res = await fetch(`${gatewayUrl()}/api/v1/identity/auth/refresh`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `${REFRESH_COOKIE}=${refreshToken}`,
      },
      body: JSON.stringify({ refresh_token: refreshToken }),
      cache: 'no-store',
    });
    if (!res.ok) return null;
    const body = (await res.json()) as { data?: AuthTokens };
    if (!body?.data?.access_token || !body?.data?.refresh_token) return null;
    return body.data;
  } catch {
    return null;
  }
}

/** Decode the access-JWT payload (no verification — the gateway is the
 *  authority; claims are only used for UI gating, services enforce). */
export function decodeJwtClaims(token: string | null | undefined): JwtClaims | null {
  if (!token) return null;
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;
    const payload = JSON.parse(Buffer.from(parts[1].replace(/-/g, '+').replace(/_/g, '/'), 'base64').toString('utf8')) as JwtClaims;
    return payload;
  } catch {
    return null;
  }
}

/** The gateway's Google OAuth entry point (frontend plan §3). */
export function googleStartUrl(): string {
  return `${gatewayUrl()}/api/v1/identity/auth/google`;
}

/** Whether the gateway currently offers Google sign-in (302 to Google
 *  when configured, 501 when the OAuth client is not configured). */
export async function googleEnabled(): Promise<boolean> {
  try {
    const res = await fetch(googleStartUrl(), { method: 'GET', redirect: 'manual', cache: 'no-store' });
    return res.status === 302;
  } catch {
    return false;
  }
}

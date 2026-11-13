// Route gate for the Go backend (Phase 6, Worker 2). Replaces the
// Auth.js middleware: the old gate required an Auth.js session, which
// Go-authenticated users never have.
//
// Behaviour:
// - A valid (unexpired) `access_token` cookie passes through.
// - A missing/expired access token triggers ONE silent refresh against
//   the gateway (rotating refresh token); on success the fresh pair is
//   set on the response and the request continues.
// - A failed refresh (or no tokens at all) redirects to /signin with
//   ?next=, clearing both cookies.
//
// Enrolment and staff gating are NOT done here: the pages have the
// /me data (including the `access` override, which is not in the JWT)
// and render the enrol/forbidden states themselves. The gateway and
// the services remain the authority on validity — this gate only reads
// the token's expiry to decide whether a refresh is worth attempting.
import { NextRequest, NextResponse } from 'next/server';

const ACCESS_COOKIE = 'access_token';
const REFRESH_COOKIE = 'refresh_token';

function gatewayBase(): string {
  return (
    process.env.NEXT_PUBLIC_GATEWAY_URL ||
    process.env.GATEWAY_URL ||
    'http://localhost:8080'
  ).replace(/\/+$/, '');
}

/** Decode a JWT payload expiry without verifying (edge-safe). */
function tokenExp(token: string | undefined): number | null {
  if (!token) return null;
  try {
    const part = token.split('.')[1];
    if (!part) return null;
    const json = JSON.parse(atob(part.replace(/-/g, '+').replace(/_/g, '/')));
    return typeof json.exp === 'number' ? json.exp : null;
  } catch {
    return null;
  }
}

export async function middleware(req: NextRequest) {
  const access = req.cookies.get(ACCESS_COOKIE)?.value;
  const exp = tokenExp(access);
  if (access && exp !== null && exp * 1000 > Date.now() + 30_000) {
    return NextResponse.next();
  }

  const refresh = req.cookies.get(REFRESH_COOKIE)?.value;
  if (refresh) {
    try {
      const res = await fetch(`${gatewayBase()}/api/v1/identity/auth/refresh`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Cookie: `${REFRESH_COOKIE}=${refresh}`,
        },
        body: JSON.stringify({ refresh_token: refresh }),
        cache: 'no-store',
      });
      if (res.ok) {
        const body = (await res.json()) as {
          data?: { access_token?: string; refresh_token?: string; expires_in?: number };
        };
        const at = body?.data?.access_token;
        const rt = body?.data?.refresh_token;
        if (at && rt) {
          const out = NextResponse.next();
          const secure = process.env.NODE_ENV === 'production';
          out.cookies.set(ACCESS_COOKIE, at, {
            httpOnly: true,
            sameSite: 'lax',
            secure,
            path: '/',
            maxAge: body.data?.expires_in && body.data.expires_in > 0 ? body.data.expires_in : 900,
          });
          out.cookies.set(REFRESH_COOKIE, rt, {
            httpOnly: true,
            sameSite: 'lax',
            secure,
            path: '/',
            maxAge: 30 * 24 * 60 * 60,
          });
          return out;
        }
      }
    } catch {
      // Fall through to the sign-in redirect below.
    }
  }

  const url = req.nextUrl.clone();
  url.pathname = '/signin';
  url.searchParams.set('next', req.nextUrl.pathname + req.nextUrl.search);
  const out = NextResponse.redirect(url);
  out.cookies.set(ACCESS_COOKIE, '', { httpOnly: true, path: '/', maxAge: -1 });
  out.cookies.set(REFRESH_COOKIE, '', { httpOnly: true, path: '/', maxAge: -1 });
  return out;
}

export const config = {
  matcher: [
    '/dashboard/:path*',
    '/account/:path*',
    '/scores/:path*',
    '/calendar/:path*',
    '/checkout/:path*',
    '/courses/:path*',
    '/admin/:path*',
  ],
};

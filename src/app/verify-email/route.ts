import { NextResponse } from 'next/server';
import { prisma } from '@/lib/prisma';
import { consumeToken } from '@/lib/tokens';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { gatewayPost } from '@/lib/api/bff';

// GET /verify-email?token=<token> — marks the account's email verified and
// redirects into the account page with a status flag.
async function newVerify(url: URL, token: string, req: Request) {
  const base = process.env.NEXTAUTH_URL || url.origin;
  if (!token) return NextResponse.redirect(`${base}/account?verify=invalid`);
  // The browser's tracking identifiers, read from the request itself:
  // the _fbp/_fbc cookies travel with this navigation (the user clicked
  // the email link in their browser), and fbclid is on the URL when
  // present. Forwarded so the server CompleteRegistration carries the
  // same browser identity; Go synthesises fbc from fbclid when _fbc
  // is absent. Absent values are simply omitted — the server event
  // still fires with the email.
  const cookieHeader = req.headers.get('cookie') || '';
  const tracking: { fbp?: string; fbc?: string; fbclid?: string } = {};
  for (const part of cookieHeader.split(';')) {
    const [name, ...rest] = part.trim().split('=');
    const value = decodeURIComponent(rest.join('='));
    if (name === '_fbp' && value) tracking.fbp = value;
    if (name === '_fbc' && value) tracking.fbc = value;
  }
  const fbclid = url.searchParams.get('fbclid');
  if (fbclid) tracking.fbclid = fbclid;
  const res = await gatewayPost<{ user?: unknown; event_id?: string }>('/api/v1/identity/auth/verify-email', {
    token,
    tracking: Object.keys(tracking).length > 0 ? tracking : undefined,
  });
  if (!res.ok) return NextResponse.redirect(`${base}/account?verify=invalid`);
  // The deterministic event_id for this verification (user.verified) —
  // the account page fires the browser CompleteRegistration with it,
  // so Meta deduplicates the pair. Only carried when the identity
  // service returned one (the legacy path has none).
  const eid = res.data?.event_id;
  return NextResponse.redirect(`${base}/account?verify=done${eid ? `&eid=${encodeURIComponent(eid)}` : ''}`);
}

async function oldVerify(url: URL, token: string) {
  const base = process.env.NEXTAUTH_URL || url.origin;
  const userId = await consumeToken('verify', token);
  if (!userId) {
    return NextResponse.redirect(`${base}/account?verify=invalid`);
  }
  const user = await prisma.user.findUnique({ where: { id: userId }, select: { emailVerified: true } });
  if (user && !user.emailVerified) {
    await prisma.user.update({ where: { id: userId }, data: { emailVerified: new Date() } });
    await recordEvent(userId, EVENT.EMAIL_VERIFIED);
  }
  return NextResponse.redirect(`${base}/account?verify=done`);
}

export async function GET(req: Request) {
  const url = new URL(req.url);
  const token = url.searchParams.get('token') || '';
  if (apiEnabled('AUTH')) return newVerify(url, token, req);
  return oldVerify(url, token);
}

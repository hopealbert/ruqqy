import { NextResponse } from 'next/server';
import { prisma } from '@/lib/prisma';
import { consumeToken } from '@/lib/tokens';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { gatewayPost } from '@/lib/api/bff';

// GET /verify-email?token=<token> — marks the account's email verified and
// redirects into the account page with a status flag.
async function newVerify(url: URL, token: string) {
  const base = process.env.NEXTAUTH_URL || url.origin;
  if (!token) return NextResponse.redirect(`${base}/account?verify=invalid`);
  const res = await gatewayPost('/api/v1/identity/auth/verify-email', { token });
  if (!res.ok) return NextResponse.redirect(`${base}/account?verify=invalid`);
  return NextResponse.redirect(`${base}/account?verify=done`);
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
  if (apiEnabled('AUTH')) return newVerify(url, token);
  return oldVerify(url, token);
}

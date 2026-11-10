import { NextResponse } from 'next/server';
import { prisma } from '@/lib/prisma';
import { consumeToken } from '@/lib/tokens';
import { recordEvent, EVENT } from '@/lib/events';

// GET /api/auth/verify-email?token=… — marks the account's email verified and
// redirects into the account page with a status flag.
export async function GET(req: Request) {
  const url = new URL(req.url);
  const token = url.searchParams.get('token') || '';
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

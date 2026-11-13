import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { issueToken, VERIFY_TTL_MS } from '@/lib/tokens';
import { sendVerificationEmail } from '@/lib/email';
import { apiEnabled } from '@/lib/api/flags';
import { errorJson, gatewayPost } from '@/lib/api/bff';
import { getCurrentUser } from '@/lib/api/auth';

// Resend the verification email. The new path takes the email from the
// request body when given, else from the caller's identity token (so the
// VerifyEmailBanner keeps working unchanged); identity answers 200 with
// an empty object even for unknown emails, so existence is never revealed.
async function newResend(req: Request) {
  const body = (await req.json().catch(() => ({}))) as { email?: unknown };
  let email = typeof body?.email === 'string' ? body.email.trim().toLowerCase() : '';
  if (!email) {
    const me = await getCurrentUser();
    email = me?.email ?? '';
  }
  if (!email) return errorJson('Not signed in', 401);
  await gatewayPost('/api/v1/identity/auth/resend-verification', { email });
  return NextResponse.json({ ok: true });
}

async function oldResend() {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const user = await prisma.user.findUnique({
    where: { id: session.user.id },
    select: { email: true, emailVerified: true },
  });
  if (!user) return NextResponse.json({ error: 'Account not found' }, { status: 404 });
  if (user.emailVerified) return NextResponse.json({ ok: true, alreadyVerified: true });
  const token = await issueToken('verify', session.user.id, VERIFY_TTL_MS);
  void sendVerificationEmail(user.email, token);
  return NextResponse.json({ ok: true });
}

export async function POST(req: Request) {
  if (apiEnabled('AUTH')) return newResend(req);
  return oldResend();
}

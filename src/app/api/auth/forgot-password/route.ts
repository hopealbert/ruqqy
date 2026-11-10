import { NextResponse } from 'next/server';
import { prisma } from '@/lib/prisma';
import { issueToken, RESET_TTL_MS } from '@/lib/tokens';
import { sendPasswordResetEmail } from '@/lib/email';
import { recordEvent, EVENT } from '@/lib/events';

// Always answers with the same generic success so the endpoint never reveals
// whether an email address has an account.
export async function POST(req: Request) {
  const body = await req.json().catch(() => ({}));
  const email = String(body.email || '').trim().toLowerCase();
  if (email) {
    const user = await prisma.user.findUnique({ where: { email } });
    // Only credentials accounts can reset a password (Google accounts have none).
    if (user && user.passwordHash) {
      const token = await issueToken('reset', user.id, RESET_TTL_MS);
      await recordEvent(user.id, EVENT.PASSWORD_RESET_REQUESTED);
      void sendPasswordResetEmail(user.email, token);
    }
  }
  return NextResponse.json({
    ok: true,
    message: 'If an account exists for that email, a reset link is on its way.',
  });
}

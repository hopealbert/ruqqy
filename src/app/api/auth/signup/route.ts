import { NextResponse } from 'next/server';
import bcrypt from 'bcryptjs';
import crypto from 'node:crypto';
import { prisma } from '@/lib/prisma';
import { sendCapiEvent, consentFromCookies } from '@/lib/meta';
import { recordEvent, EVENT } from '@/lib/events';
import { issueToken, VERIFY_TTL_MS } from '@/lib/tokens';
import { sendVerificationEmail, sendWelcomeEmail } from '@/lib/email';

export async function POST(req: Request) {
  const body = await req.json().catch(() => ({}));
  const name = String(body.name || '').trim();
  const username = String(body.username || '').trim();
  const email = String(body.email || '').trim().toLowerCase();
  const password = String(body.password || '');

  if (!name || !username || !email || password.length < 8) {
    return NextResponse.json(
      { error: 'Name, username, email and a password of at least 8 characters are required.' },
      { status: 400 },
    );
  }
  if (!/^[A-Za-z0-9_.-]{3,32}$/.test(username)) {
    return NextResponse.json({ error: 'Username must be 3–32 characters: letters, numbers, dot, dash or underscore.' }, { status: 400 });
  }
  if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(email)) {
    return NextResponse.json({ error: 'That email address does not look valid.' }, { status: 400 });
  }
  const existing = await prisma.user.findFirst({ where: { OR: [{ email }, { username }] } });
  if (existing) {
    return NextResponse.json(
      { error: existing.email === email ? 'An account with that email already exists.' : 'That username is taken.' },
      { status: 409 },
    );
  }
  const passwordHash = await bcrypt.hash(password, 12);
  const user = await prisma.user.create({ data: { name, username, email, passwordHash } });

  await recordEvent(user.id, EVENT.SIGNUP, { provider: 'credentials' });

  // Email verification + welcome (fire-and-forget; delivery is not required
  // for the account to work — verification is softly enforced in the app).
  const verifyToken = await issueToken('verify', user.id, VERIFY_TTL_MS);
  void sendVerificationEmail(user.email, verifyToken);
  void sendWelcomeEmail(user.email, user.name);

  // CompleteRegistration, server-side; the browser fires the same event with
  // this event_id so Meta deduplicates the pair. Skipped without consent.
  const registrationEventId = crypto.randomUUID();
  void sendCapiEvent({
    eventName: 'CompleteRegistration',
    email: user.email,
    eventId: registrationEventId,
    eventSourceUrl: `${process.env.NEXTAUTH_URL || ''}/signup`,
    consent: consentFromCookies(req.headers.get('cookie')),
  });

  return NextResponse.json({ ok: true, registrationEventId });
}

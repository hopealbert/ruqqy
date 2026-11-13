import { NextResponse } from 'next/server';
import bcrypt from 'bcryptjs';
import crypto from 'node:crypto';
import { prisma } from '@/lib/prisma';
import { sendCapiEvent, consentFromCookies } from '@/lib/meta';
import { recordEvent, EVENT } from '@/lib/events';
import { issueToken, VERIFY_TTL_MS } from '@/lib/tokens';
import { sendVerificationEmail, sendWelcomeEmail } from '@/lib/email';
import { apiEnabled } from '@/lib/api/flags';
import { errorJson, gatewayPost } from '@/lib/api/bff';
import type { ApiUser } from '@/lib/api/types';

const USERNAME_RE = /^[A-Za-z0-9_.-]{3,32}$/;
const EMAIL_RE = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;

type ValidatedSignup = { name: string; username: string; email: string; password: string };

function validate(body: { name?: unknown; username?: unknown; email?: unknown; password?: unknown }): { error: string } | ValidatedSignup {
  const name = String(body.name || '').trim();
  const username = String(body.username || '').trim();
  const email = String(body.email || '').trim().toLowerCase();
  const password = String(body.password || '');
  if (!name || !username || !email || password.length < 8) {
    return { error: 'Name, username, email and a password of at least 8 characters are required.' };
  }
  if (!USERNAME_RE.test(username)) {
    return { error: 'Username must be 3–32 characters: letters, numbers, dot, dash or underscore.' };
  }
  if (!EMAIL_RE.test(email)) {
    return { error: 'That email address does not look valid.' };
  }
  return { name, username, email, password };
}

// --- New path: identity service via the gateway (API_AUTH flag) -----------
async function newSignup(body: Record<string, unknown>) {
  const v = validate(body);
  if ('error' in v) return errorJson(v.error, 400);
  const res = await gatewayPost<ApiUser>('/api/v1/identity/auth/signup', {
    name: v.name,
    username: v.username,
    email: v.email,
    password: v.password,
  });
  if (!res.ok) {
    // Identity answers 409 on a taken email/username, 400 on validation.
    return errorJson(res.message || 'Could not create the account.', res.status);
  }
  // No tokens are issued for an unverified account: the form shows the
  // check-your-email state instead of signing the user straight in.
  return NextResponse.json({ ok: true });
}

// --- Old path: Prisma + Auth.js (rollback) ---------------------------------
async function oldSignup(req: Request, body: Record<string, unknown>) {
  const v = validate(body);
  if ('error' in v) return errorJson(v.error, 400);
  const { name, username, email, password } = v;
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

export async function POST(req: Request) {
  const body = (await req.json().catch(() => ({}))) as Record<string, unknown>;
  if (apiEnabled('AUTH')) return newSignup(body);
  return oldSignup(req, body);
}

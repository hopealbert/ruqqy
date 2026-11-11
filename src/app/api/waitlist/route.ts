import { NextResponse } from 'next/server';
import { recordEvent, EVENT } from '@/lib/events';

// Notify-me signups for announced-but-unlaunched programmes. Stored as
// ActivityEvent rows (type "waitlist_signup") rather than a dedicated table:
// the email and programme slug ride in the event metadata, which keeps the
// log the single place future student-relations tooling reads.

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;
const SLUG_RE = /^[a-z0-9-]{1,64}$/;

export async function POST(req: Request) {
  const body = (await req.json().catch(() => null)) as { email?: unknown; programme?: unknown } | null;
  const email = typeof body?.email === 'string' ? body.email.trim().toLowerCase() : '';
  const programme = typeof body?.programme === 'string' ? body.programme.trim() : '';

  if (!email || email.length > 254 || !EMAIL_RE.test(email)) {
    return NextResponse.json({ error: 'Please enter a valid email address.' }, { status: 400 });
  }
  if (!SLUG_RE.test(programme)) {
    return NextResponse.json({ error: 'Unknown programme.' }, { status: 400 });
  }

  await recordEvent(null, EVENT.WAITLIST_SIGNUP, { email, programme });
  return NextResponse.json({ ok: true });
}

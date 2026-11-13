import { NextResponse } from 'next/server';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { errorJson } from '@/lib/api/bff';
import { joinWaitlist } from '@/lib/api/content';

// Notify-me signups for announced-but-unlaunched programmes. New path:
// stored by the content service (POST /waitlist), which emits
// waitlist.signed_up. Old path (rollback): stored as ActivityEvent rows
// (type "waitlist_signup").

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

  if (apiEnabled('WAITLIST')) {
    try {
      await joinWaitlist(email, programme);
    } catch (e) {
      const status = (e as { status?: number })?.status ?? 500;
      // A duplicate signup is a success to the caller (the content
      // service answers 200 with the same id).
      if (status >= 500) return errorJson('Something went wrong — please try again.', 502);
      return errorJson((e as Error)?.message || 'Something went wrong — please try again.', status);
    }
    return NextResponse.json({ ok: true });
  }

  await recordEvent(null, EVENT.WAITLIST_SIGNUP, { email, programme });
  return NextResponse.json({ ok: true });
}

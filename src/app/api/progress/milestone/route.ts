// BFF: mark a project milestone complete. New path (Go): learning
// POST /milestones/:key/complete.
//
// Known gap: the learning API has NO un-complete endpoint for
// milestones either, so done=false is refused with 501 rather than
// faked. The calendar list in the Go path only offers completing.
import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { userHasAccess } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';

export async function POST(req: Request) {
  if (!apiEnabled('CALENDAR')) return oldMilestone(req);
  const { key, done } = await req.json().catch(() => ({}));
  if (typeof key !== 'string' || !key) {
    return NextResponse.json({ error: 'key required' }, { status: 400 });
  }
  if (!done) {
    return NextResponse.json(
      { error: 'Un-marking a milestone is not supported yet — the learning API only records completions.' },
      { status: 501 },
    );
  }
  try {
    await gatewayFetch(`/api/v1/learning/milestones/${encodeURIComponent(key)}/complete`, {
      method: 'POST',
      body: {},
    });
    return NextResponse.json({ ok: true, done: true });
  } catch (e) {
    const err = e as ApiError;
    return NextResponse.json({ error: err.message || 'Could not save the milestone.' }, { status: err.status || 500 });
  }
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldMilestone(req: Request) {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  if (!(await userHasAccess(session.user))) return NextResponse.json({ error: 'Enrolment required' }, { status: 403 });
  const { key, done } = await req.json().catch(() => ({}));
  if (typeof key !== 'string' || !key) return NextResponse.json({ error: 'key required' }, { status: 400 });
  if (done) {
    const existing = await prisma.milestoneProgress.findUnique({
      where: { userId_milestoneKey: { userId: session.user.id, milestoneKey: key } },
      select: { done: true },
    });
    await prisma.milestoneProgress.upsert({
      where: { userId_milestoneKey: { userId: session.user.id, milestoneKey: key } },
      create: { userId: session.user.id, milestoneKey: key, done: true },
      update: { done: true },
    });
    if (!existing?.done) {
      await recordEvent(session.user.id, EVENT.MILESTONE_COMPLETED, { milestoneKey: key });
    }
  } else {
    await prisma.milestoneProgress.deleteMany({ where: { userId: session.user.id, milestoneKey: key } });
  }
  return NextResponse.json({ ok: true, done: !!done });
}

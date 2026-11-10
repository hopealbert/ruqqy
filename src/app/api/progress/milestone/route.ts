import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { userHasAccess } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';

export async function POST(req: Request) {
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

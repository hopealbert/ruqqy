// BFF: mark a session complete. New path (Go): learning POST
// /sessions/:lessonId/complete (idempotent, enrolment-checked by the
// service, emits lesson.completed).
//
// Known gap: the learning API has NO un-complete endpoint, so
// completed=false is refused with 501 rather than faked. The session
// toggle in the Go path only offers "mark complete".
import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { userEnrolledInCourse } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';

export async function POST(req: Request) {
  if (!apiEnabled('COURSES')) return oldSession(req);
  const { lessonId, completed } = await req.json().catch(() => ({}));
  if (typeof lessonId !== 'string' || !lessonId) {
    return NextResponse.json({ error: 'lessonId required' }, { status: 400 });
  }
  if (!completed) {
    return NextResponse.json(
      { error: 'Un-marking a session is not supported yet — the learning API only records completions.' },
      { status: 501 },
    );
  }
  try {
    await gatewayFetch(`/api/v1/learning/sessions/${encodeURIComponent(lessonId)}/complete`, {
      method: 'POST',
      body: {},
    });
    return NextResponse.json({ ok: true, completed: true });
  } catch (e) {
    const err = e as ApiError;
    return NextResponse.json({ error: err.message || 'Could not save your progress.' }, { status: err.status || 500 });
  }
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldSession(req: Request) {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const { lessonId, completed } = await req.json().catch(() => ({}));
  if (typeof lessonId !== 'string') return NextResponse.json({ error: 'lessonId required' }, { status: 400 });
  const lesson = await prisma.lesson.findUnique({
    where: { id: lessonId },
    select: { id: true, number: true, courseId: true },
  });
  if (!lesson) return NextResponse.json({ error: 'Lesson not found' }, { status: 404 });
  if (!(await userEnrolledInCourse(session.user, lesson.courseId)))
    return NextResponse.json({ error: 'Enrolment in this programme is required' }, { status: 403 });
  const existing = await prisma.sessionProgress.findUnique({
    where: { userId_lessonId: { userId: session.user.id, lessonId } },
    select: { id: true },
  });
  if (completed) {
    await prisma.sessionProgress.upsert({
      where: { userId_lessonId: { userId: session.user.id, lessonId } },
      create: { userId: session.user.id, lessonId },
      update: {},
    });
    if (!existing) {
      await recordEvent(session.user.id, EVENT.SESSION_COMPLETED, {
        lessonId,
        courseId: lesson.courseId,
        sessionNumber: lesson.number,
      });
    }
  } else {
    await prisma.sessionProgress.deleteMany({ where: { userId: session.user.id, lessonId } });
    if (existing) {
      await recordEvent(session.user.id, EVENT.SESSION_REOPENED, {
        lessonId,
        courseId: lesson.courseId,
        sessionNumber: lesson.number,
      });
    }
  }
  return NextResponse.json({ ok: true, completed: !!completed });
}

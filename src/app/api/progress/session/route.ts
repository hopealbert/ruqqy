import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { userEnrolledInCourse } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';

export async function POST(req: Request) {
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

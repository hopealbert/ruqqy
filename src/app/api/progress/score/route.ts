import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { computeScore } from '@/lib/progress';
import { userEnrolledInCourse } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';

export async function POST(req: Request) {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const body = await req.json().catch(() => ({}));
  const courseId = String(body.courseId || '');
  const components = {
    exercises: Number(body.exercises),
    quizzes: Number(body.quizzes),
    project: Number(body.project),
    exam: Number(body.exam),
  };
  if (!courseId || Object.values(components).some((v) => !Number.isFinite(v) || v < 0 || v > 100)) {
    return NextResponse.json({ error: 'Scores must be numbers between 0 and 100.' }, { status: 400 });
  }
  const course = await prisma.course.findUnique({ where: { id: courseId }, select: { id: true } });
  if (!course) return NextResponse.json({ error: 'Course not found' }, { status: 404 });
  if (!(await userEnrolledInCourse(session.user, courseId)))
    return NextResponse.json({ error: 'Enrolment in this programme is required' }, { status: 403 });
  const { weightedTotal, passed } = computeScore(components);
  const saved = await prisma.courseScore.upsert({
    where: { userId_courseId: { userId: session.user.id, courseId } },
    create: { userId: session.user.id, courseId, ...components, weightedTotal, passed },
    update: { ...components, weightedTotal, passed },
  });
  await recordEvent(session.user.id, EVENT.SCORE_SAVED, {
    courseId,
    weightedTotal: saved.weightedTotal,
    passed: saved.passed,
  });
  return NextResponse.json({ ok: true, weightedTotal: saved.weightedTotal, passed: saved.passed });
}

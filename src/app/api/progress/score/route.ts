// BFF: record graded marks. New path (Go): learning POST /scores with
// all four components at once; the weighted total (20/15/35/30, 70%
// pass) is computed by the learning service — this handler does NOT
// re-implement the maths.
import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { computeScore } from '@/lib/progress';
import { userEnrolledInCourse } from '@/lib/payments';
import { recordEvent, EVENT } from '@/lib/events';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import type { CourseScore } from '@/lib/api/learning';

export async function POST(req: Request) {
  if (!apiEnabled('COURSES')) return oldScore(req);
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
  try {
    const { data } = await gatewayFetch<CourseScore>('/api/v1/learning/scores', {
      method: 'POST',
      body: { course_id: courseId, ...components },
    });
    return NextResponse.json({ ok: true, weightedTotal: data.weighted_total, passed: data.passed });
  } catch (e) {
    const err = e as ApiError;
    return NextResponse.json({ error: err.message || 'Could not save the score.' }, { status: err.status || 500 });
  }
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldScore(req: Request) {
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

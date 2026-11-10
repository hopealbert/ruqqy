import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { getUserProgress } from '@/lib/progress';

export async function GET() {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const progress = await getUserProgress(session.user.id);
  return NextResponse.json({
    completedLessonIds: [...progress.completedLessonIds],
    scores: progress.scores.map((s) => ({
      courseId: s.courseId, exercises: s.exercises, quizzes: s.quizzes,
      project: s.project, exam: s.exam, weightedTotal: s.weightedTotal, passed: s.passed,
    })),
    doneMilestones: [...progress.doneMilestones],
  });
}

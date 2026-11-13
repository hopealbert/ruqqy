// BFF: learner progress state for the session toggle / finish button.
// New path (Go): scores from learning GET /scores, done milestones from
// learning GET /calendar.
//
// Known gap: the learning API has NO endpoint listing which sessions
// are complete (programme progress carries counts only), so
// completedLessonIds is always [] in the Go path. SessionToggle and
// CompleteAndContinue no longer depend on it: they offer "mark
// complete" and the completion itself is idempotent.
import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { getUserProgress } from '@/lib/progress';
import { apiEnabled } from '@/lib/api/flags';
import { getLearningCalendar, listScores } from '@/lib/api/learning';

export async function GET() {
  if (!apiEnabled('COURSES')) return oldState();
  const [scores, calendar] = await Promise.all([listScores(), getLearningCalendar()]);
  return NextResponse.json({
    completedLessonIds: [] as string[],
    scores: scores.map((s) => ({
      courseId: s.course_id,
      exercises: s.exercises,
      quizzes: s.quizzes,
      project: s.project,
      exam: s.exam,
      weightedTotal: s.weighted_total,
      passed: s.passed,
    })),
    doneMilestones: (calendar?.milestones ?? []).filter((m) => m.done).map((m) => m.key),
  });
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldState() {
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

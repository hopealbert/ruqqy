import { prisma } from '@/lib/prisma';
import { SCORE_WEIGHTS, PASS_MARK } from '@/lib/site';

export function computeScore(components: {
  exercises: number;
  quizzes: number;
  project: number;
  exam: number;
}) {
  const weightedTotal =
    (components.exercises * SCORE_WEIGHTS.exercises +
      components.quizzes * SCORE_WEIGHTS.quizzes +
      components.project * SCORE_WEIGHTS.project +
      components.exam * SCORE_WEIGHTS.exam) /
    100;
  return { weightedTotal: Math.round(weightedTotal * 100) / 100, passed: weightedTotal >= PASS_MARK };
}

/** Full progress snapshot for one user, keyed generically to catalogue rows. */
export async function getUserProgress(userId: string) {
  const [completed, scores, milestones] = await Promise.all([
    prisma.sessionProgress.findMany({
      where: { userId },
      select: { lessonId: true, completedAt: true },
    }),
    prisma.courseScore.findMany({ where: { userId } }),
    prisma.milestoneProgress.findMany({ where: { userId, done: true }, select: { milestoneKey: true } }),
  ]);
  return {
    completedLessonIds: new Set(completed.map((c) => c.lessonId)),
    completedCount: completed.length,
    scores,
    doneMilestones: new Set(milestones.map((m) => m.milestoneKey)),
  };
}

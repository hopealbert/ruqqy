import type { Metadata } from 'next';
import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import { getUserProgress } from '@/lib/progress';
import { PASS_MARK, SCORE_WEIGHTS } from '@/lib/site';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = { title: 'My Scores' };

// My Scores: every module in the user's enrolled programmes with the
// weighted breakdown from the existing scoring model (component marks are
// stored on CourseScore; the weighted total and pass state are computed by
// computeScore when marks are saved). Marks are recorded on the dashboard.

const fmt = (n: number) => (Number.isInteger(n) ? String(n) : n.toFixed(1));

export default async function ScoresPage() {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const user = session.user;

  const [programmes, progress] = await Promise.all([getPublishedProgrammes(), getUserProgress(user.id)]);
  const enrolledIds = hasPlatformOverride(user)
    ? new Set(programmes.map((p) => p.id))
    : await getEnrolledProgrammeIds(user.id);
  const enrolled = programmes.filter((p) => enrolledIds.has(p.id));
  const scoresByCourse = new Map(progress.scores.map((s) => [s.courseId, s]));

  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">Your progress</p>
        <h1>My Scores</h1>
        <p>
          Every module is weighted the same way: exercises {SCORE_WEIGHTS.exercises}%, quizzes{' '}
          {SCORE_WEIGHTS.quizzes}%, project {SCORE_WEIGHTS.project}%, final exam {SCORE_WEIGHTS.exam}
          %. The pass mark is {PASS_MARK}%. Record or update your marks on the{' '}
          <Link href="/dashboard">dashboard</Link>.
        </p>
      </div>

      {enrolled.length === 0 ? (
        <div className="notice">
          <h2>You are not enrolled in any programme yet</h2>
          <p>Your module scores will appear here once you enrol and start recording marks.</p>
          <Link href="/#curriculum" className="btn btn-primary">Browse the curriculum</Link>
        </div>
      ) : (
        enrolled.map((p) => (
          <section key={p.id} className="programme-block">
            <div className="programme-head">
              <div>
                <h2>{p.title}</h2>
                <p>{p.courses.length} modules</p>
              </div>
              <Link href={`/programme/${p.slug}`} className="btn btn-secondary btn-sm">Programme page</Link>
            </div>
            <div className="table-scroll">
              <table className="data">
                <thead>
                  <tr>
                    <th scope="col">Module</th>
                    <th scope="col">Exercises ({SCORE_WEIGHTS.exercises}%)</th>
                    <th scope="col">Quizzes ({SCORE_WEIGHTS.quizzes}%)</th>
                    <th scope="col">Project ({SCORE_WEIGHTS.project}%)</th>
                    <th scope="col">Exam ({SCORE_WEIGHTS.exam}%)</th>
                    <th scope="col">Total</th>
                    <th scope="col">Result</th>
                  </tr>
                </thead>
                <tbody>
                  {p.courses.map((c) => {
                    const s = scoresByCourse.get(c.id);
                    return (
                      <tr key={c.id}>
                        <td>
                          <Link href={`/courses/${c.slug}`}>{c.title}</Link>
                          <span className="cell-sub">{c.code}</span>
                        </td>
                        {s ? (
                          <>
                            <td>{fmt(s.exercises)}</td>
                            <td>{fmt(s.quizzes)}</td>
                            <td>{fmt(s.project)}</td>
                            <td>{fmt(s.exam)}</td>
                            <td><strong>{fmt(s.weightedTotal)}%</strong></td>
                            <td>
                              <span className={`badge ${s.passed ? 'badge-pass' : 'badge-todo'}`}>
                                {s.passed ? 'Passed' : 'Not yet'}
                              </span>
                            </td>
                          </>
                        ) : (
                          <>
                            <td colSpan={4} className="cell-muted">No marks recorded yet</td>
                            <td>—</td>
                            <td><span className="badge badge-todo">Not started</span></td>
                          </>
                        )}
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </section>
        ))
      )}
    </div>
  );
}

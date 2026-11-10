import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getPublishedProgrammes, getCatalogueTotals } from '@/lib/catalogue';
import { getUserProgress } from '@/lib/progress';
import { getCurrency, getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import ScoreForm from '@/components/ScoreForm';

export const dynamic = 'force-dynamic';

const fmtPrice = (n: number, currency: string) =>
  new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

export default async function DashboardPage({ searchParams }: { searchParams: Promise<{ enrolled?: string }> }) {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const user = session.user;
  const params = await searchParams;

  const [programmes, totals, progress, currency] = await Promise.all([
    getPublishedProgrammes(),
    getCatalogueTotals(),
    getUserProgress(user.id),
    getCurrency(),
  ]);
  const override = hasPlatformOverride(user);
  const enrolledProgrammeIds = override
    ? new Set(programmes.map((p) => p.id))
    : await getEnrolledProgrammeIds(user.id);
  const enrolledProgrammes = programmes.filter((p) => enrolledProgrammeIds.has(p.id));
  const enrolledCourses = enrolledProgrammes.flatMap((p) => p.courses);
  const enrolledCourseIds = new Set(enrolledCourses.map((c) => c.id));
  const scoresByCourse = new Map(progress.scores.map((s) => [s.courseId, s]));
  const passedCourses = progress.scores.filter((s) => s.passed && enrolledCourseIds.has(s.courseId)).length;

  // Continue where you left off: the next incomplete session across the
  // programmes this user is enrolled in, in catalogue order.
  let nextStep: { course: (typeof enrolledCourses)[number]; lesson: (typeof enrolledCourses)[number]['lessons'][number] } | null = null;
  for (const c of enrolledCourses) {
    const lesson = c.lessons.find((l) => !progress.completedLessonIds.has(l.id));
    if (lesson) {
      nextStep = { course: c, lesson };
      break;
    }
  }
  const allEnrolledComplete = enrolledCourses.length > 0 && !nextStep;
  const currentCourse = nextStep?.course;

  return (
    <div className="container">
      <h1>Your dashboard</h1>
      {params.enrolled && <p className="notice-inline">Enrolment complete — welcome aboard. Your programme is open below.</p>}

      <div className="stat-row">
        <div className="stat"><strong>{progress.completedCount}</strong><span>of {totals.lessons} sessions completed</span></div>
        <div className="stat"><strong>{passedCourses}</strong><span>of {totals.courses} modules passed</span></div>
        <div className="stat"><strong>{enrolledProgrammes.length}</strong><span>of {totals.programmes} programmes enrolled</span></div>
        <div className="stat"><strong>{currentCourse ? currentCourse.code : '—'}</strong><span>current module</span></div>
      </div>

      <h2>Continue where you left off</h2>
      {nextStep ? (
        <article className="card continue-card">
          <p className="course-code">{nextStep.course.code} · Session {nextStep.lesson.number}</p>
          <h3>{nextStep.lesson.title}</h3>
          <p>Your next incomplete session in {nextStep.course.title}.</p>
          <Link href={`/courses/${nextStep.course.slug}/sessions/${nextStep.lesson.number}`} className="btn btn-primary">
            Continue with session {nextStep.lesson.number}
          </Link>
        </article>
      ) : allEnrolledComplete ? (
        <div className="notice">
          <p><strong>Everything is complete.</strong> You have finished every session in the programmes you are enrolled in — well done.</p>
        </div>
      ) : (
        <div className="notice">
          <h3>You are not enrolled in any programme yet</h3>
          <p>Browse the programmes below and enrol to start learning. One enrolment opens every module in a programme.</p>
          <Link href="#programmes" className="btn btn-primary">Browse programmes</Link>
        </div>
      )}

      <h2 id="programmes">Programmes</h2>
      {programmes.length === 0 ? (
        <p>No programmes are published yet. Please check back soon.</p>
      ) : (
        programmes.map((p) => {
          const isEnrolled = enrolledProgrammeIds.has(p.id);
          const price = Number(p.price);
          const programmeLessons = p.courses.reduce((n, c) => n + c.lessons.length, 0);
          const programmeDone = p.courses.reduce(
            (n, c) => n + c.lessons.filter((l) => progress.completedLessonIds.has(l.id)).length,
            0,
          );
          return (
            <section key={p.id} className="programme-block">
              <div className="programme-head">
                <div>
                  <h3>{p.title}</h3>
                  <p>
                    {p.courses.length} modules · {programmeLessons} sessions
                    {isEnrolled
                      ? <> · {programmeDone} sessions completed · <span className="badge badge-pass">Enrolled</span></>
                      : <> · {price === 0 ? 'Free to enrol' : fmtPrice(price, currency)}</>}
                  </p>
                </div>
                {!isEnrolled && (
                  <Link href={`/checkout/${p.slug}`} className="btn btn-primary btn-sm">
                    {price === 0 ? 'Enrol free' : 'Enrol'}
                  </Link>
                )}
              </div>
              <div className="dashboard-courses">
                {p.courses.map((c) => {
                  const done = c.lessons.filter((l) => progress.completedLessonIds.has(l.id)).length;
                  const score = scoresByCourse.get(c.id);
                  return (
                    <article key={c.id} className="card course-row">
                      <div>
                        <p className="course-code">Module {c.code} · Semester {c.semester} · Block {c.block}</p>
                        <h4><Link href={`/courses/${c.slug}`}>{c.title}</Link></h4>
                        {isEnrolled ? (
                          <p>{done} of {c.lessons.length} sessions completed{score ? ` · Score ${score.weightedTotal}%${score.passed ? ' (passed)' : ''}` : ''}</p>
                        ) : (
                          <p>{c.lessons.length} sessions · opens with {p.title} enrolment</p>
                        )}
                      </div>
                      {isEnrolled && (
                        <Link href={`/courses/${c.slug}`} className="btn btn-secondary btn-sm">Open module</Link>
                      )}
                    </article>
                  );
                })}
              </div>
            </section>
          );
        })
      )}

      {enrolledCourses.length > 0 && (
        <>
          <h2>Record your marks</h2>
          <div className="score-forms">
            {enrolledCourses.map((c) => {
              const s = scoresByCourse.get(c.id);
              return (
                <ScoreForm
                  key={c.id}
                  courseId={c.id}
                  courseCode={c.code}
                  initial={s ? { exercises: s.exercises, quizzes: s.quizzes, project: s.project, exam: s.exam, weightedTotal: s.weightedTotal, passed: s.passed } : undefined}
                />
              );
            })}
          </div>
        </>
      )}
    </div>
  );
}

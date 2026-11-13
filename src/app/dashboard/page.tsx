import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getPublishedProgrammes, getCatalogueTotals } from '@/lib/catalogue';
import { getUserProgress } from '@/lib/progress';
import { getCurrency, getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import ScoreForm from '@/components/ScoreForm';
import { apiEnabled } from '@/lib/api/flags';
import { getCurrentUser } from '@/lib/api/auth';
import { getProgramme, listProgrammes } from '@/lib/api/catalogue';
import { getPricing } from '@/lib/api/commerce';
import {
  getLearningDashboard,
  getProgrammeProgress,
  listScores,
  type LearningDashboard,
} from '@/lib/api/learning';
import type { ProgrammeDetail } from '@/lib/api/types';

export const dynamic = 'force-dynamic';

const fmtPrice = (n: number, currency: string) =>
  new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

export default async function DashboardPage({ searchParams }: { searchParams: Promise<{ enrolled?: string }> }) {
  const params = await searchParams;
  if (apiEnabled('DASHBOARD')) return <GoDashboard enrolled={!!params.enrolled} />;
  return <LegacyDashboard enrolled={!!params.enrolled} />;
}

// --- New path: learning dashboard + catalogue details -----------------------
// Per-module progress comes from learning; module titles/codes/ids and
// programme prices come from the catalogue/commerce reads. The resume
// pointer is the learning dashboard's resume_target — never recomputed
// here (the old page walked the catalogue looking for the first
// incomplete lesson; the service owns that now).
async function GoDashboard({ enrolled }: { enrolled: boolean }) {
  const me = await getCurrentUser();
  if (!me) redirect('/signin');
  const dash: LearningDashboard | null = await getLearningDashboard();
  if (!dash) redirect('/signin');

  const override = me.role === 'ADMIN' || me.access;
  const programmes = await listProgrammes();
  const enrolledSlugs = override
    ? programmes.map((p) => p.slug)
    : me.enrolled_programme_slugs;
  const enrolledSet = new Set(enrolledSlugs);

  const details = new Map<string, ProgrammeDetail>();
  await Promise.all(
    programmes.map(async (p) => {
      const d = await getProgramme(p.slug);
      if (d) details.set(p.slug, d);
    }),
  );
  const totals = {
    programmes: programmes.length,
    courses: programmes.reduce((n, p) => n + (p.module_count ?? 0), 0),
    lessons: programmes.reduce((n, p) => n + (p.session_count ?? 0), 0),
  };
  const completedCount = dash.programmes.reduce((n, p) => n + p.completed_sessions, 0);

  const progressBySlug = new Map<string, Map<string, { completed: number; total: number; percent: number }>>();
  await Promise.all(
    [...enrolledSet].map(async (slug) => {
      const prog = await getProgrammeProgress(slug);
      if (prog) {
        progressBySlug.set(
          slug,
          new Map(prog.modules.map((m) => [m.course_slug, { completed: m.completed_sessions, total: m.total_sessions, percent: m.progress_percent }])),
        );
      }
    }),
  );
  const scores = await listScores();
  const scoresBySlug = new Map(scores.map((s) => [s.course_slug, s]));
  const enrolledModules = programmes
    .filter((p) => enrolledSet.has(p.slug))
    .flatMap((p) => (details.get(p.slug)?.modules ?? []).map((m) => ({ ...m, programmeSlug: p.slug })));
  const enrolledSlugsSet = new Set(enrolledModules.map((m) => m.slug));
  const passedCourses = scores.filter((s) => s.passed && enrolledSlugsSet.has(s.course_slug)).length;

  const resume = dash.resume_target;
  const resumeCourse = resume
    ? enrolledModules.find((m) => m.slug === resume.course_slug)
    : undefined;
  const allEnrolledComplete = enrolledModules.length > 0 && !resume;

  const pricing = new Map<string, string>();
  await Promise.all(
    programmes.map(async (p) => {
      const pr = await getPricing(p.slug);
      if (pr) pricing.set(p.slug, pr.currency);
    }),
  );

  return (
    <div className="container">
      <h1>Your dashboard</h1>
      {enrolled && <p className="notice-inline">Enrolment complete — welcome aboard. Your programme is open below.</p>}

      <div className="stat-row">
        <div className="stat"><strong>{completedCount}</strong><span>of {totals.lessons} sessions completed</span></div>
        <div className="stat"><strong>{passedCourses}</strong><span>of {totals.courses} modules passed</span></div>
        <div className="stat"><strong>{enrolledSet.size}</strong><span>of {totals.programmes} programmes enrolled</span></div>
        <div className="stat"><strong>{resumeCourse ? resumeCourse.code : '—'}</strong><span>current module</span></div>
      </div>

      <h2>Continue where you left off</h2>
      {resume && resumeCourse ? (
        <article className="card continue-card">
          <p className="course-code">{resumeCourse.code} · Session {resume.lesson_number}</p>
          <h3>{resume.lesson_title}</h3>
          <p>Your next incomplete session in {resumeCourse.title}.</p>
          <Link href={resume.lesson_url} className="btn btn-primary">
            Continue with session {resume.lesson_number}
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
          const isEnrolled = enrolledSet.has(p.slug);
          const detail = details.get(p.slug);
          const modules = detail?.modules ?? [];
          const price = Number(p.price);
          const currency = pricing.get(p.slug) || 'USD';
          const programmeLessons = p.session_count ?? modules.reduce((n, c) => n + (c.lesson_count ?? 0), 0);
          const programmeDone = dash.programmes.find((x) => x.programme_slug === p.slug)?.completed_sessions ?? 0;
          const moduleProgress = progressBySlug.get(p.slug);
          return (
            <section key={p.id} className="programme-block">
              <div className="programme-head">
                <div>
                  <h3>{p.title}</h3>
                  <p>
                    {modules.length} modules · {programmeLessons} sessions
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
                {modules.map((c) => {
                  const prog = moduleProgress?.get(c.slug);
                  const done = prog ? prog.completed : 0;
                  const total = prog ? prog.total : (c.lesson_count ?? 0);
                  const score = scoresBySlug.get(c.slug);
                  return (
                    <article key={c.id} className="card course-row">
                      <div>
                        <p className="course-code">Module {c.code} · Semester {c.semester} · Block {c.block}</p>
                        <h4><Link href={`/courses/${c.slug}`}>{c.title}</Link></h4>
                        {isEnrolled ? (
                          <p>{done} of {total} sessions completed{score ? ` · Score ${score.weighted_total}%${score.passed ? ' (passed)' : ''}` : ''}</p>
                        ) : (
                          <p>{total} sessions · opens with {p.title} enrolment</p>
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

      {enrolledModules.length > 0 && (
        <>
          <h2>Record your marks</h2>
          <div className="score-forms">
            {enrolledModules.map((c) => {
              const s = scoresBySlug.get(c.slug);
              return (
                <ScoreForm
                  key={c.id}
                  courseId={c.id}
                  courseCode={c.code}
                  initial={s ? { exercises: s.exercises, quizzes: s.quizzes, project: s.project, exam: s.exam, weightedTotal: s.weighted_total, passed: s.passed } : undefined}
                />
              );
            })}
          </div>
        </>
      )}
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyDashboard({ enrolled }: { enrolled: boolean }) {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const user = session.user;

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
      {enrolled && <p className="notice-inline">Enrolment complete — welcome aboard. Your programme is open below.</p>}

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

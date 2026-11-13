import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getCourseBySlug } from '@/lib/catalogue';
import { getCurrency, userEnrolledInProgramme } from '@/lib/payments';
import CourseProgressList from '@/components/CourseProgressList';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import { getCurrentUser } from '@/lib/api/auth';
import { getPricing } from '@/lib/api/commerce';
import { listCourseLessons } from '@/lib/api/learning';
import type { Course, Programme } from '@/lib/api/types';

export const dynamic = 'force-dynamic';

const fmtPrice = (n: number, currency: string) =>
  new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

export default async function CoursePage({ params }: { params: Promise<{ code: string }> }) {
  const { code } = await params;
  if (apiEnabled('COURSES')) return <GoCoursePage code={code} />;
  return <LegacyCoursePage code={code} />;
}

// --- New path: catalogue course + programme + lesson refs -------------------
// Known gap: there is no read endpoint for a course's documents, so the
// "Module material" list cannot be rendered from the API and is omitted
// in the Go path. (The materials pages themselves are out of scope.)
async function GoCoursePage({ code }: { code: string }) {
  const me = await getCurrentUser();
  if (!me) redirect('/signin');
  let course: Course;
  try {
    const res = await gatewayFetch<Course>(`/api/v1/catalogue/courses/${encodeURIComponent(code)}`);
    course = res.data;
  } catch (e) {
    if ((e as ApiError)?.notFound) notFound();
    throw e;
  }
  const programme: Programme = (
    await gatewayFetch<Programme>(`/api/v1/catalogue/programmes/by-id/${encodeURIComponent(course.programme_id)}`)
  ).data;
  const lessons = await listCourseLessons(programme.slug, course.id);
  const enrolled =
    me.role === 'ADMIN' || me.access || me.enrolled_programme_slugs.includes(programme.slug);
  const pricing = await getPricing(programme.slug);
  const currency = pricing?.currency || 'USD';
  const programmePrice = Number(programme.price);
  return (
    <div className="container">
      <p className="crumb"><Link href="/dashboard">Dashboard</Link> / {course.code}</p>
      <h1>{course.code} — {course.title}</h1>
      <p className="course-standfirst">
        Module of {programme.title} · Semester {course.semester} · Block {course.block} · {lessons.length} sessions
      </p>
      <div className="prose">
        <p>{course.description}</p>
        {course.topics && <p><strong>Topics:</strong> {course.topics}</p>}
      </div>

      {enrolled ? (
        <>
          <p className="form-status" role="status">You are enrolled in {programme.title} — this module is open to you.</p>
          <h2>Sessions</h2>
          <CourseProgressList
            courseSlug={course.slug}
            lessons={lessons.map((l) => ({ id: l.id, number: l.number, title: l.title }))}
          />
        </>
      ) : (
        <>
          <div className="notice">
            <h2>This module is part of {programme.title}</h2>
            <p>
              Modules are not sold individually: one enrolment in {programme.title} opens this
              module and every other module in the programme.
              {programmePrice === 0
                ? ' The programme is currently free to enrol.'
                : ` Programme price: ${fmtPrice(programmePrice, currency)}.`}
            </p>
            <Link href={`/checkout/${programme.slug}`} className="btn btn-primary">
              {programmePrice === 0 ? `Enrol free in ${programme.title}` : `Enrol in ${programme.title}`}
            </Link>
          </div>
          <h2>Sessions in this module</h2>
          <ol className="session-list">
            {lessons.map((l) => (
              <li key={l.id}>
                <span className="session-row-static">
                  <span className="session-no">{l.number}</span>
                  <span className="session-title">{l.title}</span>
                </span>
              </li>
            ))}
          </ol>
        </>
      )}
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
const DOC_LINKS: { kind: string; label: string }[] = [
  { kind: 'overview', label: 'Module overview' },
  { kind: 'quizzes', label: 'Checkpoint quizzes' },
  { kind: 'project', label: 'Module project' },
  { kind: 'exam', label: 'Final exam' },
  { kind: 'appendices', label: 'Appendices & solutions' },
];

async function LegacyCoursePage({ code }: { code: string }) {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const course = await getCourseBySlug(code);
  if (!course) notFound();
  const programme = course.programme;
  const enrolled = await userEnrolledInProgramme(session.user, programme.id);
  const currency = await getCurrency();
  const docKinds = new Set(course.documents.map((d) => d.kind));
  const programmePrice = Number(programme.price);
  return (
    <div className="container">
      <p className="crumb"><Link href="/dashboard">Dashboard</Link> / {course.code}</p>
      <h1>{course.code} — {course.title}</h1>
      <p className="course-standfirst">
        Module of {programme.title} · Semester {course.semester} · Block {course.block} · {course.lessons.length} sessions
      </p>
      <div className="prose">
        <p>{course.description}</p>
        {course.topics && <p><strong>Topics:</strong> {course.topics}</p>}
      </div>

      {enrolled ? (
        <>
          <p className="form-status" role="status">You are enrolled in {programme.title} — this module is open to you.</p>
          <h2>Sessions</h2>
          <CourseProgressList
            courseSlug={course.slug}
            lessons={course.lessons.map((l) => ({ id: l.id, number: l.number, title: l.title }))}
          />

          <h2>Module material</h2>
          <ul className="doc-links">
            {DOC_LINKS.filter((d) => docKinds.has(d.kind)).map((d) => (
              <li key={d.kind}>
                <Link href={`/courses/${course.slug}/materials/${d.kind}`}>{d.label}</Link>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <>
          <div className="notice">
            <h2>This module is part of {programme.title}</h2>
            <p>
              Modules are not sold individually: one enrolment in {programme.title} opens this
              module and every other module in the programme.
              {programmePrice === 0
                ? ' The programme is currently free to enrol.'
                : ` Programme price: ${fmtPrice(programmePrice, currency)}.`}
            </p>
            <Link href={`/checkout/${programme.slug}`} className="btn btn-primary">
              {programmePrice === 0 ? `Enrol free in ${programme.title}` : `Enrol in ${programme.title}`}
            </Link>
          </div>
          <h2>Sessions in this module</h2>
          <ol className="session-list">
            {course.lessons.map((l) => (
              <li key={l.id}>
                <span className="session-row-static">
                  <span className="session-no">{l.number}</span>
                  <span className="session-title">{l.title}</span>
                </span>
              </li>
            ))}
          </ol>
        </>
      )}
    </div>
  );
}

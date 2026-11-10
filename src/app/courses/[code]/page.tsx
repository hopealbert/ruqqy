import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getCourseBySlug } from '@/lib/catalogue';
import { getCurrency, userEnrolledInProgramme } from '@/lib/payments';
import CourseProgressList from '@/components/CourseProgressList';

export const dynamic = 'force-dynamic';

const DOC_LINKS: { kind: string; label: string }[] = [
  { kind: 'overview', label: 'Module overview' },
  { kind: 'quizzes', label: 'Checkpoint quizzes' },
  { kind: 'project', label: 'Module project' },
  { kind: 'exam', label: 'Final exam' },
  { kind: 'appendices', label: 'Appendices & solutions' },
];

const fmtPrice = (n: number, currency: string) =>
  new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

export default async function CoursePage({ params }: { params: Promise<{ code: string }> }) {
  const { code } = await params;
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

import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { getLesson, getLessonNeighbours, getStaticLessonParams } from '@/lib/catalogue';
import Markdown from '@/components/Markdown';
import SessionToggle from '@/components/SessionToggle';
import CompleteAndContinue from '@/components/CompleteAndContinue';
import LessonViewTracker from '@/components/LessonViewTracker';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import { getCurrentUser } from '@/lib/api/auth';
import { listCourseLessons } from '@/lib/api/learning';
import type { Course, Lesson, Programme } from '@/lib/api/types';

export const dynamic = 'force-dynamic';

export async function generateStaticParams() {
  // NOTE (Phase 6 build quirk): this must actually invoke the legacy
  // helper AND the call must succeed. Returning [] directly in Go mode,
  // or catching a failed helper call and returning [], both break the
  // build with "Invariant: no direct app page entry found for /_not-found"
  // (verified across five builds). With `dynamic = 'force-dynamic'` no
  // lesson page is prerendered either way, so the returned params only
  // matter for the legacy SSG path — but the build still needs a reachable
  // DATABASE_URL, exactly as the pristine tree does (Vercel provides it;
  // locally point it at a Postgres with the Prisma schema pushed).
  const params = await getStaticLessonParams();
  if (apiEnabled('COURSES')) return [];
  return params;
}

interface Video {
  session: number;
  title: string;
  channel: string;
  url: string;
  duration: string;
  note: string;
}

export default async function SessionPage({ params }: { params: Promise<{ code: string; n: string }> }) {
  const { code, n } = await params;
  const lessonNumber = Number(n);
  if (apiEnabled('COURSES')) return <GoSessionPage code={code} lessonNumber={lessonNumber} />;
  return <LegacySessionPage code={code} lessonNumber={lessonNumber} />;
}

// --- New path: catalogue lesson (gated by the service) ----------------------
async function GoSessionPage({ code, lessonNumber }: { code: string; lessonNumber: number }) {
  const me = await getCurrentUser();
  if (!me) redirect('/signin');
  let course: Course;
  try {
    course = (await gatewayFetch<Course>(`/api/v1/catalogue/courses/${encodeURIComponent(code)}`)).data;
  } catch (e) {
    if ((e as ApiError)?.notFound) notFound();
    throw e;
  }
  let lesson: Lesson;
  try {
    lesson = (
      await gatewayFetch<Lesson>(`/api/v1/catalogue/courses/${encodeURIComponent(code)}/lessons/${lessonNumber}`)
    ).data;
  } catch (e) {
    const err = e as ApiError;
    if (err.notFound) notFound();
    if (err.forbidden) {
      const programme: Programme = (
        await gatewayFetch<Programme>(`/api/v1/catalogue/programmes/by-id/${encodeURIComponent(course.programme_id)}`)
      ).data;
      return (
        <div className="container">
          <p className="crumb"><Link href="/dashboard">Dashboard</Link> / <Link href={`/courses/${course.slug}`}>{course.code}</Link> / Session {lessonNumber}</p>
          <h1>{course.code} · Session {lessonNumber}</h1>
          <div className="notice">
            <h2>Enrolment required</h2>
            <p>This session is part of {programme.title}. One enrolment opens this module and every other module in the programme.</p>
            <Link href={`/checkout/${programme.slug}`} className="btn btn-primary">Enrol in {programme.title}</Link>
          </div>
        </div>
      );
    }
    throw e;
  }
  const programme: Programme = (
    await gatewayFetch<Programme>(`/api/v1/catalogue/programmes/by-id/${encodeURIComponent(course.programme_id)}`)
  ).data;
  const refs = await listCourseLessons(programme.slug, course.id);
  const idx = refs.findIndex((l) => l.number === lessonNumber);
  const prev = idx > 0 ? refs[idx - 1] : null;
  const next = idx >= 0 && idx < refs.length - 1 ? refs[idx + 1] : null;
  const videos = (lesson.videos as unknown as Video[]) || [];

  return (
    <div className="container">
      <LessonViewTracker courseCode={course.code} lessonNumber={lesson.number} />
      <p className="crumb">
        <Link href="/dashboard">Dashboard</Link> /{' '}
        <Link href={`/courses/${course.slug}`}>{course.code}</Link> / Session {lesson.number}
      </p>
      <h1>{course.code} · Session {lesson.number}: {lesson.title}</h1>

      <div className="session-actions">
        <SessionToggle lessonId={lesson.id} />
      </div>

      <div className="session-video card">
        <h2>Session video{videos.length > 1 ? 's' : ''}</h2>
        {videos.length > 0 ? (
          <ul className="video-list">
            {videos.map((v) => (
              <li key={v.url}>
                <a href={v.url} target="_blank" rel="noreferrer">{v.title}</a>
                <span className="video-meta">{v.channel}{v.duration ? ` · ${v.duration}` : ''}</span>
                {v.note && <span className="video-note">{v.note}</span>}
              </li>
            ))}
          </ul>
        ) : (
          <p>No video is assigned to this session. The written lesson below is complete on its own; every fact, example and exercise you need is in the text.</p>
        )}
      </div>

      <article className="prose session-body">
        <Markdown>{lesson.body}</Markdown>
      </article>

      <CompleteAndContinue
        lessonId={lesson.id}
        nextHref={next ? `/courses/${course.slug}/sessions/${next.number}` : null}
        courseHref={`/courses/${course.slug}`}
      />

      <nav className="prev-next" aria-label="Session navigation">
        {prev ? (
          <Link href={`/courses/${course.slug}/sessions/${prev.number}`}>← Session {prev.number}: {prev.title}</Link>
        ) : <span />}
        {next && (
          <Link href={`/courses/${course.slug}/sessions/${next.number}`}>Session {next.number}: {next.title} →</Link>
        )}
      </nav>
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacySessionPage({ code, lessonNumber }: { code: string; lessonNumber: number }) {
  const lesson = await getLesson(code, lessonNumber);
  if (!lesson) notFound();
  const { prev, next } = await getLessonNeighbours(lesson.courseId, lessonNumber);
  const videos = (lesson.videos as unknown as Video[]) || [];

  return (
    <div className="container">
      <LessonViewTracker courseCode={lesson.course.code} lessonNumber={lesson.number} />
      <p className="crumb">
        <Link href="/dashboard">Dashboard</Link> /{' '}
        <Link href={`/courses/${lesson.course.slug}`}>{lesson.course.code}</Link> / Session {lesson.number}
      </p>
      <h1>{lesson.course.code} · Session {lesson.number}: {lesson.title}</h1>

      <div className="session-actions">
        <SessionToggle lessonId={lesson.id} />
      </div>

      <div className="session-video card">
        <h2>Session video{videos.length > 1 ? 's' : ''}</h2>
        {videos.length > 0 ? (
          <ul className="video-list">
            {videos.map((v) => (
              <li key={v.url}>
                <a href={v.url} target="_blank" rel="noreferrer">{v.title}</a>
                <span className="video-meta">{v.channel}{v.duration ? ` · ${v.duration}` : ''}</span>
                {v.note && <span className="video-note">{v.note}</span>}
              </li>
            ))}
          </ul>
        ) : (
          <p>No video is assigned to this session. The written lesson below is complete on its own; every fact, example and exercise you need is in the text.</p>
        )}
      </div>

      <article className="prose session-body">
        <Markdown>{lesson.body}</Markdown>
      </article>

      <CompleteAndContinue
        lessonId={lesson.id}
        nextHref={next ? `/courses/${lesson.course.slug}/sessions/${next.number}` : null}
        courseHref={`/courses/${lesson.course.slug}`}
      />

      <nav className="prev-next" aria-label="Session navigation">
        {prev ? (
          <Link href={`/courses/${lesson.course.slug}/sessions/${prev.number}`}>← Session {prev.number}: {prev.title}</Link>
        ) : <span />}
        {next && (
          <Link href={`/courses/${lesson.course.slug}/sessions/${next.number}`}>Session {next.number}: {next.title} →</Link>
        )}
      </nav>
    </div>
  );
}

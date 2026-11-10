import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getLesson, getLessonNeighbours, getStaticLessonParams } from '@/lib/catalogue';
import Markdown from '@/components/Markdown';
import SessionToggle from '@/components/SessionToggle';
import CompleteAndContinue from '@/components/CompleteAndContinue';
import LessonViewTracker from '@/components/LessonViewTracker';

export const revalidate = 3600;

export async function generateStaticParams() {
  return getStaticLessonParams();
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

import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getLesson, getProgrammeBySlug } from '@/lib/catalogue';
import { promiseFor } from '@/lib/programme-presentation';
import Markdown from '@/components/Markdown';
import { apiEnabled } from '@/lib/api/flags';
import { getPreviewLesson, getProgramme } from '@/lib/api/catalogue';

export const dynamic = 'force-dynamic';

// Public lesson previews: ONLY sessions 1 and 2 of the programme's first
// module are public. Everything else stays behind enrolment — any other n
// (or any other module) is a 404 here, and the canonical lesson URLs under
// /courses/… remain auth-gated by middleware as before.
const PREVIEW_NUMBERS = [1, 2];

interface Video {
  session: number;
  title: string;
  channel: string;
  url: string;
  duration: string;
  note: string;
}

export async function generateMetadata({ params }: { params: Promise<{ slug: string; n: string }> }): Promise<Metadata> {
  const { slug, n } = await params;
  if (apiEnabled('PREVIEW')) {
    const programme = await getProgramme(slug);
    if (!programme) return {};
    return { title: `Free preview · Session ${n} · ${programme.title}` };
  }
  const programme = await getProgrammeBySlug(slug);
  if (!programme) return {};
  return { title: `Free preview · Session ${n} · ${programme.title}` };
}

export default async function PreviewPage({ params }: { params: Promise<{ slug: string; n: string }> }) {
  const { slug, n } = await params;
  const lessonNumber = Number(n);
  if (!PREVIEW_NUMBERS.includes(lessonNumber)) notFound();

  if (apiEnabled('PREVIEW')) {
    const programme = await getProgramme(slug);
    if (!programme) notFound();
    const firstModule = programme.modules[0];
    if (!firstModule) notFound();
    const lesson = await getPreviewLesson(slug, lessonNumber);
    if (!lesson) notFound();
    const videos: Video[] = (lesson.videos ?? []).map((v) => ({
      session: lessonNumber,
      title: v.title,
      channel: '',
      url: v.url,
      duration: '',
      note: '',
    }));
    const totalLessons = programme.session_count ?? programme.modules.reduce((m, c) => m + (c.lesson_count ?? 0), 0);
    const free = Number(programme.price) === 0;
    return (
      <PreviewBody
        slug={slug}
        programmeTitle={programme.title}
        programmeDescription={programme.description}
        moduleCode={firstModule.code}
        moduleTitle={firstModule.title}
        lessonNumber={lesson.number}
        lessonTitle={lesson.title}
        lessonBody={lesson.body}
        videos={videos}
        totalLessons={totalLessons}
        free={free}
      />
    );
  }

  const programme = await getProgrammeBySlug(slug);
  if (!programme) notFound();
  const firstModule = programme.courses[0];
  if (!firstModule) notFound();

  const lesson = await getLesson(firstModule.slug, lessonNumber);
  if (!lesson) notFound();
  const videos = (lesson.videos as unknown as Video[]) || [];
  const totalLessons = programme.courses.reduce((m, c) => m + c.lessons.length, 0);
  const free = Number(programme.price) === 0;

  return (
    <PreviewBody
      slug={slug}
      programmeTitle={programme.title}
      programmeDescription={programme.description}
      moduleCode={firstModule.code}
      moduleTitle={firstModule.title}
      lessonNumber={lesson.number}
      lessonTitle={lesson.title}
      lessonBody={lesson.body}
      videos={videos}
      totalLessons={totalLessons}
      free={free}
    />
  );
}

function PreviewBody({
  slug,
  programmeTitle,
  programmeDescription,
  moduleCode,
  moduleTitle,
  lessonNumber,
  lessonTitle,
  lessonBody,
  videos,
  totalLessons,
  free,
}: {
  slug: string;
  programmeTitle: string;
  programmeDescription: string;
  moduleCode: string;
  moduleTitle: string;
  lessonNumber: number;
  lessonTitle: string;
  lessonBody: string;
  videos: Video[];
  totalLessons: number;
  free: boolean;
}) {
  return (
    <div className="container">
      <p className="crumb">
        <Link href={`/programme/${slug}`}>{programmeTitle}</Link> / Free preview / Session {lessonNumber}
      </p>
      <span className="preview-badge">Free preview</span>
      <h1>{moduleCode} · Session {lessonNumber}: {lessonTitle}</h1>
      <div className="notice">
        <p>
          <strong>You are reading a free preview</strong> — session {lessonNumber} of{' '}
          {moduleCode} ({moduleTitle}), the first module of {programmeTitle}. Enrolled
          students get all {totalLessons} sessions, the module materials, grading and the
          production capstone. {promiseFor(slug, programmeDescription)}
        </p>
        <p>
          <Link href={`/checkout/${slug}`} className="btn btn-primary">
            {free ? `Enrol free in ${programmeTitle}` : `Enrol in ${programmeTitle}`}
          </Link>{' '}
          <Link href={`/programme/${slug}`} className="btn btn-outline-ink">See the full programme</Link>
        </p>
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
        <Markdown>{lessonBody}</Markdown>
      </article>

      <nav className="prev-next" aria-label="Preview navigation">
        {lessonNumber > 1 ? (
          <Link href={`/programme/${slug}/preview/${lessonNumber - 1}`}>← Preview session {lessonNumber - 1}</Link>
        ) : <span />}
        {lessonNumber < PREVIEW_NUMBERS.length ? (
          <Link href={`/programme/${slug}/preview/${lessonNumber + 1}`}>Preview session {lessonNumber + 1} →</Link>
        ) : (
          <Link href={`/checkout/${slug}`}>{free ? 'Enrol free to continue →' : 'Enrol to continue →'}</Link>
        )}
      </nav>
    </div>
  );
}

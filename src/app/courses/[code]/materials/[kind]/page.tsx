import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getCourseDocument } from '@/lib/catalogue';
import Markdown from '@/components/Markdown';
import Reveal from '@/components/Reveal';

export const revalidate = 3600;

/** Split markdown into (heading, body) sections at level-2 headings. */
function splitSections(md: string): { heading: string | null; body: string }[] {
  const parts = md.split(/^(?=## )/m);
  return parts.map((p) => {
    const m = p.match(/^## (.+)\n?/);
    if (m) return { heading: m[1].trim(), body: p.slice(m[0].length) };
    return { heading: null, body: p };
  });
}

const HIDDEN = /answer|solution/i;

export default async function MaterialsPage({ params }: { params: Promise<{ code: string; kind: string }> }) {
  const { code, kind } = await params;
  const doc = await getCourseDocument(code, kind);
  if (!doc) notFound();
  const needsReveal = kind === 'quizzes' || kind === 'appendices';
  const sections = splitSections(doc.body);
  return (
    <div className="container">
      <p className="crumb">
        <Link href="/dashboard">Dashboard</Link> /{' '}
        <Link href={`/courses/${doc.course.slug}`}>{doc.course.code}</Link> / {doc.title}
      </p>
      <h1>{doc.course.code} — {doc.title}</h1>
      <article className="prose">
        {needsReveal
          ? sections.map((s, i) => {
              const hidden = s.heading !== null && HIDDEN.test(s.heading);
              const content = (
                <>
                  {s.heading && <h2>{s.heading}</h2>}
                  <Markdown>{s.body}</Markdown>
                </>
              );
              return hidden ? (
                <Reveal key={i} label={s.heading!.toLowerCase()}>
                  {content}
                </Reveal>
              ) : (
                <div key={i}>{content}</div>
              );
            })
          : <Markdown>{doc.body}</Markdown>}
      </article>
    </div>
  );
}

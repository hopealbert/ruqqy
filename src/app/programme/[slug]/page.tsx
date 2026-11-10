import { notFound } from 'next/navigation';
import { PROGRAMME_DOCS, getProgrammeDoc } from '@/lib/catalogue';
import Markdown from '@/components/Markdown';

export function generateStaticParams() {
  return Object.keys(PROGRAMME_DOCS).map((slug) => ({ slug }));
}

export default async function ProgrammePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const doc = getProgrammeDoc(slug);
  if (!doc) notFound();
  return (
    <div className="container">
      <h1>{doc.title}</h1>
      <article className="prose">
        <Markdown>{doc.body}</Markdown>
      </article>
    </div>
  );
}

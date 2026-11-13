import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { apiEnabled } from '@/lib/api/flags';
import { getProgrammeBoard } from '@/lib/api/content';
import { getProgramme } from '@/lib/api/catalogue';
import { getCurrentUser } from '@/lib/api/auth';
import { ApiError } from '@/lib/api/client';

export const dynamic = 'force-dynamic';

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  const programme = await getProgramme(slug);
  if (!programme) return {};
  return { title: `${programme.title} — Information Board` };
}

// Programme information board: enrolled learners or staff only. Access is
// decided by the content service from the token's enrolled[] claim — the
// frontend only maps the outcome: 401 (anonymous) → sign in, 403
// (signed-in, not enrolled) → the paywall state, 404 → unknown programme.
export default async function ProgrammeBoardPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  if (!apiEnabled('BOARDS')) notFound();
  const programme = await getProgramme(slug);
  if (!programme) notFound();

  let announcements;
  try {
    announcements = await getProgrammeBoard(slug);
  } catch (e) {
    if (e instanceof ApiError && e.forbidden) {
      // Anonymous callers get 403 from the service too (spec: "everyone
      // else gets 403, including anonymous callers") — send them to
      // sign-in; signed-in non-enrolled users get the paywall state.
      const me = await getCurrentUser();
      if (!me) redirect(`/signin?next=${encodeURIComponent(`/programme/${slug}/board`)}`);
      return (
        <div className="container">
          <p className="crumb"><Link href={`/programme/${slug}`}>{programme.title}</Link> / Information board</p>
          <h1>{programme.title} — Information Board</h1>
          <div className="notice paywall-box">
            <h2>This board is for enrolled students</h2>
            <p>
              Programme announcements open to enrolled students. Enrol in the programme and this
              board — and every module, session and document inside it — is yours.
            </p>
            <Link href={`/programme/${slug}`} className="btn btn-primary">See the programme</Link>
          </div>
        </div>
      );
    }
    throw e;
  }
  if (announcements === null) {
    redirect(`/signin?next=${encodeURIComponent(`/programme/${slug}/board`)}`);
  }

  return (
    <div className="container page">
      <div className="page-head">
        <p className="crumb">
          <Link href={`/programme/${slug}`}>{programme.title}</Link> / Information board
        </p>
        <h1>{programme.title} — Information Board</h1>
        <p>Announcements for {programme.title} students.</p>
      </div>
      {announcements.length === 0 ? (
        <p>No announcements yet — please check back soon.</p>
      ) : (
        <div className="faq-text">
          {announcements.map((a) => (
            <div key={a.id}>
              <h2>{a.title}</h2>
              <p>{a.body}</p>
              {a.published_at && (
                <p className="blog-meta">{new Date(a.published_at).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })}</p>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

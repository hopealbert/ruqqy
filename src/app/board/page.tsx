import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { apiEnabled } from '@/lib/api/flags';
import { listGeneralBoard } from '@/lib/api/content';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: 'Information Board',
  description: 'Announcements from Ruqqi Academy.',
};

// General (academy-wide) information board — public announcements, newest
// first. No old path exists: boards are new in Phase 6, so the flag-off
// state is a 404.
export default async function BoardPage() {
  if (!apiEnabled('BOARDS')) notFound();
  const announcements = await listGeneralBoard();
  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">Information board</p>
        <h1>Announcements</h1>
        <p>Academy-wide announcements from Ruqqi Academy.</p>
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

import type { Metadata } from 'next';
import Link from 'next/link';
import { getAllPosts, formatPostDate } from '@/lib/blog';
import { apiEnabled } from '@/lib/api/flags';
import { listBlogPosts } from '@/lib/api/content';
import { AdSlot, ADSENSE_SLOTS } from '@/components/GoogleAdsense';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: 'Blog',
  description:
    'Practical articles from Ruqqy across Engineering, Content Creation, Marketing and Business — the academy\u2019s guides, in the open.',
};

export default async function BlogIndexPage() {
  const posts = apiEnabled('BLOG')
    ? (await listBlogPosts()).map((p) => ({
        slug: p.slug,
        title: p.title,
        category: p.category,
        excerpt: p.excerpt,
        date: (p.published_at ?? p.created_at ?? '').slice(0, 10),
        readMinutes: p.read_minutes,
      }))
    : getAllPosts();
  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">The Ruqqy Blog</p>
        <h1>Guides and thinking from the academy</h1>
        <p>
          Practical articles from across the four schools — Engineering, Content Creation, Marketing
          and Business. New posts are published here as they are written.
        </p>
      </div>
      {posts.length === 0 ? (
        <p>No articles published yet — please check back soon.</p>
      ) : (
        <div className="grid grid-3">
          {posts.map((p) => (
            <article key={p.slug} className="blog-card">
              <span className="chip chip-muted">{p.category}</span>
              <h2 className="blog-card-title">
                <Link href={`/blog/${p.slug}`}>{p.title}</Link>
              </h2>
              <p className="blog-excerpt">{p.excerpt}</p>
              <p className="blog-meta">
                {formatPostDate(p.date)} · {p.readMinutes} min read
              </p>
            </article>
          ))}
        </div>
      )}
      {/* AdSense, blog pages only. Renders nothing while AdSense is
          disabled (advertising switched off, or no publisher ID configured). */}
      <AdSlot slot={ADSENSE_SLOTS.blogList} label="Advertisement" />
    </div>
  );
}

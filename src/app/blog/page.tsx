import type { Metadata } from 'next';
import Link from 'next/link';
import { getAllPosts, formatPostDate } from '@/lib/blog';

export const metadata: Metadata = {
  title: 'Blog',
  description:
    'Practical articles from Ruqqi Academy across Engineering, Content Creation, Marketing and Business — the academy\u2019s guides, in the open.',
};

export default function BlogIndexPage() {
  const posts = getAllPosts();
  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">The Ruqqi Blog</p>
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
    </div>
  );
}

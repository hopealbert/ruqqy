import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getAllPosts, getPostBySlug, formatPostDate } from '@/lib/blog';
import Markdown from '@/components/Markdown';

export function generateStaticParams() {
  return getAllPosts().map((p) => ({ slug: p.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  const post = getPostBySlug(slug);
  if (!post) return {};
  return { title: post.title, description: post.excerpt };
}

export default async function BlogPostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const post = getPostBySlug(slug);
  if (!post) notFound();
  return (
    <div className="container page">
      <p className="crumb">
        <Link href="/blog">Blog</Link> / {post.category}
      </p>
      <div className="prose">
        <p className="blog-meta article-meta">
          <span className="chip chip-muted">{post.category}</span> {formatPostDate(post.date)} ·{' '}
          {post.readMinutes} min read
        </p>
        <Markdown>{post.body}</Markdown>
      </div>
      <p className="read-all">
        <Link href="/blog">← All articles</Link> · <Link href="/#curriculum">Browse the curriculum →</Link>
      </p>
    </div>
  );
}

import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getAllPosts, getPostBySlug, formatPostDate } from '@/lib/blog';
import Markdown from '@/components/Markdown';
import { apiEnabled } from '@/lib/api/flags';
import { getBlogPost } from '@/lib/api/content';
import { getAdSenseConfig } from '@/lib/adsense';
import AdSlot from '@/components/AdSlot';

export const dynamic = 'force-dynamic';

export async function generateStaticParams() {
  // New path renders dynamically from the content service (no build-time
  // gateway in CI); the old path keeps its static params.
  if (apiEnabled('BLOG')) return [];
  return getAllPosts().map((p) => ({ slug: p.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  if (apiEnabled('BLOG')) {
    const post = await getBlogPost(slug);
    if (!post) return {};
    return { title: post.title, description: post.excerpt };
  }
  const post = getPostBySlug(slug);
  if (!post) return {};
  return { title: post.title, description: post.excerpt };
}

export default async function BlogPostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  // AdSense config from Go (platform service, server-side): the slot
  // IDs are real, validated ones — a missing or placeholder slot
  // never renders.
  const ads = await getAdSenseConfig();
  const adUnit =
    ads.enabled && ads.slotBlogPost !== '' ? (
      <AdSlot client={ads.publisherId} slot={ads.slotBlogPost} label="Advertisement" />
    ) : null;
  if (apiEnabled('BLOG')) {
    const post = await getBlogPost(slug);
    if (!post) notFound();
    const date = (post.published_at ?? post.created_at ?? '').slice(0, 10);
    return (
      <div className="container page">
        <p className="crumb">
          <Link href="/blog">Blog</Link> / {post.category}
        </p>
        <div className="prose">
          <p className="blog-meta article-meta">
            <span className="chip chip-muted">{post.category}</span> {formatPostDate(date)} ·{' '}
            {post.read_minutes} min read
          </p>
          <Markdown>{post.body}</Markdown>
        </div>
        {/* AdSense, blog pages only. Renders nothing while advertising is
            off (flag off, no publisher ID, or no real slot ID configured). */}
        {adUnit}
        <p className="read-all">
          <Link href="/blog">← All articles</Link> · <Link href="/#curriculum">Browse the curriculum →</Link>
        </p>
      </div>
    );
  }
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
      {/* AdSense, blog pages only. Renders nothing while advertising is
          off (flag off, no publisher ID, or no real slot ID configured). */}
      {adUnit}
      <p className="read-all">
        <Link href="/blog">← All articles</Link> · <Link href="/#curriculum">Browse the curriculum →</Link>
      </p>
    </div>
  );
}


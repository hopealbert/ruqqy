import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import SitePageBlocks from '@/components/SitePageBlocks';
import { apiEnabled } from '@/lib/api/flags';
import { getSitePage } from '@/lib/api/content';
import { FALLBACK_BLOCKS } from '@/lib/api/fallback-pages';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = { title: 'About' };

export default async function AboutPage() {
  if (apiEnabled('PAGES')) {
    const page = await getSitePage('about');
    if (!page) notFound();
    return <SitePageBlocks title={page.title} blocks={page.blocks} />;
  }
  const fallback = FALLBACK_BLOCKS.about;
  return <SitePageBlocks title={fallback.title} blocks={fallback.blocks} />;
}

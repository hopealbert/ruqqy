import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import SitePageBlocks from '@/components/SitePageBlocks';
import { apiEnabled } from '@/lib/api/flags';
import { getSitePage } from '@/lib/api/content';
import { FALLBACK_BLOCKS } from '@/lib/api/fallback-pages';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = { title: 'Why Ruqqy' };

export default async function WhyRuqqyPage() {
  if (apiEnabled('PAGES')) {
    const page = await getSitePage('why-ruqqy');
    if (!page) notFound();
    return <SitePageBlocks title={page.title} blocks={page.blocks} />;
  }
  const fallback = FALLBACK_BLOCKS['why-ruqqy'];
  return <SitePageBlocks title={fallback.title} blocks={fallback.blocks} />;
}

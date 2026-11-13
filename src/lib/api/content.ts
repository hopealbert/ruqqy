// Content reads through the gateway (docs/api/content.yaml): blog,
// marketing pages, information boards, waitlist.
import { gatewayFetch } from './client';
import type { Announcement, BlogPost, SitePage, WaitlistSignup } from './types';

export async function listBlogPosts(): Promise<BlogPost[]> {
  const { data } = await gatewayFetch<BlogPost[]>('/api/v1/content/blog?limit=100');
  return data ?? [];
}

export async function getBlogPost(slug: string): Promise<BlogPost | null> {
  try {
    const { data } = await gatewayFetch<BlogPost>(`/api/v1/content/blog/${encodeURIComponent(slug)}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

export async function getSitePage(slug: string): Promise<SitePage | null> {
  try {
    const { data } = await gatewayFetch<SitePage>(`/api/v1/content/pages/${encodeURIComponent(slug)}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

export async function listGeneralBoard(): Promise<Announcement[]> {
  const { data } = await gatewayFetch<Announcement[]>('/api/v1/content/boards?limit=100');
  return data ?? [];
}

/** Programme board (enrolled learners or staff). Returns null on 401
 *  (anonymous) so the caller can redirect to sign-in; throws ApiError
 *  403 for a signed-in user without access. */
export async function getProgrammeBoard(slug: string): Promise<Announcement[] | null> {
  try {
    const { data } = await gatewayFetch<Announcement[]>(`/api/v1/content/boards/${encodeURIComponent(slug)}?limit=100`);
    return data ?? [];
  } catch (e) {
    if ((e as { status?: number })?.status === 401) return null;
    throw e;
  }
}

export async function joinWaitlist(email: string, programme: string): Promise<WaitlistSignup> {
  const { data } = await gatewayFetch<WaitlistSignup>('/api/v1/content/waitlist', {
    method: 'POST',
    body: { email, programme },
  });
  return data;
}

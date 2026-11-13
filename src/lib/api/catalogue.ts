// Catalogue reads through the gateway (docs/api/catalogue.yaml).
// Public reads need no token; the lesson list is authenticated-only and
// is only attempted when a token is present.
import { gatewayFetch } from './client';
import type { Course, Lesson, LessonRef, Pathway, Programme, ProgrammeDetail, SearchResults } from './types';

export async function listProgrammes(): Promise<Programme[]> {
  const { data } = await gatewayFetch<Programme[]>('/api/v1/catalogue/programmes?limit=100');
  return data ?? [];
}

export async function getProgramme(slug: string): Promise<ProgrammeDetail | null> {
  try {
    const { data } = await gatewayFetch<ProgrammeDetail>(`/api/v1/catalogue/programmes/${encodeURIComponent(slug)}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

export async function getPreviewLesson(slug: string, n: number): Promise<Lesson | null> {
  try {
    const { data } = await gatewayFetch<Lesson>(`/api/v1/catalogue/programmes/${encodeURIComponent(slug)}/preview/${n}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

/** All lessons of a programme, metadata only. Authenticated-only: returns
 *  null when there is no usable token (anonymous callers get 401). */
export async function listProgrammeLessons(slug: string): Promise<LessonRef[] | null> {
  try {
    const { data } = await gatewayFetch<LessonRef[]>(`/api/v1/catalogue/programmes/${encodeURIComponent(slug)}/lessons`);
    return data ?? [];
  } catch (e) {
    if ((e as { status?: number })?.status === 401) return null;
    throw e;
  }
}

export async function searchCatalogue(q: string): Promise<SearchResults> {
  const { data } = await gatewayFetch<SearchResults>(`/api/v1/catalogue/search?q=${encodeURIComponent(q)}`);
  return data;
}

export async function getCourseById(id: string): Promise<Course | null> {
  try {
    const { data } = await gatewayFetch<Course>(`/api/v1/catalogue/courses/by-id/${encodeURIComponent(id)}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

export async function listPathways(): Promise<Pathway[]> {
  const { data } = await gatewayFetch<Pathway[]>('/api/v1/catalogue/pathways?limit=100');
  return data ?? [];
}

export async function getPathway(slug: string): Promise<Pathway | null> {
  try {
    const { data } = await gatewayFetch<Pathway>(`/api/v1/catalogue/pathways/${encodeURIComponent(slug)}`);
    return data;
  } catch (e) {
    if ((e as { notFound?: boolean })?.notFound) return null;
    throw e;
  }
}

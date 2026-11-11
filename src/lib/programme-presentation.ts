// Presentation facts for programme marketing pages that are not (yet) part of
// the catalogue schema: the catalogue category a programme sits in, its
// one-line outcome promise, and its guided pathway length in weeks. Keyed by
// programme slug; unknown programmes fall back to their own description.

const CATEGORY: Record<string, string> = {
  'go-backend-development': 'Engineering',
};

const PROMISE: Record<string, string> = {
  'go-backend-development': 'Become a production-ready Go backend developer in 6 months.',
};

const WEEKS: Record<string, number> = {
  'go-backend-development': 26,
};

export function categoryFor(slug: string): string | null {
  return CATEGORY[slug] ?? null;
}

export function promiseFor(slug: string, description: string): string {
  return PROMISE[slug] ?? description;
}

export function weeksFor(slug: string): number | null {
  return WEEKS[slug] ?? null;
}

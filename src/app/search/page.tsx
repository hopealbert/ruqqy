import type { Metadata } from 'next';
import Link from 'next/link';
import { prisma } from '@/lib/prisma';
import { getAllPosts } from '@/lib/blog';
import { PATHWAYS, pathwayTitle } from '@/lib/pathways';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = { title: 'Search' };

// Title search across the whole academy: programmes, modules, lessons,
// pathway pages and blog articles. Server-side `contains` queries on
// titles only — deliberately simple, and fast enough at this catalogue
// size. Links point at the real routes; gated content keeps its gating.

interface Result {
  key: string;
  type: string;
  title: string;
  sub?: string;
  href: string;
}

const MAX_LESSONS = 25;

export default async function SearchPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>;
}) {
  const { q } = await searchParams;
  const query = (q || '').trim();

  let groups: { label: string; results: Result[] }[] = [];
  if (query.length >= 2) {
    const contains = { contains: query, mode: 'insensitive' as const };
    const [programmes, courses, lessons] = await Promise.all([
      prisma.programme.findMany({
        where: { published: true, title: contains },
        select: { slug: true, title: true },
        orderBy: { ordering: 'asc' },
      }),
      prisma.course.findMany({
        where: { published: true, title: contains },
        select: { slug: true, code: true, title: true, programme: { select: { title: true } } },
        orderBy: { ordering: 'asc' },
      }),
      prisma.lesson.findMany({
        where: { published: true, title: contains, course: { published: true } },
        select: {
          number: true,
          title: true,
          course: { select: { slug: true, code: true, title: true } },
        },
        orderBy: [{ course: { ordering: 'asc' } }, { number: 'asc' }],
        take: MAX_LESSONS,
      }),
    ]);

    const ql = query.toLowerCase();
    const pathwayResults: Result[] = PATHWAYS.filter(
      (p) => p.name.toLowerCase().includes(ql) || p.school.toLowerCase().includes(ql),
    ).map((p) => ({
      key: `pathway-${p.slug}`,
      type: 'Pathway',
      title: pathwayTitle(p),
      sub: p.school,
      href: `/pathways/${p.slug}`,
    }));
    const blogResults: Result[] = getAllPosts()
      .filter(
        (p) =>
          p.title.toLowerCase().includes(ql) ||
          p.excerpt.toLowerCase().includes(ql) ||
          p.category.toLowerCase().includes(ql),
      )
      .map((p) => ({
        key: `blog-${p.slug}`,
        type: 'Article',
        title: p.title,
        sub: p.category,
        href: `/blog/${p.slug}`,
      }));

    groups = [
      {
        label: 'Programmes',
        results: programmes.map((p) => ({
          key: `prog-${p.slug}`,
          type: 'Programme',
          title: p.title,
          href: `/programme/${p.slug}`,
        })),
      },
      {
        label: 'Modules',
        results: courses.map((c) => ({
          key: `course-${c.slug}`,
          type: 'Module',
          title: c.title,
          sub: `${c.code} · ${c.programme.title}`,
          href: `/courses/${c.slug}`,
        })),
      },
      {
        label: 'Lessons',
        results: lessons.map((l) => ({
          key: `lesson-${l.course.slug}-${l.number}`,
          type: 'Lesson',
          title: l.title,
          sub: `${l.course.code} · ${l.course.title} · Session ${l.number}`,
          href: `/courses/${l.course.slug}/sessions/${l.number}`,
        })),
      },
      { label: 'Pathways', results: pathwayResults },
      { label: 'Articles', results: blogResults },
    ].filter((g) => g.results.length > 0);
  }

  const total = groups.reduce((n, g) => n + g.results.length, 0);

  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">Search</p>
        <h1>Search the academy</h1>
      </div>

      <form className="search-page-form" action="/search" method="get" role="search">
        <label className="sr-only" htmlFor="search-q">
          Search programmes, lessons and topics
        </label>
        <input id="search-q" type="search" name="q" defaultValue={query} placeholder="Search programmes, lessons, topics…" autoComplete="off" />
        <button type="submit" className="btn btn-primary">Search</button>
      </form>

      {query.length < 2 ? (
        <div className="notice">
          <p>
            <strong>Type at least two characters to search.</strong> You can search programme and
            module names, lesson titles, pathways and blog articles. Or start from the{' '}
            <Link href="/#curriculum">curriculum</Link> or the <Link href="/blog">blog</Link>.
          </p>
        </div>
      ) : total === 0 ? (
        <div className="notice">
          <p>
            <strong>Nothing matched &ldquo;{query}&rdquo;.</strong> Try a shorter or more general
            term — for example &ldquo;Go&rdquo;, &ldquo;API&rdquo; or &ldquo;video&rdquo; — or browse
            the <Link href="/#curriculum">curriculum</Link> and the <Link href="/blog">blog</Link>.
          </p>
        </div>
      ) : (
        <>
          <p className="form-note">
            {total} result{total === 1 ? '' : 's'} for &ldquo;{query}&rdquo;
          </p>
          {groups.map((g) => (
            <section key={g.label} className="search-group">
              <h2>{g.label}</h2>
              <ul className="curr-rows">
                {g.results.map((r) => (
                  <li key={r.key}>
                    <Link href={r.href} className="curr-row">
                      <span className="result-type">{r.type}</span>
                      <span className="curr-title">
                        {r.title}
                        {r.sub && <span className="cell-sub">{r.sub}</span>}
                      </span>
                      <span className="chev" aria-hidden="true">›</span>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </>
      )}
    </div>
  );
}

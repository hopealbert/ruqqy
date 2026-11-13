import type { Metadata } from 'next';
import Link from 'next/link';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { PATHWAYS, SCHOOL_ORDER, pathwayTitle, type Pathway } from '@/lib/pathways';
import { apiEnabled } from '@/lib/api/flags';
import { listProgrammes } from '@/lib/api/catalogue';
import { listPathways } from '@/lib/api/catalogue';
import {
  SCHOOL_ORDER as API_SCHOOL_ORDER,
  pathwayMark as apiPathwayMark,
  schoolLabel as apiSchoolLabel,
} from '@/lib/api/mapping';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: 'Programmes',
  description:
    'Every programme and certification at Ruqqi Academy, across Engineering, Content Creation, Marketing and Business.',
};

const SCHOOLS = ['Engineering', 'Content Creation', 'Marketing', 'Business'] as const;

function CurriculumRow({ mark, title, href }: { mark: string; title: string; href: string }) {
  return (
    <li>
      <Link href={href} className="curr-row">
        <span className="curr-mark" aria-hidden="true">{mark}</span>
        <span className="curr-title">{title}</span>
        <span className="chev" aria-hidden="true">›</span>
      </Link>
    </li>
  );
}

export default async function ProgrammesPage({
  searchParams,
}: {
  searchParams: Promise<{ school?: string }>;
}) {
  const { school: schoolParam } = await searchParams;
  const filter = SCHOOLS.includes(schoolParam as (typeof SCHOOLS)[number])
    ? (schoolParam as (typeof SCHOOLS)[number])
    : null;

  let programmes: { slug: string; title: string }[];
  let pathways: Pathway[];
  let schoolOrder: readonly string[];

  if (apiEnabled('PROGRAMMES')) {
    const [apiProgrammes, apiPathways] = await Promise.all([listProgrammes(), listPathways()]);
    programmes = apiProgrammes.map((p) => ({ slug: p.slug, title: p.title }));
    pathways = apiPathways.map((p) => ({
      slug: p.slug,
      name: p.title,
      school: apiSchoolLabel(p.school),
      mark: apiPathwayMark(p),
      certification: p.school !== 'Career',
      overview: p.overview,
      outcomes: p.outcomes,
    }));
    schoolOrder = API_SCHOOL_ORDER;
  } else {
    const oldProgrammes = await getPublishedProgrammes();
    programmes = oldProgrammes.map((p) => ({ slug: p.slug, title: p.title }));
    pathways = PATHWAYS;
    schoolOrder = SCHOOL_ORDER;
  }

  const visibleSchools = filter ? [filter] : [...schoolOrder];

  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">Programmes</p>
        <h1>All programmes</h1>
        <p>
          Structured, project-based programmes in Engineering, Content Creation, Marketing and
          Business — learn in your browser, and graduate with real work and a verifiable
          certificate.
        </p>
      </div>

      <p className="form-note" role="navigation" aria-label="Filter by school">
        <Link href="/programmes" aria-current={!filter ? 'page' : undefined}>All schools</Link>
        {' · '}
        {SCHOOLS.map((s, i) => (
          <span key={s}>
            {i > 0 && ' · '}
            <Link href={`/programmes?school=${encodeURIComponent(s)}`} aria-current={filter === s ? 'page' : undefined}>
              {s}
            </Link>
          </span>
        ))}
      </p>

      {visibleSchools.map((school) => {
        const schoolProgrammes = school === 'Engineering' ? programmes : [];
        const schoolPathways = pathways.filter((p) => p.school === school);
        if (schoolProgrammes.length === 0 && schoolPathways.length === 0) return null;
        return (
          <div key={school} className="curr-group">
            <h3>{school}</h3>
            <ul className="curr-rows">
              {schoolProgrammes.map((p) => (
                <CurriculumRow key={p.slug} mark="Go" title={`${p.title} Certification`} href={`/programme/${p.slug}`} />
              ))}
              {schoolPathways.map((p) => (
                <CurriculumRow key={p.slug} mark={p.mark} title={pathwayTitle(p)} href={`/pathways/${p.slug}`} />
              ))}
            </ul>
          </div>
        );
      })}

      {!filter && (
        <div className="curr-group">
          <h3>Prepare for the job search:</h3>
          <ul className="curr-rows">
            {pathways
              .filter((p) => p.school === 'Job search')
              .map((p) => (
                <CurriculumRow key={p.slug} mark={p.mark} title={p.name} href={`/pathways/${p.slug}`} />
              ))}
          </ul>
        </div>
      )}
    </div>
  );
}

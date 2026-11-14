import type { Metadata } from 'next';
import Link from 'next/link';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { PATHWAYS, SCHOOL_ORDER } from '@/lib/pathways';
import { PASS_MARK } from '@/lib/site';
import { apiEnabled } from '@/lib/api/flags';
import { listProgrammes, listPathways, getProgramme } from '@/lib/api/catalogue';
import {
  SCHOOL_ORDER as API_SCHOOL_ORDER,
  pathwayMark as apiPathwayMark,
  schoolLabel as apiSchoolLabel,
} from '@/lib/api/mapping';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: 'Curriculum',
  description:
    'How the Ruqqy curriculum works: pathway structure, grading, the capstone, and the full certification list.',
};

// NOTE (spec gap): the content service has no "curriculum" site page
// (GET /pages/curriculum is 404; the spec's page enum is faq, why-ruqqi,
// about, contact). This page is therefore composed from catalogue data —
// programmes, pathways and the capstone summary — plus the grading
// constants the site already publishes.
export default async function CurriculumPage() {
  let programmes: { slug: string; title: string; moduleCount: number; sessionCount: number; capstoneTitle: string | null }[];
  let pathways: { slug: string; name: string; school: string; mark: string; certification: boolean }[];
  let schoolOrder: readonly string[];

  if (apiEnabled('PAGES')) {
    const [apiProgrammes, apiPathways] = await Promise.all([listProgrammes(), listPathways()]);
    const details = await Promise.all(apiProgrammes.map((p) => getProgramme(p.slug)));
    programmes = apiProgrammes.map((p, i) => ({
      slug: p.slug,
      title: p.title,
      moduleCount: p.module_count ?? details[i]?.modules.length ?? 0,
      sessionCount: p.session_count ?? 0,
      capstoneTitle: details[i]?.capstone?.title ?? null,
    }));
    pathways = apiPathways.map((p) => ({
      slug: p.slug,
      name: p.title,
      school: apiSchoolLabel(p.school),
      mark: apiPathwayMark(p),
      certification: p.school !== 'Career',
    }));
    schoolOrder = API_SCHOOL_ORDER;
  } else {
    const oldProgrammes = await getPublishedProgrammes();
    programmes = oldProgrammes.map((p) => ({
      slug: p.slug,
      title: p.title,
      moduleCount: p.courses.length,
      sessionCount: p.courses.reduce((m, c) => m + c.lessons.length, 0),
      capstoneTitle: p.courses[p.courses.length - 1]?.title ?? null,
    }));
    pathways = PATHWAYS.map((p) => ({ slug: p.slug, name: p.name, school: p.school, mark: p.mark, certification: p.certification }));
    schoolOrder = SCHOOL_ORDER;
  }

  const jobSearch = pathways.filter((p) => p.school === 'Job search');

  return (
    <div className="container page">
      <div className="page-head">
        <p className="eyebrow">Curriculum</p>
        <h1>How the curriculum works</h1>
        <p>
          Every Ruqqy programme is a guided path: sessions you work through in order, graded
          projects and exams along the way, and a production capstone at the end. Pass the
          programme at {PASS_MARK}% or above — and the capstone at 75% — and the certificate is
          issued to your account.
        </p>
      </div>

      <section aria-labelledby="programmes-heading">
        <h2 id="programmes-heading">Open programmes</h2>
        {programmes.map((p) => (
          <div key={p.slug} className="curr-group">
            <h3>
              <Link href={`/programme/${p.slug}`}>{p.title}</Link>
            </h3>
            <p className="form-note">
              {p.moduleCount} modules · {p.sessionCount} guided sessions
              {p.capstoneTitle ? ` · Capstone: ${p.capstoneTitle}` : ''}
            </p>
          </div>
        ))}
      </section>

      <section aria-labelledby="certifications-heading">
        <h2 id="certifications-heading">The full certification list</h2>
        {schoolOrder.map((school) => (
          <div key={school} className="curr-group">
            <h3>{school}</h3>
            <ul className="curr-rows">
              {pathways
                .filter((p) => p.school === school)
                .map((p) => (
                  <li key={p.slug}>
                    <Link href={`/pathways/${p.slug}`} className="curr-row">
                      <span className="curr-mark" aria-hidden="true">{p.mark}</span>
                      <span className="curr-title">{p.certification ? `${p.name} Certification` : p.name}</span>
                      <span className="chev" aria-hidden="true">›</span>
                    </Link>
                  </li>
                ))}
            </ul>
          </div>
        ))}
        <div className="curr-group">
          <h3>Prepare for the job search:</h3>
          <ul className="curr-rows">
            {jobSearch.map((p) => (
              <li key={p.slug}>
                <Link href={`/pathways/${p.slug}`} className="curr-row">
                  <span className="curr-mark" aria-hidden="true">{p.mark}</span>
                  <span className="curr-title">{p.name}</span>
                  <span className="chev" aria-hidden="true">›</span>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <p className="read-all">
        <Link href="/programmes">Browse all programmes →</Link>
      </p>
    </div>
  );
}


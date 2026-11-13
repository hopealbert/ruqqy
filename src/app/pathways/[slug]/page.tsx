import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { PATHWAYS, getPathway, pathwayTitle } from '@/lib/pathways';
import WaitlistForm from '@/components/WaitlistForm';
import { apiEnabled } from '@/lib/api/flags';
import { getPathway as apiGetPathway } from '@/lib/api/catalogue';
import { pathwayTitle as apiPathwayTitle, schoolLabel } from '@/lib/api/mapping';

export const dynamic = 'force-dynamic';

export async function generateStaticParams() {
  // New path renders dynamically from the catalogue service (no build-time
  // gateway in CI); the old path keeps its static params.
  if (apiEnabled('PATHWAYS')) return [];
  return PATHWAYS.map((p) => ({ slug: p.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  if (apiEnabled('PATHWAYS')) {
    const pathway = await apiGetPathway(slug);
    if (!pathway) return {};
    return { title: apiPathwayTitle(pathway), description: pathway.overview };
  }
  const pathway = getPathway(slug);
  if (!pathway) return {};
  return { title: pathwayTitle(pathway), description: pathway.overview };
}

// Pathway interest page: an honest, forward-looking overview of a
// certification that is not open yet, with a register-your-interest form
// (the existing /api/waitlist, programme = pathway slug). No invented
// module counts, prices, dates or graduate claims — the interest list
// decides what the academy builds next.
export default async function PathwayPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;

  if (apiEnabled('PATHWAYS')) {
    const pathway = await apiGetPathway(slug);
    if (!pathway) notFound();
    const title = apiPathwayTitle(pathway);
    const school = schoolLabel(pathway.school);
    const certification = pathway.school !== 'Career';
    return (
      <div className="container">
        <div className="pg-head">
          <p className="crumb">
            <Link href="/">Home</Link> / <Link href="/#curriculum">Curriculum</Link> / {title}
          </p>
          <div className="pg-badges">
            <span className="chip">{school}</span>
            <span className="badge-soft">Registering interest</span>
          </div>
          <h1>{title}</h1>
          <p className="pg-promise">{pathway.overview}</p>
        </div>

        <section aria-labelledby="outcomes-heading" className="pathway-section">
          <h2 id="outcomes-heading">What you will be able to do</h2>
          <ul className="learn-grid">
            {pathway.outcomes.map((o) => (
              <li key={o}>{o}</li>
            ))}
          </ul>
        </section>

        <section aria-labelledby="interest-heading" className="pathway-interest">
          <h2 id="interest-heading">Register your interest</h2>
          <p>
            This {certification ? 'certification' : 'pathway'} is in preparation. Join the
            interest list and we will email you as soon as enrolment opens — the list also decides
            which pathways the academy builds first.
          </p>
          <WaitlistForm programme={pathway.slug} title={title} />
        </section>

        <p className="read-all">
          <Link href="/#curriculum">← Back to the curriculum</Link>
        </p>
      </div>
    );
  }

  const pathway = getPathway(slug);
  if (!pathway) notFound();
  const title = pathwayTitle(pathway);

  return (
    <div className="container">
      <div className="pg-head">
        <p className="crumb">
          <Link href="/">Home</Link> / <Link href="/#curriculum">Curriculum</Link> / {title}
        </p>
        <div className="pg-badges">
          <span className="chip">{pathway.school}</span>
          <span className="badge-soft">Registering interest</span>
        </div>
        <h1>{title}</h1>
        <p className="pg-promise">{pathway.overview}</p>
      </div>

      <section aria-labelledby="outcomes-heading" className="pathway-section">
        <h2 id="outcomes-heading">What you will be able to do</h2>
        <ul className="learn-grid">
          {pathway.outcomes.map((o) => (
            <li key={o}>{o}</li>
          ))}
        </ul>
      </section>

      <section aria-labelledby="interest-heading" className="pathway-interest">
        <h2 id="interest-heading">Register your interest</h2>
        <p>
          This {pathway.certification ? 'certification' : 'pathway'} is in preparation. Join the
          interest list and we will email you as soon as enrolment opens — the list also decides
          which pathways the academy builds first.
        </p>
        <WaitlistForm programme={pathway.slug} title={title} />
      </section>

      <p className="read-all">
        <Link href="/#curriculum">← Back to the curriculum</Link>
      </p>
    </div>
  );
}


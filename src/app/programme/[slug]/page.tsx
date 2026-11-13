import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { auth } from '@/auth';
import { getProgrammeDoc, getProgrammeBySlug } from '@/lib/catalogue';
import { getCurrency, userEnrolledInProgramme } from '@/lib/payments';
import { categoryFor, promiseFor, weeksFor } from '@/lib/programme-presentation';
import { PASS_MARK } from '@/lib/site';
import Markdown from '@/components/Markdown';
import { apiEnabled } from '@/lib/api/flags';
import { getPreviewLesson, getProgramme, listProgrammeLessons } from '@/lib/api/catalogue';
import { getPricing } from '@/lib/api/commerce';
import { getCurrentUser } from '@/lib/api/auth';
import type { LessonRef, ProgrammeDetail } from '@/lib/api/types';

export const dynamic = 'force-dynamic';

const LEARN_BULLETS: string[] = [
  'Write idiomatic Go: clear, tested, production-grade code — not just code that compiles',
  'Build HTTP services with Gin, from routing and middleware to graceful shutdown',
  'Model data properly with PostgreSQL and cache with Redis',
  'Secure APIs with authentication, authorisation and sound security defaults',
  'Use Go concurrency patterns — goroutines, channels, workers — without race conditions',
  'Test and debug systematically, and keep code quality high with the standard toolchain',
  'Design backend architecture: clean boundaries, messaging and distributed-systems basics',
  'Ship and run Go services: Docker, CI/CD, structured logging, metrics and tracing',
];

const SKILLS: string[] = [
  'Go', 'Gin', 'REST APIs', 'PostgreSQL', 'Redis', 'gRPC', 'Docker', 'Testing', 'CI/CD', 'System Design',
];

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  const doc = getProgrammeDoc(slug);
  if (doc) return { title: doc.title };
  if (apiEnabled('PROGRAMME')) {
    const programme = await getProgramme(slug);
    if (programme) return { title: programme.title, description: promiseFor(slug, programme.description) };
    return {};
  }
  const programme = await getProgrammeBySlug(slug);
  if (programme) return { title: programme.title, description: promiseFor(slug, programme.description) };
  return {};
}

// Member-document gate, either session source: the BFF identity token
// (API_AUTH) or the Auth.js session (rollback). The document bodies are
// still the local files — the catalogue document endpoint needs a
// programme slug, which this route does not carry (spec gap, see report).
async function docAccessAllowed(): Promise<{ allowed: boolean; signedIn: boolean }> {
  if (apiEnabled('AUTH')) {
    const me = await getCurrentUser();
    if (me) return { allowed: me.role === 'ADMIN' || me.access === true || me.enrolled_programme_slugs.length > 0, signedIn: true };
  }
  const session = await auth();
  const user = session?.user;
  if (!user) return { allowed: false, signedIn: false };
  return { allowed: user.role === 'ADMIN' || user.access === true || (user.enrolled ?? []).length > 0, signedIn: true };
}

function Paywall({ docTitle }: { docTitle: string }) {
  return (
    <div className="container">
      <p className="crumb"><Link href="/">Home</Link> / Programme materials</p>
      <h1>{docTitle}</h1>
      <div className="notice paywall-box">
        <h2>This document is part of the programme materials</h2>
        <p>
          Programme documents open to enrolled students. Enrol in a programme and this page —
          and every module, session and document inside it — is yours.
        </p>
        <Link href="/#curriculum" className="btn btn-primary">See the programmes</Link>
      </div>
    </div>
  );
}

export default async function ProgrammePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;

  // Member documents (Master Plan, Study Calendar, …) share this route. They
  // stay gated: the middleware no longer protects /programme (the sales page
  // below is public), so the check happens here.
  const doc = getProgrammeDoc(slug);
  if (doc) {
    const { allowed, signedIn } = await docAccessAllowed();
    if (!allowed) {
      if (!signedIn) {
        const param = apiEnabled('AUTH') ? 'next' : 'callbackUrl';
        redirect(`/signin?${param}=${encodeURIComponent(`/programme/${slug}`)}`);
      }
      return <Paywall docTitle={doc.title} />;
    }
    return (
      <div className="container">
        <h1>{doc.title}</h1>
        <article className="prose">
          <Markdown>{doc.body}</Markdown>
        </article>
      </div>
    );
  }

  if (apiEnabled('PROGRAMME')) return <ApiProgrammePage slug={slug} />;
  return <OldProgrammePage slug={slug} />;
}

// --- New path: catalogue + commerce + identity (API_PROGRAMME) -------------
async function ApiProgrammePage({ slug }: { slug: string }) {
  const programme: ProgrammeDetail | null = await getProgramme(slug);
  if (!programme) notFound();

  const me = await getCurrentUser();
  const pricing = await getPricing(slug);
  const currency = pricing?.currency ?? 'USD';
  const enrolled = !!me && (me.role === 'ADMIN' || me.access === true || me.enrolled_programme_slugs.includes(slug));

  const modules = programme.modules;
  const totalLessons = programme.session_count ?? modules.reduce((m, c) => m + (c.lesson_count ?? 0), 0);
  const price = Number(programme.price);
  const free = price === 0;
  const fmtPrice = (n: number) => new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);
  const category = categoryFor(slug);
  const weeks = weeksFor(slug);
  const firstModule = modules[0];

  // First-module session list. SPEC GAP: no public endpoint lists a
  // programme's lesson titles — GET /programmes/{slug}/lessons is
  // authenticated-only, and the preview endpoints serve sessions 1–2.
  // Signed-in callers get the full list from the API; anonymous visitors
  // see the two preview sessions with real titles plus the remaining
  // count, not invented titles.
  let firstModuleLessons: { number: number; title: string }[] | null = null;
  let firstModuleRemaining = 0;
  if (firstModule) {
    const refs: LessonRef[] | null = await listProgrammeLessons(slug);
    if (refs) {
      firstModuleLessons = refs
        .filter((l) => l.course_id === firstModule.id)
        .map((l) => ({ number: l.number, title: l.title }));
    } else {
      const previews = await Promise.all([getPreviewLesson(slug, 1), getPreviewLesson(slug, 2)]);
      firstModuleLessons = previews
        .filter((l): l is NonNullable<typeof l> => l !== null)
        .map((l) => ({ number: l.number, title: l.title }));
      firstModuleRemaining = (firstModule.lesson_count ?? 0) - firstModuleLessons.length;
    }
  }

  const includes: string[] = [
    `${totalLessons} guided sessions`,
    `${modules.length} modules with full materials`,
    'Graded projects & exams',
    'Production capstone with final review',
    'Verifiable certificate',
    'Learn entirely in your browser',
  ];

  return (
    <div className="container">
      <div className="pg-head">
        <p className="crumb">
          <Link href="/#curriculum">Programmes</Link>
          {category && <> / {category}</>} / {programme.title}
        </p>
        <div className="pg-badges">
          <span className="chip">Flagship Programme</span>
          <span className="badge-soft">Certificate on completion</span>
        </div>
        <h1>{programme.title}</h1>
        <p className="pg-promise">{promiseFor(slug, programme.description)}</p>
        <div className="pg-facts">
          <div>
            <strong>{modules.length}</strong>
            <span>modules</span>
          </div>
          <div>
            <strong>{totalLessons}</strong>
            <span>guided sessions</span>
          </div>
          {weeks && (
            <div>
              <strong>{weeks} weeks</strong>
              <span>at ~4 hours a day</span>
            </div>
          )}
          <div>
            <strong>Certificate</strong>
            <span>on completion</span>
          </div>
        </div>
      </div>

      <div className="pg-layout">
        <div className="pg-main">
          <section aria-labelledby="learn-heading">
            <h2 id="learn-heading">What you&rsquo;ll learn</h2>
            <ul className="learn-grid">
              {LEARN_BULLETS.map((b) => (
                <li key={b}>{b}</li>
              ))}
            </ul>
          </section>

          <section aria-labelledby="skills-heading">
            <h2 id="skills-heading">Skills you&rsquo;ll gain</h2>
            <div className="skill-chips">
              {SKILLS.map((s) => (
                <span key={s} className="skill-chip">{s}</span>
              ))}
            </div>
          </section>

          <section aria-labelledby="curriculum-heading">
            <h2 id="curriculum-heading">Curriculum</h2>
            <p className="form-note">
              {modules.length} modules · {totalLessons} sessions. The first two sessions of the
              first module are free previews — no account needed.
            </p>
            {modules.map((c, i) => (
              <details key={c.id} className="module-acc" open={i === 0}>
                <summary>
                  <span className="mcode">{c.code}</span>
                  <span className="mtitle">{c.title}</span>
                  <span className="mcount">{c.lesson_count ?? 0} sessions</span>
                </summary>
                {i === 0 && firstModuleLessons && (
                  <div className="acc-body">
                    {firstModuleLessons.map((l) => (
                      <div key={l.number} className="acc-session">
                        <span className="session-no">{l.number}</span>
                        <span className="session-title">{l.title}</span>
                        {l.number <= 2 && (
                          <Link href={`/programme/${slug}/preview/${l.number}`} className="preview-link">
                            Free preview
                          </Link>
                        )}
                      </div>
                    ))}
                    {firstModuleRemaining > 0 && (
                      <p className="form-note">
                        {firstModuleRemaining} more sessions in this module — the full list opens after enrolment.
                      </p>
                    )}
                  </div>
                )}
              </details>
            ))}
          </section>

          <section aria-labelledby="capstone-heading">
            <h2 id="capstone-heading">The capstone</h2>
            <p>
              The programme ends the way real backend work feels: you design and build a
              production-grade <strong>e-commerce order system</strong> — PostgreSQL data model,
              Redis caching, authentication, a message queue, gRPC services, Docker, CI/CD and full
              observability — milestone by milestone across the second semester.
            </p>
            <p>
              In the final week you defend it against a production-readiness checklist. Graduation
              requires every module passed at the {PASS_MARK}% mark and the capstone defended at
              75% or better — the standard your certificate stands for.
            </p>
            {firstModule && (
              <p>
                <Link href={`/programme/${slug}/preview/1`} className="btn btn-outline-ink">
                  Try the first session free
                </Link>
              </p>
            )}
          </section>
        </div>

        <aside className="enrol-card" aria-label="Enrolment">
          <p className="enrol-price">{free ? 'Free' : fmtPrice(price)}</p>
          <p className="enrol-sub">
            {free ? 'Enrolment is open — one enrolment opens every module.' : 'One enrolment opens every module in this programme.'}
          </p>
          {enrolled ? (
            <Link href="/dashboard" className="btn btn-primary btn-lg btn-block">
              Continue learning
            </Link>
          ) : (
            <Link href={`/checkout/${slug}`} className="btn btn-primary btn-lg btn-block">
              Enrol now
            </Link>
          )}
          <h3>This programme includes:</h3>
          <ul className="includes-list">
            {includes.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
          <p className="enrol-note">
            {free
              ? 'Free while the programme builds traction — no card required.'
              : 'Modules are never sold separately — this enrolment covers the whole programme.'}
          </p>
        </aside>
      </div>
    </div>
  );
}

// --- Old path: Prisma (rollback) -------------------------------------------
async function OldProgrammePage({ slug }: { slug: string }) {
  const programme = await getProgrammeBySlug(slug);
  if (!programme) notFound();

  const session = await auth();
  const user = session?.user;
  const [currency, enrolled] = await Promise.all([
    getCurrency(),
    user ? userEnrolledInProgramme(user, programme.id) : Promise.resolve(false),
  ]);

  const modules = programme.courses;
  const totalLessons = modules.reduce((m, c) => m + c.lessons.length, 0);
  const price = Number(programme.price);
  const free = price === 0;
  const fmtPrice = (n: number) => new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);
  const category = categoryFor(slug);
  const weeks = weeksFor(slug);
  const firstModule = modules[0];

  const includes: string[] = [
    `${totalLessons} guided sessions`,
    `${modules.length} modules with full materials`,
    'Graded projects & exams',
    'Production capstone with final review',
    'Verifiable certificate',
    'Learn entirely in your browser',
  ];

  return (
    <div className="container">
      <div className="pg-head">
        <p className="crumb">
          <Link href="/#curriculum">Programmes</Link>
          {category && <> / {category}</>} / {programme.title}
        </p>
        <div className="pg-badges">
          <span className="chip">Flagship Programme</span>
          <span className="badge-soft">Certificate on completion</span>
        </div>
        <h1>{programme.title}</h1>
        <p className="pg-promise">{promiseFor(slug, programme.description)}</p>
        <div className="pg-facts">
          <div>
            <strong>{modules.length}</strong>
            <span>modules</span>
          </div>
          <div>
            <strong>{totalLessons}</strong>
            <span>guided sessions</span>
          </div>
          {weeks && (
            <div>
              <strong>{weeks} weeks</strong>
              <span>at ~4 hours a day</span>
            </div>
          )}
          <div>
            <strong>Certificate</strong>
            <span>on completion</span>
          </div>
        </div>
      </div>

      <div className="pg-layout">
        <div className="pg-main">
          <section aria-labelledby="learn-heading">
            <h2 id="learn-heading">What you&rsquo;ll learn</h2>
            <ul className="learn-grid">
              {LEARN_BULLETS.map((b) => (
                <li key={b}>{b}</li>
              ))}
            </ul>
          </section>

          <section aria-labelledby="skills-heading">
            <h2 id="skills-heading">Skills you&rsquo;ll gain</h2>
            <div className="skill-chips">
              {SKILLS.map((s) => (
                <span key={s} className="skill-chip">{s}</span>
              ))}
            </div>
          </section>

          <section aria-labelledby="curriculum-heading">
            <h2 id="curriculum-heading">Curriculum</h2>
            <p className="form-note">
              {modules.length} modules · {totalLessons} sessions. The first two sessions of the
              first module are free previews — no account needed.
            </p>
            {modules.map((c, i) => (
              <details key={c.id} className="module-acc" open={i === 0}>
                <summary>
                  <span className="mcode">{c.code}</span>
                  <span className="mtitle">{c.title}</span>
                  <span className="mcount">{c.lessons.length} sessions</span>
                </summary>
                {i === 0 && (
                  <div className="acc-body">
                    {c.lessons.map((l) => (
                      <div key={l.id} className="acc-session">
                        <span className="session-no">{l.number}</span>
                        <span className="session-title">{l.title}</span>
                        {l.number <= 2 && (
                          <Link href={`/programme/${slug}/preview/${l.number}`} className="preview-link">
                            Free preview
                          </Link>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </details>
            ))}
          </section>

          <section aria-labelledby="capstone-heading">
            <h2 id="capstone-heading">The capstone</h2>
            <p>
              The programme ends the way real backend work feels: you design and build a
              production-grade <strong>e-commerce order system</strong> — PostgreSQL data model,
              Redis caching, authentication, a message queue, gRPC services, Docker, CI/CD and full
              observability — milestone by milestone across the second semester.
            </p>
            <p>
              In the final week you defend it against a production-readiness checklist. Graduation
              requires every module passed at the {PASS_MARK}% mark and the capstone defended at
              75% or better — the standard your certificate stands for.
            </p>
            {firstModule && (
              <p>
                <Link href={`/programme/${slug}/preview/1`} className="btn btn-outline-ink">
                  Try the first session free
                </Link>
              </p>
            )}
          </section>
        </div>

        <aside className="enrol-card" aria-label="Enrolment">
          <p className="enrol-price">{free ? 'Free' : fmtPrice(price)}</p>
          <p className="enrol-sub">
            {free ? 'Enrolment is open — one enrolment opens every module.' : 'One enrolment opens every module in this programme.'}
          </p>
          {enrolled ? (
            <Link href="/dashboard" className="btn btn-primary btn-lg btn-block">
              Continue learning
            </Link>
          ) : (
            <Link href={`/checkout/${slug}`} className="btn btn-primary btn-lg btn-block">
              Enrol now
            </Link>
          )}
          <h3>This programme includes:</h3>
          <ul className="includes-list">
            {includes.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
          <p className="enrol-note">
            {free
              ? 'Free while the programme builds traction — no card required.'
              : 'Modules are never sold separately — this enrolment covers the whole programme.'}
          </p>
        </aside>
      </div>
    </div>
  );
}

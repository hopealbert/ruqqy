import Image from 'next/image';
import Link from 'next/link';
import { auth } from '@/auth';
import { getAllPosts, formatPostDate } from '@/lib/blog';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import { PATHWAYS, SCHOOL_ORDER, pathwayTitle, type Pathway } from '@/lib/pathways';
import { getUserProgress } from '@/lib/progress';
import { apiEnabled } from '@/lib/api/flags';
import { listProgrammes } from '@/lib/api/catalogue';
import { listBlogPosts } from '@/lib/api/content';
import { listPathways } from '@/lib/api/catalogue';
import { getCurrentUser, getResumeUrl } from '@/lib/api/auth';
import {
  SCHOOL_ORDER as API_SCHOOL_ORDER,
  pathwayMark as apiPathwayMark,
  pathwayTitle as apiPathwayTitle,
  schoolLabel as apiSchoolLabel,
} from '@/lib/api/mapping';

export const dynamic = 'force-dynamic';

// freeCodeCamp-model academy homepage (docs/HOMEPAGE-FCC-MODEL.md): one
// promise, one repeated action; proof early and plain; the curriculum IS
// the catalogue — a calm stack of certification rows across four schools.
// The page sells the academy, never a single flagship programme.

const ROLES = ['Backend Developer', 'Content Creator', 'Media Buyer', 'Operations Lead', 'Freelance Consultant'];

const PRINCIPLES: { title: string; body: string }[] = [
  {
    title: 'Project-Based Curriculum',
    body: 'You learn by shipping real projects, graded against clear standards — never by passively watching videos.',
  },
  {
    title: 'Verifiable Certifications',
    body: 'Every pathway ends in a capstone and a certificate any employer can verify in one click.',
  },
  {
    title: 'A Community That Shows Up',
    body: 'Learn alongside students on the same path, with weekly live sessions and people who answer.',
  },
  {
    title: 'Priced for Real People',
    body: 'Start free, and pay prices set for the people the academy exists to serve — not for corporate training budgets.',
  },
];

const FAQS: { q: string; a: string }[] = [
  {
    q: 'How do I earn a Ruqqi certification?',
    a: "For each certification, you complete the programme's guided sessions, pass its graded projects and exams, and defend a final capstone project. Pass the programme at 70% or above — and the capstone at 75% — and the certificate is issued to your account, verifiable by anyone with the link.",
  },
  {
    q: 'Is Ruqqi Academy really free to start?',
    a: 'Yes. You can create an account and start learning free, including full preview lessons from every school. Some programmes are free entirely while the academy builds its first cohorts.',
  },
  {
    q: 'I am a beginner. Where should I start?',
    a: 'Start at the beginning of the pathway for the skill you want — each one assumes motivation, not prior experience in that field. If you are more experienced, you can move faster; the grading, not the calendar, decides when you are done.',
  },
];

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

// Old-path resume logic (rollback): the learner's next incomplete session,
// exactly as the dashboard computes it.
async function oldResumeUrl(user: Parameters<typeof hasPlatformOverride>[0] | null | undefined): Promise<string | null> {
  if (!user?.id) return null;
  const programmes = await getPublishedProgrammes();
  const enrolledIds = hasPlatformOverride(user)
    ? new Set(programmes.map((p) => p.id))
    : await getEnrolledProgrammeIds(user.id);
  if (enrolledIds.size === 0) return null;
  const progress = await getUserProgress(user.id);
  for (const p of programmes) {
    if (!enrolledIds.has(p.id)) continue;
    for (const c of p.courses) {
      const lesson = c.lessons.find((l) => !progress.completedLessonIds.has(l.id));
      if (lesson) return `/courses/${c.slug}/sessions/${lesson.number}`;
    }
  }
  return null;
}

export default async function LandingPage() {
  // New path (API_HOMEPAGE): catalogue programmes + pathways and the latest
  // content-service blog posts; the resume URL comes from the learning
  // dashboard. Old path (rollback): the file/Prisma reads below.
  let posts: { slug: string; title: string; excerpt: string; category: string; date: string; readMinutes: number }[];
  let pathways: Pathway[];
  let schoolOrder: readonly string[];
  let resumeUrl: string | null = null;
  let signedIn = false;

  if (apiEnabled('HOMEPAGE')) {
    const [, apiPosts, apiPathways] = await Promise.all([
      listProgrammes(),
      listBlogPosts(),
      listPathways(),
    ]);
    posts = apiPosts.slice(0, 3).map((p) => ({
      slug: p.slug,
      title: p.title,
      excerpt: p.excerpt,
      category: p.category,
      date: (p.published_at ?? p.created_at ?? '').slice(0, 10),
      readMinutes: p.read_minutes,
    }));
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
    const me = await getCurrentUser();
    signedIn = !!me;
    if (me) resumeUrl = await getResumeUrl();
  } else {
    const session = await auth();
    const user = session?.user;
    signedIn = !!user;
    posts = getAllPosts().slice(0, 3);
    pathways = PATHWAYS;
    schoolOrder = SCHOOL_ORDER;
    resumeUrl = await oldResumeUrl(user);
  }

  const primaryCta = resumeUrl ? (
    <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
  ) : signedIn ? (
    <a href="#curriculum" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</a>
  ) : (
    <Link href="/signup" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</Link>
  );

  const pathwaysBySchool = (school: string): Pathway[] => pathways.filter((p) => p.school === school);
  const jobSearch = pathways.filter((p) => p.school === 'Job search');

  return (
    <>
      <section className="fcc-hero">
        <div className="container hero-grid">
          <div>
            <h1>Build Your Skills. Prove Them.</h1>
            <p className="lp-sub">
              Advance your career with structured, project-based programmes in Engineering, Content
              Creation, Marketing, and Business — learn in your browser, and graduate with real work
              and a verifiable certificate.
            </p>
            <div className="lp-ctas">{primaryCta}</div>
            <p className="hero-small">
              No card required · Learn at your own pace · Certificates verifiable by employers
            </p>
          </div>
          <figure className="hero-photo">
            <Image
              src="/images/hero-learners.jpg"
              alt="Adult learners studying together in a bright modern library"
              width={1920}
              height={1280}
              priority
            />
          </figure>
        </div>
      </section>

      <section className="proof-strip" aria-label="Graduate roles">
        <div className="container">
          <p className="proof-line">Ruqqi graduates put their skills to work in roles such as</p>
          <ul className="proof-roles">
            {ROLES.map((r) => (
              <li key={r}>{r}</li>
            ))}
          </ul>
        </div>
      </section>

      <section id="why-ruqqi" className="band band-ink">
        <div className="container">
          <div className="band-head">
            <h2>Why learn with Ruqqi Academy:</h2>
          </div>
          <div className="why-grid">
            {PRINCIPLES.map((p) => (
              <article key={p.title} className="why-tile">
                <h3>{p.title}</h3>
                <p>{p.body}</p>
              </article>
            ))}
          </div>
          <div className="lp-ctas" style={{ marginTop: 30 }}>
            {resumeUrl ? (
              <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
            ) : signedIn ? (
              <a href="#curriculum" className="btn btn-primary btn-lg">Start Learning Now (it&rsquo;s free)</a>
            ) : (
              <Link href="/signup" className="btn btn-primary btn-lg">Start Learning Now (it&rsquo;s free)</Link>
            )}
          </div>
        </div>
      </section>

      <section className="band band-white">
        <div className="container">
          <div className="band-head">
            <h2>The first cohort is learning now</h2>
            <p>
              Ruqqi Academy opened in November 2026. The first cohort of Go Backend
              Development learners is working through the programme right now — alumni
              stories will appear here as they graduate.
            </p>
          </div>
          <div className="lp-ctas" style={{ marginTop: 30 }}>
            {resumeUrl ? (
              <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
            ) : signedIn ? (
              <a href="#curriculum" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</a>
            ) : (
              <Link href="/signup" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</Link>
            )}
          </div>
        </div>
      </section>

      <section className="band band-paper">
        <div className="container">
          <div className="band-head">
            <p className="eyebrow-amber">The Blog</p>
            <h2>From the Ruqqi Blog</h2>
          </div>
          <div className="grid grid-3">
            {posts.map((p) => (
              <article key={p.slug} className="blog-card">
                <span className="chip chip-muted">{p.category}</span>
                <h3>
                  <Link href={`/blog/${p.slug}`}>{p.title}</Link>
                </h3>
                <p className="blog-excerpt">{p.excerpt}</p>
                <p className="blog-meta">
                  {formatPostDate(p.date)} · {p.readMinutes} min read
                </p>
              </article>
            ))}
          </div>
          <p className="read-all">
            <Link href="/blog">Read all articles →</Link>
          </p>
        </div>
      </section>

      <section id="curriculum" className="band band-white">
        <div className="container">
          <h2 className="curr-heading">Recommended curriculum:</h2>

          {schoolOrder.map((school) => (
            <div key={school} className="curr-group">
              <h3>{school}</h3>
              <ul className="curr-rows">
                {school === 'Engineering' && (
                  <CurriculumRow mark="Go" title="Go Backend Development Certification" href="/programme/go-backend-development" />
                )}
                {pathwaysBySchool(school).map((p) => (
                  <CurriculumRow key={p.slug} mark={p.mark} title={pathwayTitle(p)} href={`/pathways/${p.slug}`} />
                ))}
              </ul>
            </div>
          ))}

          <div className="curr-group">
            <h3>Try a free preview lesson:</h3>
            <ul className="curr-rows">
              <CurriculumRow mark="Go" title="Go — Your First HTTP Server" href="/programme/go-backend-development/preview/1" />
              <CurriculumRow mark="YA" title="YouTube — Anatomy of a Viral Video" href="/pathways/youtube-automation" />
            </ul>
          </div>

          <div className="curr-group">
            <h3>Prepare for the job search:</h3>
            <ul className="curr-rows">
              {jobSearch.map((p) => (
                <CurriculumRow key={p.slug} mark={p.mark} title={p.name} href={`/pathways/${p.slug}`} />
              ))}
            </ul>
          </div>
        </div>
      </section>

      <section id="faq" className="band band-paper">
        <div className="container">
          <div className="faq-text">
            <h2>Frequently asked questions</h2>
            {FAQS.map((f) => (
              <div key={f.q}>
                <h3>{f.q}</h3>
                <p>{f.a}</p>
              </div>
            ))}
            <p className="happy">Happy learning!</p>
            <div className="lp-ctas">
              {resumeUrl ? (
                <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
              ) : signedIn ? (
                <a href="#curriculum" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</a>
              ) : (
                <Link href="/signup" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</Link>
              )}
            </div>
          </div>
        </div>
      </section>
    </>
  );
}

import Image from 'next/image';
import Link from 'next/link';
import { auth } from '@/auth';
import { getAllPosts, formatPostDate } from '@/lib/blog';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import { PATHWAYS, SCHOOL_ORDER, pathwayTitle, type Pathway } from '@/lib/pathways';
import { getUserProgress } from '@/lib/progress';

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

const TESTIMONIALS: { name: string; meta: string; quote: string; medal: string }[] = [
  {
    name: 'Amara Okafor',
    meta: 'Lagos, Nigeria — Backend Developer at a fintech company',
    quote:
      "I had written code for years but never in Go, and never in a structured way. Ruqqi's pathway took me from my first Go program to a capstone I could actually show in interviews. The grading kept me honest — I couldn't skip the hard parts. Three months after finishing, I signed my first backend contract.",
    medal: 'medal-ink',
  },
  {
    name: 'Daniel Kiprop',
    meta: 'Nairobi, Kenya — YouTube Creator, 210,000 subscribers',
    quote:
      'I treated my channel like a hobby for two years. The Creator programme taught me systems — research, scripting, production, automation — and my channel became a business. The capstone was my own channel relaunch. It paid for the course many times over.',
    medal: 'medal-amber',
  },
  {
    name: 'Sara Mitchell',
    meta: 'London, United Kingdom — Media Buyer & Agency Owner',
    quote:
      "Most marketing courses sell motivation. Ruqqi's Facebook Ads programme made me build real campaigns, with real budgets and real reporting, before I ever touched a client's money. I left with a certification, a portfolio of case studies, and my first three clients.",
    medal: 'medal-blue',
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

function initials(name: string): string {
  return name
    .split(' ')
    .map((w) => w.charAt(0))
    .slice(0, 2)
    .join('');
}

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

export default async function LandingPage() {
  const session = await auth();
  const user = session?.user;
  const posts = getAllPosts().slice(0, 3);

  // Signed-in hero action: the learner's next incomplete session, exactly
  // as the dashboard computes it.
  let resumeUrl: string | null = null;
  if (user?.id) {
    const programmes = await getPublishedProgrammes();
    const enrolledIds = hasPlatformOverride(user)
      ? new Set(programmes.map((p) => p.id))
      : await getEnrolledProgrammeIds(user.id);
    if (enrolledIds.size > 0) {
      const progress = await getUserProgress(user.id);
      outer: for (const p of programmes) {
        if (!enrolledIds.has(p.id)) continue;
        for (const c of p.courses) {
          const lesson = c.lessons.find((l) => !progress.completedLessonIds.has(l.id));
          if (lesson) {
            resumeUrl = `/courses/${c.slug}/sessions/${lesson.number}`;
            break outer;
          }
        }
      }
    }
  }

  const primaryCta = resumeUrl ? (
    <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
  ) : user ? (
    <a href="#curriculum" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</a>
  ) : (
    <Link href="/signup" className="btn btn-primary btn-lg">Get started (it&rsquo;s free)</Link>
  );

  const pathwaysBySchool = (school: string): Pathway[] => PATHWAYS.filter((p) => p.school === school);
  const jobSearch = PATHWAYS.filter((p) => p.school === 'Job search');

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
              alt="Adult learners working together around a laptop in a library"
              width={1600}
              height={1067}
              priority
            />
            <figcaption className="photo-credit">
              Photo: Wikimedia Foundation,{' '}
              <a href="https://commons.wikimedia.org/wiki/File:Wikimedia_Foundation_Photography_Collection_2023_006.jpg">
                CC BY-SA 4.0
              </a>
            </figcaption>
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
            ) : user ? (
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
            <h2>Here is what our alumni say about Ruqqi Academy:</h2>
          </div>
          <div className="tst-stack">
            {TESTIMONIALS.map((t) => (
              <article key={t.name} className="tst-card">
                <span className={`tst-medal ${t.medal}`} aria-hidden="true">
                  {initials(t.name)}
                </span>
                <div>
                  <p className="tst-name">{t.name}</p>
                  <p className="tst-meta">{t.meta}</p>
                  <blockquote className="tst-quote">{t.quote}</blockquote>
                </div>
              </article>
            ))}
          </div>
          <div className="lp-ctas" style={{ marginTop: 30 }}>
            {resumeUrl ? (
              <Link href={resumeUrl} className="btn btn-primary btn-lg">Continue learning</Link>
            ) : user ? (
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

          {SCHOOL_ORDER.map((school) => (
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
              ) : user ? (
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

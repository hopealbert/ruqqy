import Link from 'next/link';
import { auth } from '@/auth';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getCurrency, getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import { getUserProgress } from '@/lib/progress';
import { categoryFor, promiseFor, weeksFor } from '@/lib/programme-presentation';
import WaitlistForm from '@/components/WaitlistForm';

export const dynamic = 'force-dynamic';

const FAQS: { q: string; a: string }[] = [
  {
    q: 'Who is this programme for?',
    a: 'Developers who already programme confidently in another language (Python, Java, JavaScript, C#, PHP…) and want to become production-ready Go backend developers. It never explains what a loop or a function is — it teaches how Go does things, and why.',
  },
  {
    q: 'How much time does it take?',
    a: 'Four hours a day, six days a week, for 26 weeks: two modules in parallel, one two-hour session each. The calendar is relative — Week 1 starts on the day you start.',
  },
  {
    q: 'What do I actually get?',
    a: 'Every module in full, read in the browser: theory, worked examples with verified code and real output, guided labs, exercises with solutions, checkpoint quizzes, a course project and a final exam — plus this platform to track your sessions and record your marks.',
  },
  {
    q: 'Is the code tested?',
    a: 'Yes. Every worked example was compiled and executed against the pinned Go version during production, gofmt- and vet-clean, with the real output shown. The only external material in any course is curated, verified video links.',
  },
  {
    q: 'What will I have built by the end?',
    a: 'A Semester 1 running project (a task manager that grows from CLI to a tested REST service) and a Semester 2 capstone: a production-grade e-commerce order system with PostgreSQL, Redis, authentication, a message queue, gRPC, Docker, CI/CD and full observability — defended in Week 26 against a production-readiness checklist.',
  },
  {
    q: 'How is the course assessed?',
    a: 'Every module is graded the same way: session exercises 20%, weekly checkpoint quizzes 15%, course project 35%, final exam 30%. The pass mark is 70%. You record your own marks and the platform computes your weighted total and pass/fail.',
  },
  {
    q: 'Which technologies are covered?',
    a: 'Go (standard library first, then the libraries professionals use), PostgreSQL, Redis, Gin, gRPC and Protobuf, NATS, Docker and Docker Compose, GitHub Actions, and Kubernetes fundamentals — plus structured logging, Prometheus metrics and OpenTelemetry tracing.',
  },
];

const COMING_SOON: { slug: string; title: string; category: string; blurb: string }[] = [
  {
    slug: 'youtube-automation',
    title: 'YouTube Automation',
    category: 'Creator',
    blurb: 'Build a channel as a system: niche research, scripting, production workflow and analytics — the process behind channels that run without showing your face.',
  },
  {
    slug: 'facebook-ads-mastery',
    title: 'Facebook Ads Mastery',
    category: 'Marketing',
    blurb: 'Profitable Meta campaigns from first pixel to scaled winner: creative, audiences, testing frameworks and budget discipline.',
  },
  {
    slug: 'business-automation-with-ai',
    title: 'Business Automation with AI',
    category: 'Business',
    blurb: 'Put AI agents to work in a small business: lead follow-up, invoicing, reviews and the daily briefing — set up step by step.',
  },
];

const STEPS: { title: string; body: string }[] = [
  {
    title: 'Learn in your browser',
    body: 'Full lesson text, worked examples with real output, guided labs and exercises — nothing to install, download or juggle.',
  },
  {
    title: 'Graded projects & exams',
    body: 'Every module is graded like a real course: exercises 20%, quizzes 15%, project 35%, final exam 30% — with a 70% pass mark.',
  },
  {
    title: 'Build a production capstone',
    body: 'Finish with a production-grade system built milestone by milestone — the kind of project you can show an employer.',
  },
  {
    title: 'Earn a verifiable certificate',
    body: 'Pass every module and defend the capstone to earn a certificate of completion for the programme.',
  },
];

export default async function LandingPage() {
  const session = await auth();
  const user = session?.user;
  const [programmes, currency] = await Promise.all([getPublishedProgrammes(), getCurrency()]);
  const flagship = programmes[0];
  const totalModules = programmes.reduce((n, p) => n + p.courses.length, 0);
  const totalLessons = programmes.reduce((n, p) => n + p.courses.reduce((m, c) => m + c.lessons.length, 0), 0);
  const fmtPrice = (n: number) => new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);

  // Signed-in "jump back in": the learner's next incomplete session, exactly
  // as the dashboard computes it.
  let nextStep: { courseCode: string; courseTitle: string; lessonNumber: number; lessonTitle: string; href: string } | null = null;
  if (user?.id) {
    const enrolledIds = hasPlatformOverride(user)
      ? new Set(programmes.map((p) => p.id))
      : await getEnrolledProgrammeIds(user.id);
    const progress = await getUserProgress(user.id);
    for (const p of programmes) {
      if (!enrolledIds.has(p.id)) continue;
      for (const c of p.courses) {
        const lesson = c.lessons.find((l) => !progress.completedLessonIds.has(l.id));
        if (lesson) {
          nextStep = {
            courseCode: c.code,
            courseTitle: c.title,
            lessonNumber: lesson.number,
            lessonTitle: lesson.title,
            href: `/courses/${c.slug}/sessions/${lesson.number}`,
          };
          break;
        }
      }
      if (nextStep) break;
    }
  }

  const metaFor = (p: (typeof programmes)[number]) => {
    const lessons = p.courses.reduce((m, c) => m + c.lessons.length, 0);
    const weeks = weeksFor(p.slug);
    const price = Number(p.price);
    return [weeks ? `${weeks} weeks` : null, `${lessons} sessions`, price === 0 ? 'Free enrolment open' : fmtPrice(price)]
      .filter(Boolean)
      .join(' • ');
  };

  return (
    <>
      <section className="lp-hero">
        <div className="container">
          <p className="proof-pill">288 guided sessions • Graded projects • Capstone certificate</p>
          <h1>Practical programmes that take you to job-ready — with the certificate to prove it.</h1>
          <p className="lp-sub">
            Structured, mentor-grade programmes you follow in your browser, at a pace that fits real life.
          </p>
          <div className="lp-ctas">
            <a href="#programmes" className="btn btn-primary btn-lg">Browse programmes</a>
            {flagship && (
              <Link href={`/programme/${flagship.slug}`} className="btn btn-outline-ink btn-lg">
                Explore the flagship
              </Link>
            )}
          </div>
          <div className="lp-stats">
            <div>
              <strong>{programmes.length}</strong>
              <span>flagship programme{programmes.length === 1 ? '' : 's'}</span>
            </div>
            <div>
              <strong>{totalModules}</strong>
              <span>modules</span>
            </div>
            <div>
              <strong>{totalLessons}</strong>
              <span>guided sessions</span>
            </div>
            <div>
              <strong>26-week</strong>
              <span>pathway</span>
            </div>
          </div>
        </div>
      </section>

      {nextStep && (
        <section className="continue-band" aria-label="Continue learning">
          <div className="container continue-inner">
            <div>
              <p className="course-code">Jump back in · {nextStep.courseCode} · Session {nextStep.lessonNumber}</p>
              <h2>{nextStep.lessonTitle}</h2>
              <p className="form-note">Your next session in {nextStep.courseTitle}.</p>
            </div>
            <Link href={nextStep.href} className="btn btn-primary">
              Continue with session {nextStep.lessonNumber}
            </Link>
          </div>
        </section>
      )}

      <section id="programmes" className="band band-white">
        <div className="container">
          <div className="band-head">
            <p className="eyebrow-amber">Programmes</p>
            <h2>One academy, deep programmes</h2>
            <p>
              Every Ruqqi programme is a complete pathway — not a pile of videos. You enrol once and
              every module opens: sessions, materials, grading and the capstone.
            </p>
          </div>

          {programmes.map((p) => (
            <div key={p.id}>
              <div className="category-head">
                <h3>{categoryFor(p.slug) ?? 'Programme'}</h3>
                <p>{p.courses.length} modules</p>
              </div>
              <div className="prog-grid">
                <article className="prog-card">
                  <span className="chip">Flagship Programme</span>
                  <h4>{p.title}</h4>
                  <p className="outcome">{promiseFor(p.slug, p.description)}</p>
                  <p className="meta-row">{metaFor(p)}</p>
                  <p className="card-foot">
                    <Link href={`/programme/${p.slug}`} className="btn btn-primary">View programme</Link>
                  </p>
                </article>
              </div>
            </div>
          ))}

          <div className="category-head">
            <h3>Coming soon</h3>
            <p>Join the waitlist — founding students enrol first.</p>
          </div>
          <div className="prog-grid">
            {COMING_SOON.map((c) => (
              <article key={c.slug} className="prog-card prog-card-soon">
                <span className="chip chip-muted">Coming soon · {c.category}</span>
                <h4>{c.title}</h4>
                <p className="outcome">{c.blurb}</p>
                <div className="card-foot">
                  <WaitlistForm programme={c.slug} title={c.title} />
                </div>
              </article>
            ))}
          </div>
        </div>
      </section>

      {flagship && (
        <section className="band band-ink">
          <div className="container spotlight-grid">
            <div>
              <p className="eyebrow-amber">Flagship programme</p>
              <h2>{flagship.title}</h2>
              <p>{flagship.description}</p>
              <div className="fact-stack">
                <div className="fact">
                  <strong>{flagship.courses.length} modules</strong>
                  <span>from fundamentals to reliability</span>
                </div>
                <div className="fact">
                  <strong>{flagship.courses.reduce((m, c) => m + c.lessons.length, 0)} sessions</strong>
                  <span>guided, in your browser</span>
                </div>
                <div className="fact">
                  <strong>26 weeks</strong>
                  <span>at about 4 hours a day</span>
                </div>
                <div className="fact">
                  <strong>Capstone + certificate</strong>
                  <span>a production system, defended</span>
                </div>
              </div>
              <div className="lp-ctas">
                <Link href={`/programme/${flagship.slug}`} className="btn btn-primary btn-lg">Explore the programme</Link>
                <Link href={`/checkout/${flagship.slug}`} className="btn btn-outline-light btn-lg">
                  {Number(flagship.price) === 0 ? 'Enrol free' : 'Enrol now'}
                </Link>
              </div>
            </div>
            <div>
              <h3>Inside the programme</h3>
              <ul className="module-peek">
                {flagship.courses.slice(0, 4).map((c) => (
                  <li key={c.id}>
                    <span className="mcode">{c.code}</span>
                    <span>{c.title}</span>
                  </li>
                ))}
              </ul>
              <p>
                …plus {flagship.courses.length - 4} more modules, through databases, security,
                architecture, distributed systems and DevOps.{' '}
                <Link href={`/programme/${flagship.slug}`}>See the full curriculum</Link>
              </p>
            </div>
          </div>
        </section>
      )}

      <section id="how-it-works" className="band band-paper">
        <div className="container">
          <div className="band-head">
            <p className="eyebrow-amber">Why Ruqqi</p>
            <h2>How Ruqqi works</h2>
            <p>The structure of a real course — pacing, grading and a defended final project — without the classroom.</p>
          </div>
          <div className="steps-grid">
            {STEPS.map((s, i) => (
              <article key={s.title} className="step-tile">
                <span className="step-num">{i + 1}</span>
                <h3>{s.title}</h3>
                <p>{s.body}</p>
              </article>
            ))}
          </div>
        </div>
      </section>

      <section id="faq" className="band band-white">
        <div className="container">
          <div className="band-head">
            <p className="eyebrow-amber">FAQ</p>
            <h2>Questions</h2>
          </div>
          {FAQS.map((f) => (
            <details key={f.q} className="faq-item">
              <summary>{f.q}</summary>
              <p>{f.a}</p>
            </details>
          ))}
        </div>
      </section>

      <section className="band band-ink cta-band">
        <div className="container">
          <h2>Your next role is built one session at a time.</h2>
          <p>
            Enrolment in the flagship programme is currently free while Ruqqi Academy builds
            traction. One enrolment opens every module — start today, follow the pathway, earn the
            certificate.
          </p>
          <div className="lp-ctas">
            <Link href="/signup" className="btn btn-primary btn-lg">Join free</Link>
            <a href="#programmes" className="btn btn-outline-light btn-lg">Browse programmes</a>
          </div>
        </div>
      </section>
    </>
  );
}

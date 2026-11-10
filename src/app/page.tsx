import Link from 'next/link';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getCurrency } from '@/lib/payments';
import { EXIT_OUTCOMES } from '@/lib/curriculum-meta';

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

export default async function LandingPage() {
  const [programmes, currency] = await Promise.all([getPublishedProgrammes(), getCurrency()]);
  const totalModules = programmes.reduce((n, p) => n + p.courses.length, 0);
  const totalLessons = programmes.reduce((n, p) => n + p.courses.reduce((m, c) => m + c.lessons.length, 0), 0);
  const allFree = programmes.every((p) => Number(p.price) === 0);
  const fmtPrice = (n: number) => new Intl.NumberFormat('en-GB', { style: 'currency', currency }).format(n);
  return (
    <>
      <section className="hero">
        <div className="container">
          <h1>Become a production-ready Go backend developer in 6 months.</h1>
          <p className="hero-sub">
            One programme — Go Backend Development — of {totalModules} modules and {totalLessons} guided
            sessions: verified code, graded projects and a production-grade capstone, built for
            experienced developers who are new to Go.
          </p>
          <div className="hero-cta">
            <Link href="/signup" className="btn btn-primary">Create your account</Link>
            <Link href="#curriculum" className="btn btn-secondary">Browse the curriculum</Link>
          </div>
          <p className="hero-note">
            {allFree
              ? 'Enrolment is currently free while the programme builds traction. One enrolment opens every module.'
              : 'One enrolment opens every module in the programme — see the price below.'}
          </p>
        </div>
      </section>

      <section id="how-it-works" className="section">
        <div className="container">
          <h2>How it works</h2>
          <div className="grid-3">
            <div className="card">
              <h3>Two sessions a day</h3>
              <p>Two courses run in parallel in four-week blocks. Each session is about two hours: roughly a third theory, two thirds hands-on.</p>
            </div>
            <div className="card">
              <h3>Everything in the browser</h3>
              <p>Full lesson text, worked examples with real output, guided labs, exercises, quizzes and exams — no downloads to juggle. Tick sessions off as you finish them.</p>
            </div>
            <div className="card">
              <h3>Graded like a course</h3>
              <p>Record your marks per module; the platform weights them (20/15/35/30) and tells you plainly whether you have passed at 70%.</p>
            </div>
          </div>
        </div>
      </section>

      <section id="curriculum" className="section section-soft">
        <div className="container">
          <h2>The curriculum</h2>
          {programmes.map((p) => (
            <div key={p.id} className="programme-block">
              <div className="programme-section-head">
                <h3>{p.title}</h3>
                <p className="programme-price">
                  {Number(p.price) === 0 ? 'Free to enrol' : fmtPrice(Number(p.price))} · one enrolment, every module
                </p>
              </div>
              {p.description && <p>{p.description}</p>}
              <p>
                <Link href={`/checkout/${p.slug}`} className="btn btn-primary">
                  {Number(p.price) === 0 ? `Enrol free in ${p.title}` : `Enrol in ${p.title}`}
                </Link>
              </p>
              <div className="course-grid">
                {p.courses.map((c) => (
                  <article key={c.id} className="card course-card">
                    <p className="course-code">Module {c.code} · Semester {c.semester} · Block {c.block}</p>
                    <h4>{c.title}</h4>
                    <p>{c.topics || c.description.slice(0, 220)}</p>
                    <p className="course-meta">{c.lessons.length} sessions</p>
                  </article>
                ))}
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="section">
        <div className="container">
          <h2>Exit outcomes</h2>
          <p>By the end of the programme you can:</p>
          <ol className="outcome-list">
            {EXIT_OUTCOMES.map((o) => (
              <li key={o.id}>
                <strong>{o.id} — {o.title}.</strong> {o.detail}
              </li>
            ))}
          </ol>
        </div>
      </section>

      <section id="faq" className="section section-soft">
        <div className="container">
          <h2>Questions</h2>
          {FAQS.map((f) => (
            <details key={f.q} className="faq">
              <summary>{f.q}</summary>
              <p>{f.a}</p>
            </details>
          ))}
        </div>
      </section>
    </>
  );
}

// Programme reference data (exit outcomes + project milestones), from the
// Master Plan (Sections 2 and 6) and the Capstone Brief.

export interface ExitOutcome {
  id: string;
  title: string;
  detail: string;
}

export const EXIT_OUTCOMES: ExitOutcome[] = [
  { id: 'EO1', title: 'Idiomatic, tested, structured Go', detail: 'Write Go the way experienced Go teams write it — structured into packages, covered by tests, clean under lint.' },
  { id: 'EO2', title: 'Concurrency without races or leaks', detail: 'Goroutines, channels and the sync package used deliberately, verified with the race detector.' },
  { id: 'EO3', title: 'REST APIs with net/http and Gin', detail: 'Resource-oriented APIs with disciplined JSON handling, middleware and consistent error responses.' },
  { id: 'EO4', title: 'PostgreSQL and Redis data access', detail: 'Relational modelling, SQL, migrations, transactions, indexing and cache-aside with Redis.' },
  { id: 'EO5', title: 'Authentication, authorisation and OWASP security', detail: 'Sessions and JWT done precisely, OWASP API risks addressed, secrets handled safely.' },
  { id: 'EO6', title: 'Clean and hexagonal architecture', detail: 'Project layout and dependency rules chosen with judgement — structure that serves change, not ceremony.' },
  { id: 'EO7', title: 'gRPC, queues and background jobs', detail: 'Synchronous and asynchronous service communication with idempotency and honest delivery guarantees.' },
  { id: 'EO8', title: 'Docker, CI and deployment', detail: 'Containers, GitHub Actions pipelines, VPS deployment and Kubernetes fundamentals.' },
  { id: 'EO9', title: 'Logging, metrics, tracing, profiling', detail: 'Structured logging, Prometheus metrics, OpenTelemetry tracing and profile-driven optimisation.' },
  { id: 'EO10', title: 'A production-grade capstone, defended', detail: 'One multi-component backend built across Semester 2 and defended against the production-readiness checklist.' },
];

export interface Milestone {
  key: string;
  label: string;
  detail: string;
}

/** The 11 project milestones (Master Plan Section 6): three Semester 1 block
 *  milestones, six capstone course milestones, the Week 13 demo and the
 *  Week 26 defence. */
export const MILESTONES: Milestone[] = [
  { key: 's1-block1', label: 'Block 1 — CLI skeleton', detail: 'Task manager CLI: modules, types, file I/O, Git workflow (GO101/GO102).' },
  { key: 's1-block2', label: 'Block 2 — Idiomatic refactor', detail: 'Interfaces, error handling, full test suite with race detector and lint in CI (GO103/GO104).' },
  { key: 's1-block3', label: 'Block 3 — REST service', detail: 'Concurrent request handling, middleware, JSON API, file persistence (GO105/GO106).' },
  { key: 'week13-demo', label: 'Week 13 — Semester 1 demo', detail: 'Graded demo of the Semester 1 running project.' },
  { key: 'm1-data', label: 'M1 — Capstone data layer (GO201)', detail: 'Schema, migrations, transactional order placement, Redis cache.' },
  { key: 'm2-security', label: 'M2 — Secure the store (GO202)', detail: 'JWT/session auth, authorisation, rate limiting, OpenAPI contract.' },
  { key: 'm3-architecture', label: 'M3 — Restructure the capstone (GO203)', detail: 'Clean/hexagonal layout; ADRs recorded.' },
  { key: 'm4-messaging', label: 'M4 — Orders that cannot be lost or doubled (GO204)', detail: 'Async order pipeline (queue + idempotent background jobs), gRPC inventory service.' },
  { key: 'm5-ship', label: 'M5 — Ship the capstone (GO205)', detail: 'Containers, CI/CD pipeline, VPS deployment, secrets management.' },
  { key: 'm6-v1', label: 'M6 — Capstone v1.0 (GO206)', detail: 'Structured logging, metrics, tracing, load test, hardening pass.' },
  { key: 'week26-defence', label: 'Week 26 — Capstone defence', detail: 'Live demo and defence against the production-readiness checklist; capstone must score at least 75%.' },
];

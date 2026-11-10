#!/usr/bin/env node
/**
 * Extracts the curriculum data for the platform from the approved Phase 2
 * course outlines (and canonical course-map facts from the Master Plan).
 *
 *   node scripts/extract-curriculum.mjs
 *
 * Reads:  ~/workspace/projects/go-backend-curriculum/deliverables/outlines/*.md
 * Writes: src/data/curriculum.json
 */
import { readdirSync, readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import os from 'node:os';

const projectRoot = join(dirname(fileURLToPath(import.meta.url)), '..');
const outlinesDir = join(
  os.homedir(),
  'workspace/projects/go-backend-curriculum/deliverables/outlines',
);
const outFile = join(projectRoot, 'src/data/curriculum.json');

// Canonical course map — Master Plan (00-Master-Plan.md) Section 1.
// code: [title, semester, block, slot, prerequisites, one-line topics]
const COURSE_MAP = {
  GO101: ['Go Language Fundamentals', 1, 1, 'A', [], 'Toolchain, modules, types, control flow, functions, slices, maps, structs, pointers, memory-model basics.'],
  GO102: ['Backend Engineering Foundations', 1, 1, 'B', [], 'Linux CLI, Git/GitHub, networking (TCP/IP, DNS, TLS), HTTP deep dive, JSON and data formats, how the web works.'],
  GO103: ['Idiomatic Go', 1, 2, 'A', ['GO101'], 'Interfaces, composition, embedding, error handling, generics, packages, and a standard-library tour.'],
  GO104: ['Testing, Debugging and Code Quality', 1, 2, 'B', ['GO101'], 'The testing package, table tests, mocks/fakes, benchmarks, fuzzing, race detector, delve, golangci-lint, code-review habits.'],
  GO105: ['Concurrency in Go', 1, 3, 'A', ['GO103'], 'Goroutines, channels, select, sync, context, worker pools, pipelines, fan-in/fan-out, leaks and races.'],
  GO106: ['HTTP Services with Go', 1, 3, 'B', ['GO102', 'GO103'], 'net/http, Go 1.22+ ServeMux routing, middleware, JSON APIs, Gin, error handling, file-based persistence.'],
  GO201: ['Databases and Data Access', 2, 4, 'A', ['GO106'], 'Relational modelling, SQL, PostgreSQL, database/sql, pgx, sqlc, migrations, transactions, indexing, Redis caching.'],
  GO202: ['API Design, Authentication and Security', 2, 4, 'B', ['GO106'], 'REST best practice, OpenAPI, pagination, versioning, JWT, sessions, OAuth2 basics, OWASP Top 10, rate limiting, validation.'],
  GO203: ['Software Architecture in Go', 2, 5, 'A', ['GO104', 'GO106'], 'Project layout, clean/hexagonal architecture, dependency injection, configuration, domain modelling, repository/service patterns.'],
  GO204: ['Distributed Systems and Messaging', 2, 5, 'B', ['GO105', 'GO201'], 'gRPC, Protobuf, queues (NATS/RabbitMQ; Kafka conceptual), background jobs, idempotency, retries, monolith vs microservices.'],
  GO205: ['DevOps for Go Backends', 2, 6, 'A', ['GO102', 'GO106'], 'Docker, Compose, GitHub Actions CI/CD, cloud/VPS deployment, Kubernetes fundamentals, secrets and configuration management.'],
  GO206: ['Observability, Performance and Reliability', 2, 6, 'B', ['GO104', 'GO204'], 'log/slog, Prometheus, OpenTelemetry, pprof, load testing, graceful shutdown, circuit breakers, capstone hardening.'],
};

function cleanTitle(raw) {
  return raw
    .replace(/\*\*/g, '')
    .replace(/`/g, '')
    .replace(/⚠/g, '')
    .replace(/\s+/g, ' ')
    .replace(/\s*\((?:\d+\s*min[^)]*)\)\s*$/i, '')
    .trim();
}

/** Find the body of a numbered top-level section, e.g. sectionBody(md, 4) -> text of "## 4. ..." up to "## 5." */
function sectionBody(md, num) {
  const lines = md.split('\n');
  const startRe = new RegExp(`^##\\s+${num}\\.\\s`);
  const anyRe = /^##\s+\d+\.\s/;
  let start = -1;
  let end = lines.length;
  for (let i = 0; i < lines.length; i++) {
    if (start === -1 && startRe.test(lines[i])) start = i;
    else if (start !== -1 && anyRe.test(lines[i])) { end = i; break; }
  }
  if (start === -1) return '';
  return lines.slice(start + 1, end).join('\n');
}

function extractDescription(md, fallbackTopics) {
  const body = sectionBody(md, 2);
  if (body) {
    // Preferred: the paragraph following a bold "Description." / "Description:" lead-in.
    const m = body.match(/\*\*Description\.?\*\*:?\s*([\s\S]*?)(?=\n\s*\n|\*\*Rationale)/);
    if (m) {
      const text = m[1].replace(/\s+/g, ' ').replace(/\*\*/g, '').trim();
      if (text.length > 80) return text;
    }
    // Fallback: first substantial paragraph of the section.
    const paras = body.split(/\n\s*\n/).map((p) => p.replace(/\s+/g, ' ').replace(/\*\*/g, '').trim())
      .filter((p) => p.length > 80 && !p.startsWith('|') && !p.startsWith('#'));
    if (paras.length) return paras[0].replace(/^Description:?\s*/i, '');
  }
  return fallbackTopics;
}

function extractOutcomes(md) {
  const body = sectionBody(md, 4);
  const outcomes = [];
  if (!body) return outcomes;
  // Table rows: | LO1 | outcome text | EO1, EO7 |
  for (const line of body.split('\n')) {
    const m = line.match(/^\|\s*LO(\d+)\s*\|\s*(.+?)\s*\|\s*(.+?)\s*\|\s*$/);
    if (m) {
      const eos = [...m[3].matchAll(/EO\d{1,2}/g)].map((x) => x[0]);
      outcomes.push({
        id: `LO${m[1]}`,
        text: m[2].replace(/\*\*/g, '').replace(/`/g, '').trim(),
        mapsTo: [...new Set(eos)],
      });
    }
  }
  if (outcomes.length) return outcomes;
  // Numbered-list form: "1. **Design** ... *(EO3)*" or "1. **Design** ... **[EO10, supporting EO4]**"
  for (const line of body.split('\n')) {
    const m = line.match(/^\d+\.\s+(.+)$/);
    if (!m) continue;
    let text = m[1];
    const eos = [...text.matchAll(/EO\d{1,2}/g)].map((x) => x[0]);
    if (!eos.length) continue;
    text = text
      .replace(/\*\*\[[^\]]*EO[^\]]*\]\*\*/g, '')
      .replace(/\*\([^)]*EO[^)]*\)\*/g, '')
      .replace(/\*\*/g, '')
      .replace(/\s+/g, ' ')
      .trim();
    if (text.length > 20) {
      outcomes.push({ id: `LO${outcomes.length + 1}`, text, mapsTo: [...new Set(eos)] });
    }
  }
  if (outcomes.length) return outcomes;
  // Fallback: bullet form "- **LO1** — text (EO1)"
  for (const line of body.split('\n')) {
    const m = line.match(/^[-*]\s+\*\*LO(\d+)\*\*\s*[—–:-]?\s*(.+)$/);
    if (m) {
      const eos = [...m[2].matchAll(/EO\d{1,2}/g)].map((x) => x[0]);
      outcomes.push({
        id: `LO${m[1]}`,
        text: m[2].replace(/\(EO[\d,\s()a-z]*\)/gi, '').replace(/\*\*/g, '').trim(),
        mapsTo: [...new Set(eos)],
      });
    }
  }
  return outcomes;
}

function extractSessions(md, code, log) {
  const found = new Map(); // sessionNo -> {title, line}
  const patterns = [
    /^#{2,4}\s+Session\s+(\d{1,2})\s*[—–:-]\s*(.+?)\s*$/,          // #### Session 1 — Title
    /^\*\*Session\s+(\d{1,2})\s*[—–:-]\s*(.+?)\*\*/,               // **Session 1 — Title** (may trail markers)
    /^\|\s*Session\s+(\d{1,2})\s*\|\s*(.+?)\s*\|/,                  // | Session 1 | Title |
    /^[-*]\s+\*\*Session\s+(\d{1,2})\s*[—–:-]\s*(.+?)\*\*/,        // - **Session 1 — Title**
  ];
  const lines = md.split('\n');
  lines.forEach((line, idx) => {
    for (const re of patterns) {
      const m = line.match(re);
      if (m) {
        const n = parseInt(m[1], 10);
        const title = cleanTitle(m[2]);
        if (n >= 1 && n <= 24 && title && !found.has(n)) found.set(n, { title, line: idx });
        break;
      }
    }
  });

  // Fallback for any missing session: look for "Session N" mentions and take the
  // topic text that follows on the same or the next two lines.
  for (let n = 1; n <= 24; n++) {
    if (found.has(n)) continue;
    const mention = new RegExp(`Session\\s+${n}\\b[^\\n]{0,160}`, '');
    for (let i = 0; i < lines.length; i++) {
      const m = lines[i].match(mention);
      if (m) {
        let candidate = m[0].replace(new RegExp(`^.*Session\\s+${n}\\b\\s*[—–:-]?\\s*`, ''), '').trim();
        if (candidate.length < 8 && lines[i + 1]) candidate = lines[i + 1].replace(/^[-*#\s]+/, '').trim();
        candidate = cleanTitle(candidate).replace(/\|.*$/, '').trim();
        if (candidate.length >= 8) {
          found.set(n, { title: candidate, line: i });
          log.push(`${code}: Session ${n} title recovered via fallback mention search: "${candidate}"`);
          break;
        }
      }
    }
  }
  return found;
}

const log = [];
const courses = [];
const files = readdirSync(outlinesDir).filter((f) => f.endsWith('.md')).sort();

for (const file of files) {
  const code = file.slice(0, 5);
  const meta = COURSE_MAP[code];
  if (!meta) { log.push(`SKIP ${file}: no course-map entry`); continue; }
  const md = readFileSync(join(outlinesDir, file), 'utf8');
  const [title, semester, block, slot, prerequisites, topics] = meta;
  const sessionsMap = extractSessions(md, code, log);
  const sessions = [];
  for (let n = 1; n <= 24; n++) {
    const s = sessionsMap.get(n);
    sessions.push({ no: n, title: s ? s.title : '' });
    if (!s) log.push(`${code}: WARNING no title found for Session ${n}`);
  }
  courses.push({
    code,
    title,
    semester,
    block,
    slot,
    prerequisites,
    hours: 48,
    topics,
    description: extractDescription(md, topics),
    outcomes: extractOutcomes(md),
    sessions,
    outlineMarkdown: md,
  });
  console.log(`${code}: sessions=${sessions.filter((s) => s.title).length}/24 outcomes=${courses[courses.length - 1].outcomes.length}`);
}

courses.sort((a, b) => a.code.localeCompare(b.code));
mkdirSync(dirname(outFile), { recursive: true });
writeFileSync(outFile, JSON.stringify({ courses }, null, 2));
console.log(`\nWrote ${outFile} with ${courses.length} courses.`);
if (log.length) {
  console.log('\nExtraction notes:');
  for (const line of log) console.log(' -', line);
} else {
  console.log('No fallbacks or warnings — every session title came from a session heading.');
}

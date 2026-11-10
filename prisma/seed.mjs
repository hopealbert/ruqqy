// Seed: (1) the admin account from env, (2) the flagship programme, (3) the
// curriculum catalogue imported INSERT-MISSING-ONLY — re-running this never
// overwrites content (or prices) an admin has edited in the app.
// Run with: npm run db:seed
import { PrismaClient } from '@prisma/client';
import bcrypt from 'bcryptjs';
import { readFileSync, existsSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..');
const prisma = new PrismaClient();

const readJson = (p) => JSON.parse(readFileSync(path.join(root, p), 'utf8'));
const readText = (p) => readFileSync(path.join(root, p), 'utf8');

async function seedAdmin() {
  const username = process.env.ADMIN_USERNAME;
  const password = process.env.ADMIN_PASSWORD;
  if (!username || !password) {
    throw new Error('ADMIN_USERNAME and ADMIN_PASSWORD must be set to seed the admin account.');
  }
  const email = (process.env.ADMIN_EMAIL || 'admin@example.local').toLowerCase();
  const passwordHash = await bcrypt.hash(password, 12);
  const existing = await prisma.user.findFirst({ where: { OR: [{ username }, { email }] } });
  if (existing) {
    await prisma.user.update({
      where: { id: existing.id },
      data: { username, email, passwordHash, role: 'ADMIN', access: true },
    });
    console.log(`Admin ensured (updated): ${username}`);
  } else {
    await prisma.user.create({
      data: { name: 'Administrator', username, email, passwordHash, role: 'ADMIN', access: true },
    });
    console.log(`Admin created: ${username}`);
  }
}

const DOC_DEFS = [
  { file: 'overview.md', kind: 'overview', title: 'Course overview', ordering: 0 },
  { file: 'quizzes.md', kind: 'quizzes', title: 'Checkpoint quizzes', ordering: 1 },
  { file: 'project.md', kind: 'project', title: 'Course project', ordering: 2 },
  { file: 'exam.md', kind: 'exam', title: 'Final exam & marking scheme', ordering: 3 },
  { file: 'appendices.md', kind: 'appendices', title: 'Appendices & exercise solutions', ordering: 4 },
];

// The flagship programme. Its 12 modules (GO101–GO206) are the curriculum
// imported below; the programme is the sellable unit (one price, one
// enrolment). Insert-missing-only: an existing programme row — including an
// admin-edited title or price — is never touched.
async function seedProgramme() {
  const existing = await prisma.programme.findUnique({ where: { slug: 'go-backend-development' } });
  if (existing) return existing;
  const programme = await prisma.programme.create({
    data: {
      slug: 'go-backend-development',
      title: 'Go Backend Development',
      description:
        'The flagship programme: a complete six-month curriculum that takes experienced developers to production-ready Go backend engineering, across twelve modules from language fundamentals to observability and reliability.',
      price: 0,
      published: true,
      ordering: 1,
    },
  });
  console.log('Programme created: Go Backend Development');
  return programme;
}

async function seedContent(programme) {
  const curriculum = readJson('src/data/curriculum.json').courses;
  const videos = readJson('src/data/videos.json');
  let newCourses = 0, newLessons = 0, newDocs = 0;

  for (const [index, meta] of curriculum.entries()) {
    const slug = meta.code.toLowerCase();
    let course = await prisma.course.findUnique({ where: { code: meta.code } });
    if (!course) {
      course = await prisma.course.create({
        data: {
          code: meta.code,
          slug,
          title: meta.title,
          description: meta.description || '',
          topics: meta.topics || '',
          semester: meta.semester,
          block: meta.block,
          slot: meta.slot || 'A',
          ordering: index + 1,
          programmeId: programme.id,
          published: true,
        },
      });
      newCourses++;
    }
    const existingLessons = new Set(
      (await prisma.lesson.findMany({ where: { courseId: course.id }, select: { number: true } })).map((l) => l.number),
    );
    for (const s of meta.sessions) {
      if (existingLessons.has(s.no)) continue;
      const bodyPath = `content/courses/${meta.code}/session-${String(s.no).padStart(2, "0")}.md`;
      const body = existsSync(path.join(root, bodyPath)) ? readText(bodyPath) : '';
      await prisma.lesson.create({
        data: {
          courseId: course.id,
          number: s.no,
          title: s.title,
          body,
          videos: (videos[meta.code] && videos[meta.code][String(s.no)]) || [],
          published: true,
        },
      });
      newLessons++;
    }
    const existingDocs = new Set(
      (await prisma.courseDocument.findMany({ where: { courseId: course.id }, select: { kind: true } })).map((d) => d.kind),
    );
    for (const def of DOC_DEFS) {
      if (existingDocs.has(def.kind)) continue;
      const docPath = `content/courses/${meta.code}/${def.file}`;
      if (!existsSync(path.join(root, docPath))) continue;
      await prisma.courseDocument.create({
        data: { courseId: course.id, kind: def.kind, title: def.title, body: readText(docPath), ordering: def.ordering, published: true },
      });
      newDocs++;
    }
  }
  console.log(`Content import: ${newCourses} new courses, ${newLessons} new lessons, ${newDocs} new documents (existing rows untouched).`);
}

async function main() {
  await seedAdmin();
  const programme = await seedProgramme();
  await seedContent(programme);
}

main()
  .then(() => prisma.$disconnect())
  .catch(async (e) => {
    console.error(e);
    await prisma.$disconnect();
    process.exit(1);
  });

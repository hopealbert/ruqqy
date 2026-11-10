import fs from 'node:fs';
import path from 'node:path';
import { prisma } from '@/lib/prisma';

// Catalogue reads come from the database (admin-editable). Course and lesson
// pages are statically generated from these queries and revalidated when an
// admin edits content (see the admin content actions).
//
// Structure: Programme (the product a learner buys) → Course (a module
// inside it) → Lesson. Modules are never priced or gated individually.

const publishedLessons = {
  where: { published: true },
  select: { id: true, number: true, title: true },
  orderBy: { number: 'asc' as const },
};

/** Published programmes with their published modules and lessons, in order. */
export async function getPublishedProgrammes() {
  return prisma.programme.findMany({
    where: { published: true },
    orderBy: { ordering: 'asc' },
    include: {
      courses: {
        where: { published: true },
        orderBy: { ordering: 'asc' },
        include: { lessons: publishedLessons },
      },
    },
  });
}

export async function getProgrammeBySlug(slug: string) {
  return prisma.programme.findFirst({
    where: { slug, published: true },
    include: {
      courses: {
        where: { published: true },
        orderBy: { ordering: 'asc' },
        include: { lessons: publishedLessons },
      },
    },
  });
}

export async function getPublishedCourses() {
  return prisma.course.findMany({
    where: { published: true },
    orderBy: { ordering: 'asc' },
    include: {
      programme: { select: { id: true, slug: true, title: true } },
      lessons: {
        where: { published: true },
        select: { id: true, number: true, title: true },
        orderBy: { number: 'asc' },
      },
    },
  });
}

export async function getCourseBySlug(slug: string) {
  return prisma.course.findFirst({
    where: { slug, published: true },
    include: {
      programme: { select: { id: true, slug: true, title: true, price: true, published: true } },
      lessons: {
        where: { published: true },
        select: { id: true, number: true, title: true },
        orderBy: { number: 'asc' },
      },
      documents: {
        where: { published: true },
        select: { id: true, kind: true, title: true },
        orderBy: { ordering: 'asc' },
      },
    },
  });
}

export async function getLesson(courseSlug: string, number: number) {
  return prisma.lesson.findFirst({
    where: { number, published: true, course: { slug: courseSlug, published: true } },
    include: { course: { select: { id: true, code: true, slug: true, title: true, programmeId: true } } },
  });
}

export async function getLessonNeighbours(courseId: string, number: number) {
  const [prev, next] = await Promise.all([
    prisma.lesson.findFirst({
      where: { courseId, number: number - 1, published: true },
      select: { number: true, title: true },
    }),
    prisma.lesson.findFirst({
      where: { courseId, number: number + 1, published: true },
      select: { number: true, title: true },
    }),
  ]);
  return { prev, next };
}

export async function getCourseDocument(courseSlug: string, kind: string) {
  return prisma.courseDocument.findFirst({
    where: { kind, published: true, course: { slug: courseSlug, published: true } },
    include: { course: { select: { code: true, slug: true, title: true } } },
  });
}

export async function getStaticLessonParams() {
  const lessons = await prisma.lesson.findMany({
    where: { published: true, course: { published: true } },
    select: { number: true, course: { select: { slug: true } } },
  });
  return lessons.map((l) => ({ code: l.course.slug, n: String(l.number) }));
}

export async function getCatalogueTotals() {
  const [programmes, courses, lessons] = await Promise.all([
    prisma.programme.count({ where: { published: true } }),
    prisma.course.count({ where: { published: true } }),
    prisma.lesson.count({ where: { published: true, course: { published: true } } }),
  ]);
  return { programmes, courses, lessons };
}

// --- Programme documents (static files under content/programme) --------------

export const PROGRAMME_DOCS: Record<string, { title: string; file: string }> = {
  'master-plan': { title: 'Master Plan', file: 'master-plan.md' },
  outlines: { title: 'Course Outlines', file: 'outlines.md' },
  'study-calendar': { title: 'Study Calendar', file: 'study-calendar.md' },
  'capstone-brief': { title: 'Capstone Brief', file: 'capstone-brief.md' },
  'video-index': { title: 'Video Index', file: 'video-index.md' },
  readme: { title: 'Programme README', file: 'readme.md' },
};

export function getProgrammeDoc(slug: string): { title: string; body: string } | null {
  const doc = PROGRAMME_DOCS[slug];
  if (!doc) return null;
  const file = path.join(process.cwd(), 'content/programme', doc.file);
  if (!fs.existsSync(file)) return null;
  return { title: doc.title, body: fs.readFileSync(file, 'utf8') };
}

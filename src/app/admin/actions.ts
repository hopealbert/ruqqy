'use server';

import { revalidatePath } from 'next/cache';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { setCurrency } from '@/lib/payments';
import { capiConfigured, pixelConfigured } from '@/lib/meta';
import {
  PERMISSION,
  canCreateProgramme,
  canManageCourse,
  canManagePricing,
  canManageProgramme,
  canManageSettings,
  canManageUsers,
  getViewer,
  summariseGrants,
  type Viewer,
} from '@/lib/permissions';
import { recordEvent } from '@/lib/events';

// --- Authorisation helpers -------------------------------------------------
// role ADMIN is the super admin (everything). Staff act only within their
// StaffPermission grants; every check below runs server-side per action.

async function requireViewer(): Promise<Viewer> {
  const session = await auth();
  if (!session?.user) throw new Error('Not signed in');
  const viewer = await getViewer(session.user);
  if (!viewer || !viewer.staff) throw new Error('Staff only');
  return viewer;
}

async function requireSuperAdmin(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!viewer.superAdmin) throw new Error('Super admin only');
  return viewer;
}

async function requireUsers(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManageUsers(viewer)) throw new Error('Missing the manage-users grant.');
  return viewer;
}

async function requirePricing(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManagePricing(viewer)) throw new Error('Missing the manage-pricing grant.');
  return viewer;
}

/** Content scope is granted per programme; a module is in scope when its
 *  programme is. Every content action resolves through this check. */
async function requireCourse(courseId: string): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!(await canManageCourse(viewer, courseId))) throw new Error('That module is outside your granted programmes.');
  return viewer;
}

async function requireProgramme(programmeId: string): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canManageProgramme(viewer, programmeId)) throw new Error('That programme is outside your granted scope.');
  return viewer;
}

async function requireProgrammeCreation(): Promise<Viewer> {
  const viewer = await requireViewer();
  if (!canCreateProgramme(viewer)) throw new Error('Creating a programme or module needs the all-programmes grant.');
  return viewer;
}

/** Staff with MANAGE_USERS may not touch super-admin accounts. */
async function guardTargetNotSuperAdmin(viewer: Viewer, targetId: string) {
  if (viewer.superAdmin) return;
  const target = await prisma.user.findUnique({ where: { id: targetId }, select: { role: true } });
  if (target?.role === 'ADMIN') throw new Error('Staff cannot modify super-admin accounts.');
}

export async function metaStatus() {
  const viewer = await requireViewer();
  if (!canManageSettings(viewer)) throw new Error('Missing the manage-settings grant.');
  return { pixelConfigured: pixelConfigured(), capiConfigured: capiConfigured() };
}

// ---------- Users ----------

async function adminCount() {
  return prisma.user.count({ where: { role: 'ADMIN' } });
}

export async function setUserRole(formData: FormData) {
  // Role changes are super-admin only — staff can never promote or demote.
  const me = await requireSuperAdmin();
  const id = String(formData.get('userId'));
  const role = String(formData.get('role')) === 'ADMIN' ? 'ADMIN' : 'USER';
  if (role === 'USER') {
    const target = await prisma.user.findUnique({ where: { id } });
    if (target?.role === 'ADMIN' && (await adminCount()) <= 1) throw new Error('Cannot demote the last admin.');
    if (id === me.id) throw new Error('You cannot demote yourself.');
  }
  await prisma.user.update({ where: { id }, data: { role } });
  revalidatePath('/admin/users');
  revalidatePath(`/admin/users/${id}`);
}

export async function setUserAccess(formData: FormData) {
  const viewer = await requireUsers();
  const id = String(formData.get('userId'));
  await guardTargetNotSuperAdmin(viewer, id);
  const access = String(formData.get('access')) === 'true';
  await prisma.user.update({ where: { id }, data: { access } });
  revalidatePath('/admin/users');
  revalidatePath(`/admin/users/${id}`);
}

export async function resetUserProgress(formData: FormData) {
  const viewer = await requireUsers();
  const id = String(formData.get('userId'));
  await guardTargetNotSuperAdmin(viewer, id);
  await prisma.$transaction([
    prisma.sessionProgress.deleteMany({ where: { userId: id } }),
    prisma.courseScore.deleteMany({ where: { userId: id } }),
    prisma.milestoneProgress.deleteMany({ where: { userId: id } }),
  ]);
  revalidatePath(`/admin/users/${id}`);
}

export async function deleteUser(formData: FormData) {
  const me = await requireUsers();
  const id = String(formData.get('userId'));
  await guardTargetNotSuperAdmin(me, id);
  if (id === me.id) throw new Error('You cannot delete your own account.');
  const target = await prisma.user.findUnique({ where: { id } });
  if (target?.role === 'ADMIN' && (await adminCount()) <= 1) throw new Error('Cannot delete the last admin.');
  await prisma.user.delete({ where: { id } });
  redirect('/admin/users');
}

// ---------- Staff permissions (super admin only) ----------

export async function setStaffPermissions(formData: FormData) {
  const me = await requireSuperAdmin();
  const targetId = String(formData.get('userId') || '');
  const target = await prisma.user.findUnique({ where: { id: targetId }, select: { id: true, role: true } });
  if (!target) throw new Error('User not found.');
  if (target.role === 'ADMIN') throw new Error('Super admins already have full access; permissions apply to staff accounts.');

  const simpleKeys = [
    PERMISSION.MANAGE_USERS,
    PERMISSION.MANAGE_PRICING,
    PERMISSION.MANAGE_SETTINGS,
    PERMISSION.DEV_BACKEND,
    PERMISSION.DEV_FRONTEND,
  ] as const;
  const rows: { userId: string; permission: string; programmeId: string | null }[] = [];
  for (const key of simpleKeys) {
    if (formData.get(`perm_${key}`) === 'on') rows.push({ userId: targetId, permission: key, programmeId: null });
  }
  if (formData.get('programmes_all') === 'on') {
    rows.push({ userId: targetId, permission: PERMISSION.MANAGE_COURSES, programmeId: null });
  } else {
    for (const raw of formData.getAll('programmeIds')) {
      const programmeId = String(raw);
      const programme = await prisma.programme.findUnique({ where: { id: programmeId }, select: { id: true } });
      if (programme) rows.push({ userId: targetId, permission: PERMISSION.MANAGE_COURSES, programmeId });
    }
  }

  // Replace semantics: the saved set is exactly what was ticked.
  await prisma.$transaction([
    prisma.staffPermission.deleteMany({ where: { userId: targetId } }),
    ...(rows.length ? [prisma.staffPermission.createMany({ data: rows })] : []),
  ]);

  const programmes = await prisma.programme.findMany({ select: { id: true, title: true } });
  const titleById = new Map(programmes.map((p) => [p.id, p.title]));
  await recordEvent(targetId, 'PERMISSIONS_CHANGED', {
    targetUserId: targetId,
    byUserId: me.id,
    grants: summariseGrants(rows, titleById),
  });
  revalidatePath('/admin/users');
  revalidatePath(`/admin/users/${targetId}`);
}

// ---------- Content: programmes ----------

function slugify(input: string): string {
  return input.toLowerCase().trim().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
}

export async function createProgramme(formData: FormData) {
  await requireProgrammeCreation();
  const title = String(formData.get('title') || '').trim();
  if (!title) throw new Error('Title is required.');
  const slug = slugify(String(formData.get('slug') || title));
  if (!slug) throw new Error('Title must produce a valid slug.');
  const clash = await prisma.programme.findUnique({ where: { slug }, select: { id: true } });
  if (clash) throw new Error('A programme with that slug already exists.');
  const max = await prisma.programme.aggregate({ _max: { ordering: true } });
  const programme = await prisma.programme.create({
    data: {
      slug,
      title,
      description: String(formData.get('description') || '').trim(),
      ordering: (max._max.ordering ?? 0) + 1,
      published: formData.get('published') === 'on',
    },
  });
  revalidatePath('/admin/content');
  revalidatePath('/');
  redirect(`/admin/content/programmes/${programme.id}`);
}

export async function updateProgramme(formData: FormData) {
  const id = String(formData.get('programmeId'));
  await requireProgramme(id);
  const existing = await prisma.programme.findUnique({ where: { id } });
  if (!existing) throw new Error('Programme not found.');
  const slug = slugify(String(formData.get('slug') || existing.slug));
  await prisma.programme.update({
    where: { id },
    data: {
      title: String(formData.get('title') || existing.title).trim(),
      slug,
      description: String(formData.get('description') ?? existing.description),
      ordering: Number(formData.get('ordering') ?? existing.ordering),
      published: formData.get('published') === 'on',
    },
  });
  revalidatePath('/admin/content');
  revalidatePath('/', 'layout');
  revalidatePath('/dashboard');
}

export async function deleteProgramme(formData: FormData) {
  const id = String(formData.get('programmeId'));
  await requireProgramme(id);
  const programme = await prisma.programme.findUnique({
    where: { id },
    include: { _count: { select: { courses: true, orders: true } } },
  });
  if (!programme) throw new Error('Programme not found.');
  if (programme._count.courses > 0)
    throw new Error('This programme still has modules. Reassign or delete its modules first.');
  if (programme._count.orders > 0)
    throw new Error('This programme has orders and cannot be deleted.');
  await prisma.programme.delete({ where: { id } });
  revalidatePath('/admin/content');
  revalidatePath('/', 'layout');
  redirect('/admin/content');
}

// ---------- Content: modules (courses) ----------

export async function createCourse(formData: FormData) {
  await requireProgrammeCreation();
  const programmeId = String(formData.get('programmeId') || '');
  const programme = await prisma.programme.findUnique({ where: { id: programmeId }, select: { id: true } });
  if (!programme) throw new Error('Choose the programme this module belongs to.');
  const code = String(formData.get('code') || '').trim().toUpperCase();
  const title = String(formData.get('title') || '').trim();
  if (!code || !title) throw new Error('Code and title are required.');
  const max = await prisma.course.aggregate({ _max: { ordering: true } });
  const course = await prisma.course.create({
    data: {
      code,
      slug: slugify(code),
      title,
      description: String(formData.get('description') || '').trim(),
      topics: String(formData.get('topics') || '').trim(),
      semester: Number(formData.get('semester') || 1),
      block: Number(formData.get('block') || 1),
      slot: String(formData.get('slot') || 'A'),
      ordering: (max._max.ordering ?? 0) + 1,
      programmeId: programme.id,
      published: formData.get('published') === 'on',
    },
  });
  revalidatePath('/admin/content');
  revalidatePath('/');
  redirect(`/admin/content/${course.id}`);
}

export async function updateCourse(formData: FormData) {
  const id = String(formData.get('courseId'));
  const viewer = await requireCourse(id);
  const existing = await prisma.course.findUnique({ where: { id } });
  if (!existing) throw new Error('Course not found.');
  // Reassigning a module to another programme needs scope on BOTH programmes.
  const targetProgrammeId = String(formData.get('programmeId') || existing.programmeId);
  if (targetProgrammeId !== existing.programmeId && !canManageProgramme(viewer, targetProgrammeId)) {
    throw new Error('That programme is outside your granted scope.');
  }
  const slug = slugify(String(formData.get('slug') || existing.slug));
  await prisma.course.update({
    where: { id },
    data: {
      title: String(formData.get('title') || existing.title).trim(),
      slug,
      description: String(formData.get('description') ?? existing.description),
      topics: String(formData.get('topics') ?? existing.topics),
      semester: Number(formData.get('semester') || existing.semester),
      block: Number(formData.get('block') || existing.block),
      slot: String(formData.get('slot') || existing.slot),
      ordering: Number(formData.get('ordering') ?? existing.ordering),
      programmeId: targetProgrammeId,
      published: formData.get('published') === 'on',
    },
  });
  revalidatePath('/admin/content');
  revalidatePath('/', 'layout');
  revalidatePath(`/courses/${existing.slug}`);
  revalidatePath(`/courses/${slug}`);
}

export async function deleteCourse(formData: FormData) {
  const id = String(formData.get('courseId'));
  await requireCourse(id);
  const course = await prisma.course.findUnique({ where: { id } });
  await prisma.course.delete({ where: { id } });
  revalidatePath('/admin/content');
  revalidatePath('/', 'layout');
  if (course) revalidatePath(`/courses/${course.slug}`);
  redirect('/admin/content');
}

// ---------- Content: lessons ----------

export async function createLesson(formData: FormData) {
  const courseId = String(formData.get('courseId'));
  await requireCourse(courseId);
  const number = Number(formData.get('number'));
  const title = String(formData.get('title') || '').trim();
  if (!courseId || !Number.isFinite(number) || !title) throw new Error('Course, number and title are required.');
  const course = await prisma.course.findUnique({ where: { id: courseId } });
  const lesson = await prisma.lesson.create({
    data: {
      courseId,
      number,
      title,
      body: String(formData.get('body') || ''),
      published: formData.get('published') === 'on',
      videos: [],
    },
  });
  revalidatePath('/admin/content');
  if (course) {
    revalidatePath(`/courses/${course.slug}`);
    revalidatePath(`/courses/${course.slug}/sessions/${number}`);
  }
  redirect(`/admin/content/${courseId}/lessons/${lesson.id}`);
}

export async function updateLesson(formData: FormData) {
  const id = String(formData.get('lessonId'));
  const lesson = await prisma.lesson.findUnique({ where: { id }, include: { course: true } });
  if (!lesson) throw new Error('Lesson not found.');
  await requireCourse(lesson.courseId);
  let videos = lesson.videos;
  const videosRaw = String(formData.get('videos') ?? '');
  if (videosRaw.trim()) {
    try {
      const parsed = JSON.parse(videosRaw);
      if (Array.isArray(parsed)) videos = parsed;
    } catch {
      throw new Error('Videos must be valid JSON (an array).');
    }
  } else if (formData.get('clearVideos') === 'on') {
    videos = [];
  }
  const number = Number(formData.get('number') || lesson.number);
  await prisma.lesson.update({
    where: { id },
    data: {
      number,
      title: String(formData.get('title') || lesson.title).trim(),
      body: String(formData.get('body') ?? lesson.body),
      published: formData.get('published') === 'on',
      videos: videos as never,
    },
  });
  revalidatePath(`/admin/content/${lesson.courseId}`);
  revalidatePath(`/courses/${lesson.course.slug}`);
  revalidatePath(`/courses/${lesson.course.slug}/sessions/${lesson.number}`);
  revalidatePath(`/courses/${lesson.course.slug}/sessions/${number}`);
}

export async function deleteLesson(formData: FormData) {
  const id = String(formData.get('lessonId'));
  const lesson = await prisma.lesson.findUnique({ where: { id }, include: { course: true } });
  if (lesson) await requireCourse(lesson.courseId);
  await prisma.lesson.delete({ where: { id } });
  if (lesson) {
    revalidatePath(`/courses/${lesson.course.slug}`);
    revalidatePath(`/courses/${lesson.course.slug}/sessions/${lesson.number}`);
  }
  redirect(`/admin/content/${lesson?.courseId}`);
}

export async function moveLesson(formData: FormData) {
  const id = String(formData.get('lessonId'));
  const direction = String(formData.get('direction'));
  const lesson = await prisma.lesson.findUnique({ where: { id } });
  if (!lesson) return;
  await requireCourse(lesson.courseId);
  const swapWith = await prisma.lesson.findFirst({
    where: {
      courseId: lesson.courseId,
      number: direction === 'up' ? { lt: lesson.number } : { gt: lesson.number },
    },
    orderBy: { number: direction === 'up' ? 'desc' : 'asc' },
  });
  if (!swapWith) return;
  // Swap numbers via a temporary value to respect the unique constraint.
  await prisma.$transaction([
    prisma.lesson.update({ where: { id: lesson.id }, data: { number: -lesson.id.length - lesson.number } }),
    prisma.lesson.update({ where: { id: swapWith.id }, data: { number: lesson.number } }),
    prisma.lesson.update({ where: { id: lesson.id }, data: { number: swapWith.number } }),
  ]);
  revalidatePath(`/admin/content/${lesson.courseId}`);
}

// ---------- Content: course documents ----------

export async function updateDocument(formData: FormData) {
  const id = String(formData.get('docId'));
  const doc = await prisma.courseDocument.findUnique({ where: { id }, include: { course: true } });
  if (!doc) throw new Error('Document not found.');
  await requireCourse(doc.courseId);
  await prisma.courseDocument.update({
    where: { id },
    data: {
      title: String(formData.get('title') || doc.title).trim(),
      body: String(formData.get('body') ?? doc.body),
      published: formData.get('published') === 'on',
    },
  });
  revalidatePath(`/courses/${doc.course.slug}/materials/${doc.kind}`);
  revalidatePath(`/admin/content/${doc.courseId}`);
}

export async function createDocument(formData: FormData) {
  const courseId = String(formData.get('courseId'));
  await requireCourse(courseId);
  const kind = String(formData.get('kind') || '').trim();
  const title = String(formData.get('title') || '').trim();
  if (!kind || !title) throw new Error('Kind and title are required.');
  const course = await prisma.course.findUnique({ where: { id: courseId } });
  await prisma.courseDocument.create({
    data: { courseId, kind, title, body: String(formData.get('body') || ''), published: true },
  });
  revalidatePath(`/admin/content/${courseId}`);
  if (course) revalidatePath(`/courses/${course.slug}`);
}

export async function deleteDocument(formData: FormData) {
  const id = String(formData.get('docId'));
  const doc = await prisma.courseDocument.findUnique({ where: { id } });
  if (doc) await requireCourse(doc.courseId);
  await prisma.courseDocument.delete({ where: { id } });
  if (doc) revalidatePath(`/admin/content/${doc.courseId}`);
}

// ---------- Pricing & discounts ----------

export async function updateProgrammePrice(formData: FormData) {
  await requirePricing();
  const programmeId = String(formData.get('programmeId') || '');
  const price = Number(formData.get('price'));
  if (!programmeId) throw new Error('Programme is required.');
  if (!Number.isFinite(price) || price < 0) throw new Error('Price must be a number of 0 or more.');
  await prisma.programme.update({ where: { id: programmeId }, data: { price } });
  revalidatePath('/admin/pricing');
  revalidatePath('/dashboard');
  revalidatePath('/');
}

export async function updateCurrency(formData: FormData) {
  await requirePricing();
  const currency = String(formData.get('currency') || 'USD').toUpperCase().slice(0, 3);
  if (!/^[A-Z]{3}$/.test(currency)) throw new Error('Currency must be a 3-letter ISO code.');
  await setCurrency(currency);
  revalidatePath('/admin/pricing');
  revalidatePath('/');
}

export async function createDiscountCode(formData: FormData) {
  await requirePricing();
  const code = String(formData.get('code') || '').trim().toUpperCase();
  const type = String(formData.get('type')) === 'FIXED' ? 'FIXED' : 'PERCENT';
  const value = Number(formData.get('value'));
  if (!code || !Number.isFinite(value) || value <= 0) throw new Error('Code and a positive value are required.');
  if (type === 'PERCENT' && value > 100) throw new Error('A percentage discount cannot exceed 100.');
  const expiresRaw = String(formData.get('expiresAt') || '');
  const maxRaw = String(formData.get('maxRedemptions') || '');
  const programmeRaw = String(formData.get('programmeId') || '');
  let programmeId: string | null = null;
  if (programmeRaw) {
    const programme = await prisma.programme.findUnique({ where: { id: programmeRaw }, select: { id: true } });
    if (!programme) throw new Error('That programme does not exist.');
    programmeId = programme.id;
  }
  await prisma.discountCode.create({
    data: {
      code,
      type,
      value,
      programmeId,
      expiresAt: expiresRaw ? new Date(expiresRaw) : null,
      maxRedemptions: maxRaw ? Number(maxRaw) : null,
      active: true,
    },
  });
  revalidatePath('/admin/pricing');
}

export async function setDiscountActive(formData: FormData) {
  await requirePricing();
  const id = String(formData.get('discountId'));
  const active = String(formData.get('active')) === 'true';
  await prisma.discountCode.update({ where: { id }, data: { active } });
  revalidatePath('/admin/pricing');
}

export async function deleteDiscountCode(formData: FormData) {
  await requirePricing();
  const id = String(formData.get('discountId'));
  await prisma.discountCode.delete({ where: { id } });
  revalidatePath('/admin/pricing');
}

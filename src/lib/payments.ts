import { prisma } from '@/lib/prisma';

// Commerce: the sellable unit is a PROGRAMME ("Go Backend Development").
// One price (on the Programme row, admin-editable in /admin/pricing), one
// checkout, one enrolment — a completed order opens every module (course)
// inside the programme. Currency is a single global setting. The single
// charge seam is processCharge() — when a real payment processor is
// integrated, it is wired in there and nowhere else.

export async function getCurrency(): Promise<string> {
  const row = await prisma.setting.findUnique({ where: { key: 'programme_currency' } });
  return (row?.value || 'USD').toUpperCase();
}

export async function setCurrency(currency: string) {
  await prisma.setting.upsert({
    where: { key: 'programme_currency' },
    create: { key: 'programme_currency', value: currency.toUpperCase() },
    update: { value: currency.toUpperCase() },
  });
}

export interface ProgrammeForCheckout {
  id: string;
  slug: string;
  title: string;
  price: number; // major units
}

export async function getProgrammeForCheckout(slug: string): Promise<ProgrammeForCheckout | null> {
  const programme = await prisma.programme.findFirst({
    where: { slug, published: true },
    select: { id: true, slug: true, title: true, price: true },
  });
  if (!programme) return null;
  return { ...programme, price: Number(programme.price) };
}

export type DiscountCheck =
  | { ok: true; code: { id: string; code: string; type: 'PERCENT' | 'FIXED'; value: number }; discountAmount: number }
  | { ok: false; error: string };

export async function validateDiscount(codeRaw: string, subtotal: number, programmeId: string): Promise<DiscountCheck> {
  const code = codeRaw.trim().toUpperCase();
  if (!code) return { ok: false, error: 'Enter a discount code.' };
  const found = await prisma.discountCode.findUnique({ where: { code } });
  if (!found) return { ok: false, error: 'That discount code is not recognised.' };
  if (found.programmeId && found.programmeId !== programmeId)
    return { ok: false, error: 'That discount code is only valid for a different programme.' };
  if (!found.active) return { ok: false, error: 'That discount code is no longer active.' };
  if (found.expiresAt && found.expiresAt.getTime() < Date.now())
    return { ok: false, error: 'That discount code has expired.' };
  if (found.maxRedemptions !== null && found.redeemedCount >= found.maxRedemptions)
    return { ok: false, error: 'That discount code has reached its redemption limit.' };
  const discountAmount =
    found.type === 'PERCENT'
      ? Math.min(subtotal, (subtotal * found.value) / 100)
      : Math.min(subtotal, found.value);
  return {
    ok: true,
    code: { id: found.id, code: found.code, type: found.type, value: found.value },
    discountAmount: Math.round(discountAmount * 100) / 100,
  };
}

/** Totals are always recomputed server-side from the programme price + code. */
export async function computeTotals(programme: ProgrammeForCheckout, codeRaw?: string) {
  const currency = await getCurrency();
  const subtotal = programme.price;
  if (!codeRaw || !codeRaw.trim()) {
    return { subtotal, currency, discountAmount: 0, total: subtotal, discount: null as null | DiscountCheck & { ok: true } };
  }
  const check = await validateDiscount(codeRaw, subtotal, programme.id);
  if (!check.ok) return { subtotal, currency, discountAmount: 0, total: subtotal, discount: null, error: check.error };
  const total = Math.max(0, Math.round((subtotal - check.discountAmount) * 100) / 100);
  return { subtotal, currency, discountAmount: check.discountAmount, total, discount: check };
}

/**
 * THE payment seam. Today: a zero total needs no processor and succeeds at
 * once; a positive total cannot be charged until a processor is integrated.
 * Later: create/confirm the Stripe PaymentIntent here and return its result —
 * callers (checkout completion) do not change.
 */
export async function processCharge(input: {
  userId: string;
  total: number;
  currency: string;
}): Promise<{ ok: true } | { ok: false; error: string }> {
  if (input.total <= 0) return { ok: true };
  return {
    ok: false,
    error:
      'Online payment is not enabled yet. If you have a discount code that brings the total to zero, checkout will complete without payment.',
  };
}

type SessionUser = { id: string; role: string; access: boolean };

/** Platform-wide override: ADMIN role or the admin-granted access flag. */
export function hasPlatformOverride(user: SessionUser): boolean {
  return user.role === 'ADMIN' || user.access === true;
}

/**
 * Platform access for site-level areas (calendar, programme documents):
 * the override, or enrolment in at least one programme.
 */
export async function userHasAccess(user: SessionUser): Promise<boolean> {
  if (hasPlatformOverride(user)) return true;
  const order = await prisma.order.findFirst({
    where: { userId: user.id, status: 'COMPLETED' },
    select: { id: true },
  });
  return !!order;
}

/** Enrolment in one specific programme: override, or a completed order for it. */
export async function userEnrolledInProgramme(user: SessionUser, programmeId: string): Promise<boolean> {
  if (hasPlatformOverride(user)) return true;
  const order = await prisma.order.findFirst({
    where: { userId: user.id, programmeId, status: 'COMPLETED' },
    select: { id: true },
  });
  return !!order;
}

/**
 * Enrolment for one module (course): modules are never gated individually —
 * this resolves through the module's programme.
 */
export async function userEnrolledInCourse(user: SessionUser, courseId: string): Promise<boolean> {
  if (hasPlatformOverride(user)) return true;
  const course = await prisma.course.findUnique({ where: { id: courseId }, select: { programmeId: true } });
  if (!course) return false;
  return userEnrolledInProgramme(user, course.programmeId);
}

/** Programme ids the user has completed orders for. */
export async function getEnrolledProgrammeIds(userId: string): Promise<Set<string>> {
  const orders = await prisma.order.findMany({
    where: { userId, status: 'COMPLETED' },
    select: { programmeId: true },
    distinct: ['programmeId'],
  });
  return new Set(orders.map((o) => o.programmeId));
}

/**
 * Ids of every module (course) opened by the user's enrolments — i.e. all
 * modules of all enrolled programmes (empty for override-only users, whose
 * access does not come from orders).
 */
export async function getEnrolledCourseIds(userId: string): Promise<Set<string>> {
  const programmeIds = await getEnrolledProgrammeIds(userId);
  if (programmeIds.size === 0) return new Set();
  const courses = await prisma.course.findMany({
    where: { programmeId: { in: [...programmeIds] } },
    select: { id: true },
  });
  return new Set(courses.map((c) => c.id));
}

/**
 * Slugs of the modules opened by the user's programme enrolments — carried
 * in the JWT for the edge middleware gate, which cannot query the database.
 */
export async function getEnrolledCourseSlugs(userId: string): Promise<string[]> {
  const programmeIds = await getEnrolledProgrammeIds(userId);
  if (programmeIds.size === 0) return [];
  const courses = await prisma.course.findMany({
    where: { programmeId: { in: [...programmeIds] } },
    select: { slug: true },
  });
  return courses.map((c) => c.slug);
}

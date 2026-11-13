import { NextResponse } from 'next/server';
import { cookies } from 'next/headers';
import { auth } from '@/auth';
import { getPublishedProgrammes } from '@/lib/catalogue';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import {
  canAccessSystem,
  canManagePricing,
  canManageUsers,
  getViewer,
  hasAnyProgrammeScope,
} from '@/lib/permissions';
import { getUserProgress } from '@/lib/progress';
import { apiEnabled } from '@/lib/api/flags';
import { decodeJwtClaims, gatewayFetch } from '@/lib/api/client';
import { getResumeUrl, setAuthCookies } from '@/lib/api/auth';
import type { MeResponse } from '@/lib/api/types';

// Header data for the signed-in user: the resume URL for the Menu's
// "Continue Learning" item and the admin links this user's permissions
// allow — computed server-side from the real permission model, never
// guessed in the browser. Anonymous callers get a bare { signedIn: false }.

interface AdminItem {
  href: string;
  label: string;
}

// --- New path: identity /me + learning dashboard (API_ME flag) -------------
// Grants come from the access JWT's `grants` claim (identity loads them at
// token issue). Hiding a menu item is UX only; the services enforce.
// A refresh during this call is persisted here (route handlers can set
// cookies) so the rotated pair survives the next navigation.
async function newMe() {
  let me: MeResponse | null = null;
  try {
    const res = await gatewayFetch<MeResponse>('/api/v1/identity/me');
    me = res.data;
    if (res.refreshed) await setAuthCookies(res.refreshed);
  } catch (e) {
    if ((e as { status?: number })?.status === 401) return NextResponse.json({ signedIn: false });
    throw e;
  }
  if (!me) return NextResponse.json({ signedIn: false });
  const store = await cookies();
  const claims = decodeJwtClaims(store.get('access_token')?.value);
  const grants = claims?.grants ?? [];
  const has = (perm: string) => grants.some((g) => g.permission === perm);
  const hasCoursesScope = has('MANAGE_COURSES');

  let admin: AdminItem[] | null = null;
  if (me.staff || me.role === 'ADMIN') {
    admin = [{ href: '/admin', label: 'Overview' }];
    if (me.role === 'ADMIN' || has('MANAGE_USERS')) admin.push({ href: '/admin/users', label: 'Users' });
    if (me.role === 'ADMIN' || hasCoursesScope) admin.push({ href: '/admin/content', label: 'Content manager' });
    if (me.role === 'ADMIN' || has('MANAGE_PRICING')) admin.push({ href: '/admin/pricing', label: 'Pricing & discounts' });
    // MANAGE_SETTINGS holders can access /admin/system too (same rule as
    // the old path's canAccessSystem).
    if (me.role === 'ADMIN' || has('MANAGE_SETTINGS') || has('DEV_BACKEND') || has('DEV_FRONTEND')) {
      admin.push({ href: '/admin/system', label: 'System & activity' });
    }
  }

  const resumeUrl = await getResumeUrl();
  return NextResponse.json({
    signedIn: true,
    resumeUrl,
    admin,
    name: me.name,
    email: me.email,
  });
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldMe() {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ signedIn: false });
  const user = session.user;

  const viewer = await getViewer(user);
  let admin: { href: string; label: string }[] | null = null;
  if (viewer?.staff) {
    admin = [{ href: '/admin', label: 'Overview' }];
    if (canManageUsers(viewer)) admin.push({ href: '/admin/users', label: 'Users' });
    if (hasAnyProgrammeScope(viewer)) admin.push({ href: '/admin/content', label: 'Content manager' });
    if (canManagePricing(viewer)) admin.push({ href: '/admin/pricing', label: 'Pricing & discounts' });
    if (canAccessSystem(viewer)) admin.push({ href: '/admin/system', label: 'System & activity' });
  }

  let resumeUrl: string | null = null;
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

  return NextResponse.json({ signedIn: true, resumeUrl, admin });
}

export async function GET() {
  if (apiEnabled('ME')) return newMe();
  return oldMe();
}

// PATCH /api/me — update own profile name (identity PATCH /me).
export async function PATCH(req: Request) {
  const { name } = await req.json().catch(() => ({}));
  if (typeof name !== 'string' || !name.trim()) {
    return NextResponse.json({ error: 'Name is required.' }, { status: 400 });
  }
  try {
    const { data, refreshed } = await gatewayFetch<MeResponse>('/api/v1/identity/me', {
      method: 'PATCH',
      body: { name: name.trim() },
    });
    if (refreshed) await setAuthCookies(refreshed);
    return NextResponse.json({ ok: true, name: data.name });
  } catch (e) {
    const err = e as { status?: number; message?: string };
    return NextResponse.json(
      { error: err.message || 'Could not update your profile.' },
      { status: err.status || 500 },
    );
  }
}

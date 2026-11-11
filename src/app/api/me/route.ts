import { NextResponse } from 'next/server';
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

// Header data for the signed-in user: the resume URL for the Menu's
// "Continue Learning" item (the same next-incomplete-session logic the
// dashboard uses) and the admin links this user's permissions allow —
// computed server-side from the real permission model, never guessed in
// the browser. Anonymous callers get a bare { signedIn: false }.

export async function GET() {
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

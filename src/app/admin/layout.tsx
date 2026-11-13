import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import {
  canAccessSystem,
  canManagePricing,
  canManageUsers,
  getViewer,
  hasAnyProgrammeScope,
} from '@/lib/permissions';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';

export const dynamic = 'force-dynamic';

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  if (apiEnabled('ADMIN')) return <GoAdminLayout>{children}</GoAdminLayout>;
  return <LegacyAdminLayout>{children}</LegacyAdminLayout>;
}

// --- New path: viewer from the JWT grants claim -----------------------------
// A signed-in non-staff user gets the forbidden state (not a redirect):
// the API still enforces every admin call, the layout only shapes the UI.
async function GoAdminLayout({ children }: { children: React.ReactNode }) {
  const viewer = await getGoViewer();
  if (!viewer) redirect('/signin');
  if (!viewer.staff) {
    return (
      <div className="container">
        <h1>Admin</h1>
        <div className="notice" role="alert">
          <h2>You don&apos;t have access</h2>
          <p>This area is for academy staff. If you need access, ask a super admin to grant it.</p>
          <p><Link href="/dashboard" className="btn btn-primary">Back to your dashboard</Link></p>
        </div>
      </div>
    );
  }
  return (
    <div className="container">
      <div className="admin-head">
        <h1>Admin</h1>
        <nav className="admin-nav" aria-label="Admin">
          <Link href="/admin">Overview</Link>
          {canManageUsers(viewer) && <Link href="/admin/users">Users</Link>}
          {hasAnyProgrammeScope(viewer) && <Link href="/admin/content">Content</Link>}
          {canManagePricing(viewer) && <Link href="/admin/pricing">Pricing & discounts</Link>}
          {canAccessSystem(viewer) && <Link href="/admin/system">System</Link>}
        </nav>
      </div>
      {children}
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminLayout({ children }: { children: React.ReactNode }) {
  const session = await auth();
  if (!session?.user) redirect('/signin');
  const viewer = await getViewer(session.user);
  if (!viewer || !viewer.staff) redirect('/dashboard');
  return (
    <div className="container">
      <div className="admin-head">
        <h1>Admin</h1>
        <nav className="admin-nav" aria-label="Admin">
          <Link href="/admin">Overview</Link>
          {canManageUsers(viewer) && <Link href="/admin/users">Users</Link>}
          {hasAnyProgrammeScope(viewer) && <Link href="/admin/content">Content</Link>}
          {canManagePricing(viewer) && <Link href="/admin/pricing">Pricing & discounts</Link>}
          {canAccessSystem(viewer) && <Link href="/admin/system">System</Link>}
        </nav>
      </div>
      {children}
    </div>
  );
}

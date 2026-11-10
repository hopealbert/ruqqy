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

export const dynamic = 'force-dynamic';

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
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

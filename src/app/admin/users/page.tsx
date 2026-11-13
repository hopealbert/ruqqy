import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { canManageUsers, getViewer, summariseGrants } from '@/lib/permissions';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { listAdminUsers } from '@/lib/api/learning';

export const dynamic = 'force-dynamic';

export default async function AdminUsersPage({ searchParams }: { searchParams: Promise<{ q?: string }> }) {
  const { q } = await searchParams;
  if (apiEnabled('ADMIN_USERS')) return <GoAdminUsersPage />;
  return <LegacyAdminUsersPage query={(q || '').trim()} />;
}

// --- New path: identity user list -------------------------------------------
// Known gaps: the identity list has no search parameter and no per-user
// progress/order counts, so the Go path shows the first 100 users with
// role, access override and join date. Grants live on the detail page.
async function GoAdminUsersPage() {
  const viewer = await getGoViewer();
  if (!viewer || !canManageUsers(viewer)) redirect('/admin');
  const users = await listAdminUsers(100);
  return (
    <>
      <h2>Users</h2>
      <p className="form-note">
        Showing the first {users.length} users. Search is not available through the identity API yet — open a user to see their grants and activity.
      </p>
      <table className="table">
        <thead>
          <tr><th>User</th><th>Role</th><th>Access</th><th>Verified</th><th>Joined</th></tr>
        </thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>
                <Link href={`/admin/users/${u.id}`}>{u.name || u.email}</Link>
                <small className="cell-sub">{u.email}{u.username ? ` · @${u.username}` : ''}</small>
              </td>
              <td>{u.role}</td>
              <td>{u.access ? 'Enrolled/granted' : 'No access'}</td>
              <td>{u.email_verified_at ? 'Yes' : 'No'}</td>
              <td>{u.created_at.slice(0, 10)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {users.length === 0 && <p>No users match.</p>}
    </>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminUsersPage({ query }: { query: string }) {
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!canManageUsers(viewer)) redirect('/admin');
  const users = await prisma.user.findMany({
    where: query
      ? { OR: [{ email: { contains: query, mode: 'insensitive' } }, { name: { contains: query, mode: 'insensitive' } }, { username: { contains: query, mode: 'insensitive' } }] }
      : undefined,
    orderBy: { createdAt: 'asc' },
    include: {
      _count: { select: { progress: true, orders: { where: { status: 'COMPLETED' } } } },
      staffGrants: { select: { permission: true, programmeId: true } },
    },
  });
  const programmeRows = await prisma.programme.findMany({ select: { id: true, title: true } });
  const titleById = new Map(programmeRows.map((p) => [p.id, p.title]));
  return (
    <>
      <h2>Users</h2>
      <form method="get" className="search-row">
        <input type="search" name="q" defaultValue={query} placeholder="Search by email, name or username" aria-label="Search users" />
        <button type="submit" className="btn btn-secondary btn-sm">Search</button>
      </form>
      <table className="table">
        <thead>
          <tr><th>User</th><th>Role</th><th>Staff grants</th><th>Access</th><th>Sessions done</th><th>Orders</th><th>Joined</th></tr>
        </thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>
                <Link href={`/admin/users/${u.id}`}>{u.name || u.email}</Link>
                <small className="cell-sub">{u.email}{u.username ? ` · @${u.username}` : ''}</small>
              </td>
              <td>{u.role}</td>
              <td>{u.role === 'ADMIN' ? 'Super admin' : u.staffGrants.length ? summariseGrants(u.staffGrants, titleById).join(', ') : '—'}</td>
              <td>{u.access ? 'Enrolled/granted' : 'No access'}</td>
              <td>{u._count.progress}</td>
              <td>{u._count.orders}</td>
              <td>{u.createdAt.toISOString().slice(0, 10)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {users.length === 0 && <p>No users match.</p>}
    </>
  );
}

import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { setStaffPermissions, setUserAccess, setUserRole } from '../../actions';
import { deleteUser, resetUserProgress } from '../../actions';
import { PERMISSION, SIMPLE_PERMISSIONS, canManageUsers, getViewer, summariseGrants } from '@/lib/permissions';
import DeleteButton from '@/components/DeleteButton';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { getUserPermissions, listActivity, listAdminUsers } from '@/lib/api/learning';
import { listProgrammes } from '@/lib/api/catalogue';
import { setStaffPermissions as setStaffPermissionsGo, setUserAccess as setUserAccessGo, setUserRole as setUserRoleGo } from '../../go-actions';

export const dynamic = 'force-dynamic';

export default async function AdminUserDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (apiEnabled('ADMIN_USERS')) return <GoAdminUserDetailPage id={id} />;
  return <LegacyAdminUserDetailPage id={id} />;
}

// --- New path: identity user + grants + platform activity -------------------
// Known gaps: there is no GET-single-user endpoint (the user is found in
// the list, first 100), and no per-user scores/orders/progress endpoints,
// so those sections are omitted. Delete user and reset progress have no
// endpoints either — the buttons are not rendered in the Go path.
async function GoAdminUserDetailPage({ id }: { id: string }) {
  const viewer = await getGoViewer();
  if (!viewer || !canManageUsers(viewer)) redirect('/admin');
  const users = await listAdminUsers(100);
  const user = users.find((u) => u.id === id);
  if (!user) notFound();
  const [grants, activity, programmes] = await Promise.all([
    getUserPermissions(id),
    listActivity({ userId: id, limit: 30 }),
    listProgrammes(),
  ]);
  const titleById = new Map(programmes.map((p) => [p.id, p.title]));
  const targetIsSuper = user.role === 'ADMIN';
  const protectedTarget = targetIsSuper && !viewer.superAdmin;
  const grantSet = new Set(grants.map((g) => g.permission));
  const programmeGrantIds = new Set(grants.filter((g) => g.permission === PERMISSION.MANAGE_COURSES && g.programme_id).map((g) => g.programme_id));
  const programmesAll = grants.some((g) => g.permission === PERMISSION.MANAGE_COURSES && g.programme_id === null);
  return (
    <>
      <p className="crumb"><Link href="/admin/users">Users</Link> / {user.email}</p>
      <h2>{user.name || user.email}</h2>
      <dl className="totals">
        <div><dt>Email</dt><dd>{user.email}</dd></div>
        <div><dt>Username</dt><dd>{user.username || '—'}</dd></div>
        <div><dt>Role</dt><dd>{user.role}</dd></div>
        <div><dt>Email verified</dt><dd>{user.email_verified_at ? `Yes (${user.email_verified_at.slice(0, 10)})` : 'No'}</dd></div>
        <div><dt>Access override</dt><dd>{user.access ? 'Granted (all programmes)' : 'None'}</dd></div>
        <div><dt>Staff grants</dt><dd>{targetIsSuper ? 'Super admin — full control' : grants.length ? summariseGrants(grants.map((g) => ({ permission: g.permission, programmeId: g.programme_id })), titleById).join(', ') : 'None'}</dd></div>
      </dl>

      {protectedTarget && <p className="form-note">This is a super-admin account. Staff cannot modify it.</p>}
      {!protectedTarget && (<div className="admin-actions">
        {viewer.superAdmin && (<form action={setUserRoleGo}>
          <input type="hidden" name="userId" value={user.id} />
          <input type="hidden" name="role" value={user.role === 'ADMIN' ? 'USER' : 'ADMIN'} />
          <button type="submit" className="btn btn-secondary btn-sm">{user.role === 'ADMIN' ? 'Demote to user' : 'Promote to admin'}</button>
        </form>)}
        <form action={setUserAccessGo}>
          <input type="hidden" name="userId" value={user.id} />
          <input type="hidden" name="access" value={user.access ? 'false' : 'true'} />
          <button type="submit" className="btn btn-secondary btn-sm">{user.access ? 'Revoke access' : 'Grant access'}</button>
        </form>
      </div>)}
      {!protectedTarget && (
        <p className="form-note">Delete user and reset progress are not available through the API yet — there are no endpoints for them.</p>
      )}

      {viewer.superAdmin && !targetIsSuper && (
        <>
          <h3>Staff access</h3>
          <p className="form-note">
            Tick what this person may do in /admin. Saving replaces their grants with exactly
            what is ticked. Only a super admin can change grants. Content management is scoped
            per programme: pick “All programmes” or specific programmes — creating a new
            programme or module needs “All programmes”.
          </p>
          <form action={setStaffPermissionsGo} className="admin-form">
            <input type="hidden" name="userId" value={user.id} />
            {SIMPLE_PERMISSIONS.map((p) => (
              <label key={p.key} className="check">
                <input type="checkbox" name={`perm_${p.key}`} defaultChecked={grantSet.has(p.key)} />
                <span><strong>{p.label}</strong> — {p.hint}</span>
              </label>
            ))}
            <fieldset className="grant-fieldset">
              <legend><strong>Manage programmes</strong> — edit/update/delete modules, lessons and documents across every module of the granted programmes</legend>
              <label className="check">
                <input type="checkbox" name="programmes_all" defaultChecked={programmesAll} />
                <span>All programmes (also allows creating new programmes and modules)</span>
              </label>
              {programmes.map((p) => (
                <label key={p.id} className="check">
                  <input type="checkbox" name="programmeIds" value={p.id} defaultChecked={programmeGrantIds.has(p.id)} />
                  <span>{p.title}</span>
                </label>
              ))}
            </fieldset>
            <button type="submit" className="btn btn-primary btn-sm">Save staff access</button>
          </form>
        </>
      )}

      <h3>Recent activity</h3>
      {activity.length === 0 ? <p>No activity recorded yet.</p> : (
        <ul className="plain-list">
          {activity.map((a) => (
            <li key={a.id}>
              {a.created_at.slice(0, 16).replace('T', ' ')} — {a.type}
              {a.metadata ? <span className="cell-sub">{JSON.stringify(a.metadata)}</span> : null}
            </li>
          ))}
        </ul>
      )}
      <p className="form-note">Per-user scores, orders and session completions have no API yet, so they are not shown here.</p>
    </>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminUserDetailPage({ id }: { id: string }) {
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!canManageUsers(viewer)) redirect('/admin');
  const user = await prisma.user.findUnique({
    where: { id },
    include: {
      progress: { include: { lesson: { include: { course: { select: { code: true } } } } }, orderBy: { completedAt: 'desc' } },
      scores: { include: { course: { select: { code: true } } }, orderBy: { course: { ordering: 'asc' } } },
      orders: { orderBy: { createdAt: 'desc' }, include: { discountCode: { select: { code: true } }, programme: { select: { title: true } } } },
      milestones: true,
      activity: { orderBy: { createdAt: 'desc' }, take: 30 },
      staffGrants: { select: { permission: true, programmeId: true } },
    },
  });
  if (!user) notFound();
  const allProgrammes = await prisma.programme.findMany({ orderBy: { ordering: 'asc' }, select: { id: true, title: true } });
  const titleById = new Map(allProgrammes.map((p) => [p.id, p.title]));
  const targetIsSuper = user.role === 'ADMIN';
  const protectedTarget = targetIsSuper && !viewer.superAdmin;
  const grantSet = new Set(user.staffGrants.map((g) => g.permission));
  const programmeGrantIds = new Set(user.staffGrants.filter((g) => g.permission === PERMISSION.MANAGE_COURSES && g.programmeId).map((g) => g.programmeId));
  const programmesAll = user.staffGrants.some((g) => g.permission === PERMISSION.MANAGE_COURSES && g.programmeId === null);
  return (
    <>
      <p className="crumb"><Link href="/admin/users">Users</Link> / {user.email}</p>
      <h2>{user.name || user.email}</h2>
      <dl className="totals">
        <div><dt>Email</dt><dd>{user.email}</dd></div>
        <div><dt>Username</dt><dd>{user.username || '—'}</dd></div>
        <div><dt>Role</dt><dd>{user.role}</dd></div>
        <div><dt>Email verified</dt><dd>{user.emailVerified ? `Yes (${user.emailVerified.toISOString().slice(0, 10)})` : 'No'}</dd></div>
        <div><dt>Access override</dt><dd>{user.access ? 'Granted (all programmes)' : 'None'}</dd></div>
        <div><dt>Staff grants</dt><dd>{targetIsSuper ? 'Super admin — full control' : user.staffGrants.length ? summariseGrants(user.staffGrants, titleById).join(', ') : 'None'}</dd></div>
        <div><dt>Sessions completed</dt><dd>{user.progress.length}</dd></div>
        <div><dt>Milestones done</dt><dd>{user.milestones.filter((m) => m.done).length} / {user.milestones.length === 0 ? 0 : user.milestones.length}</dd></div>
      </dl>

      {protectedTarget && <p className="form-note">This is a super-admin account. Staff cannot modify it.</p>}
      {!protectedTarget && (<div className="admin-actions">
        {viewer.superAdmin && (<form action={setUserRole}>
          <input type="hidden" name="userId" value={user.id} />
          <input type="hidden" name="role" value={user.role === 'ADMIN' ? 'USER' : 'ADMIN'} />
          <button type="submit" className="btn btn-secondary btn-sm">{user.role === 'ADMIN' ? 'Demote to user' : 'Promote to admin'}</button>
        </form>)}
        <form action={setUserAccess}>
          <input type="hidden" name="userId" value={user.id} />
          <input type="hidden" name="access" value={user.access ? 'false' : 'true'} />
          <button type="submit" className="btn btn-secondary btn-sm">{user.access ? 'Revoke access' : 'Grant access'}</button>
        </form>
        <form action={resetUserProgress}>
          <input type="hidden" name="userId" value={user.id} />
          <button type="submit" className="btn btn-secondary btn-sm">Reset progress</button>
        </form>
        <form action={deleteUser}>
          <input type="hidden" name="userId" value={user.id} />
          <DeleteButton label="Delete user" confirmText={`Delete ${user.email} and all their progress? This cannot be undone.`} />
        </form>
      </div>)}

      {viewer.superAdmin && !targetIsSuper && (
        <>
          <h3>Staff access</h3>
          <p className="form-note">
            Tick what this person may do in /admin. Saving replaces their grants with exactly
            what is ticked. Only a super admin can change grants. Content management is scoped
            per programme: pick “All programmes” or specific programmes — creating a new
            programme or module needs “All programmes”.
          </p>
          <form action={setStaffPermissions} className="admin-form">
            <input type="hidden" name="userId" value={user.id} />
            {SIMPLE_PERMISSIONS.map((p) => (
              <label key={p.key} className="check">
                <input type="checkbox" name={`perm_${p.key}`} defaultChecked={grantSet.has(p.key)} />
                <span><strong>{p.label}</strong> — {p.hint}</span>
              </label>
            ))}
            <fieldset className="grant-fieldset">
              <legend><strong>Manage programmes</strong> — edit/update/delete modules, lessons and documents across every module of the granted programmes</legend>
              <label className="check">
                <input type="checkbox" name="programmes_all" defaultChecked={programmesAll} />
                <span>All programmes (also allows creating new programmes and modules)</span>
              </label>
              {allProgrammes.map((p) => (
                <label key={p.id} className="check">
                  <input type="checkbox" name="programmeIds" value={p.id} defaultChecked={programmeGrantIds.has(p.id)} />
                  <span>{p.title}</span>
                </label>
              ))}
            </fieldset>
            <button type="submit" className="btn btn-primary btn-sm">Save staff access</button>
          </form>
        </>
      )}

      <h3>Scores</h3>
      {user.scores.length === 0 ? <p>No scores recorded.</p> : (
        <table className="table">
          <thead><tr><th>Module</th><th>Exercises</th><th>Quizzes</th><th>Project</th><th>Exam</th><th>Weighted</th><th>Passed</th></tr></thead>
          <tbody>
            {user.scores.map((s) => (
              <tr key={s.id}><td>{s.course.code}</td><td>{s.exercises}</td><td>{s.quizzes}</td><td>{s.project}</td><td>{s.exam}</td><td>{s.weightedTotal}%</td><td>{s.passed ? 'Yes' : 'No'}</td></tr>
            ))}
          </tbody>
        </table>
      )}

      <h3>Orders</h3>
      {user.orders.length === 0 ? <p>No orders.</p> : (
        <table className="table">
          <thead><tr><th>Date</th><th>Programme</th><th>Subtotal</th><th>Discount</th><th>Total</th><th>Status</th></tr></thead>
          <tbody>
            {user.orders.map((o) => (
              <tr key={o.id}><td>{o.createdAt.toISOString().slice(0, 10)}</td><td>{o.programme.title}</td><td>{o.currency} {o.subtotal.toFixed(2)}</td><td>{o.discountCode ? `${o.discountCode.code} (−${o.discountAmount.toFixed(2)})` : '—'}</td><td>{o.currency} {o.total.toFixed(2)}</td><td>{o.status}</td></tr>
            ))}
          </tbody>
        </table>
      )}

      <h3>Recent activity</h3>
      {user.activity.length === 0 ? <p>No activity recorded yet.</p> : (
        <ul className="plain-list">
          {user.activity.map((a) => (
            <li key={a.id}>
              {a.createdAt.toISOString().slice(0, 16).replace('T', ' ')} — {a.type}
              {a.metadata ? <span className="cell-sub">{JSON.stringify(a.metadata)}</span> : null}
            </li>
          ))}
        </ul>
      )}

      <h3>Session completions</h3>
      {user.progress.length === 0 ? <p>None yet.</p> : (
        <ul className="plain-list">
          {user.progress.slice(0, 30).map((p) => (
            <li key={p.id}>{p.lesson.course.code} · Session {p.lesson.number}: {p.lesson.title} — {p.completedAt.toISOString().slice(0, 10)}</li>
          ))}
        </ul>
      )}
      {user.progress.length > 30 && <p>Showing the 30 most recent of {user.progress.length}.</p>}
    </>
  );
}

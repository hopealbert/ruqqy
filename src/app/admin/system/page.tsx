import fs from 'node:fs';
import path from 'node:path';
import { redirect } from 'next/navigation';
import { auth, googleEnabled } from '@/auth';
import { prisma } from '@/lib/prisma';
import { capiConfigured, pixelConfigured } from '@/lib/meta';
import { emailConfigured, supportEmail } from '@/lib/email';
import { canAccessSystem, canSeeEventLog, getViewer } from '@/lib/permissions';

export const dynamic = 'force-dynamic';

function appVersion(): string {
  try {
    const pkg = JSON.parse(fs.readFileSync(path.join(process.cwd(), 'package.json'), 'utf8'));
    return pkg.version || '—';
  } catch {
    return '—';
  }
}

export default async function AdminSystemPage() {
  const session = await auth();
  const viewer = (await getViewer(session?.user))!;
  if (!canAccessSystem(viewer)) redirect('/admin');
  const showLog = canSeeEventLog(viewer);

  let dbOk = true;
  try {
    await prisma.$queryRaw`SELECT 1`;
  } catch {
    dbOk = false;
  }
  const [users, courses, orders, eventsTotal] = await Promise.all([
    prisma.user.count(),
    prisma.course.count(),
    prisma.order.count({ where: { status: 'COMPLETED' } }),
    prisma.activityEvent.count(),
  ]);
  const events = showLog
    ? await prisma.activityEvent.findMany({
        orderBy: { createdAt: 'desc' },
        take: 50,
        include: { user: { select: { email: true } } },
      })
    : [];
  const aggregates = showLog
    ? []
    : await prisma.activityEvent.groupBy({ by: ['type'], _count: { _all: true }, orderBy: { type: 'asc' } });

  return (
    <>
      <h2>System</h2>
      <p className="form-note">
        Read-only. Integration values are shown as configured/not configured only — secrets are
        never displayed. Code-level developer access is via the GitHub repository, separate
        from these in-app grants.
      </p>

      <h3>Application</h3>
      <dl className="totals">
        <div><dt>App version</dt><dd>{appVersion()}</dd></div>
        <div><dt>Runtime</dt><dd>Node {process.version} · {process.env.NODE_ENV || 'development'}</dd></div>
        <div><dt>Database</dt><dd>{dbOk ? 'Reachable' : 'NOT reachable'}</dd></div>
        <div><dt>Registered users</dt><dd>{users}</dd></div>
        <div><dt>Courses</dt><dd>{courses}</dd></div>
        <div><dt>Completed orders</dt><dd>{orders}</dd></div>
        <div><dt>Activity events recorded</dt><dd>{eventsTotal}</dd></div>
      </dl>

      <h3>Integrations</h3>
      <dl className="totals">
        <div><dt>Meta browser pixel</dt><dd>{pixelConfigured() ? 'Configured' : 'Not configured'}</dd></div>
        <div><dt>Meta Conversions API</dt><dd>{capiConfigured() ? 'Configured' : 'Not configured'}</dd></div>
        <div><dt>Transactional email (Resend)</dt><dd>{emailConfigured() ? 'Configured' : 'Not configured — sends are skipped'}</dd></div>
        <div><dt>Support email</dt><dd>{supportEmail() ? 'Set' : 'Not set'}</dd></div>
        <div><dt>Google sign-in</dt><dd>{googleEnabled ? 'Configured' : 'Not configured'}</dd></div>
      </dl>

      {showLog ? (
        <>
          <h3>Recent activity (latest 50)</h3>
          {events.length === 0 ? <p>No activity recorded yet.</p> : (
            <table className="table">
              <thead><tr><th>When</th><th>User</th><th>Event</th><th>Detail</th></tr></thead>
              <tbody>
                {events.map((e) => (
                  <tr key={e.id}>
                    <td>{e.createdAt.toISOString().slice(0, 16).replace('T', ' ')}</td>
                    <td>{e.user?.email || '—'}</td>
                    <td>{e.type}</td>
                    <td>{e.metadata ? JSON.stringify(e.metadata) : '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </>
      ) : (
        <>
          <h3>Activity by type</h3>
          {aggregates.length === 0 ? <p>No activity recorded yet.</p> : (
            <table className="table">
              <thead><tr><th>Event</th><th>Count</th></tr></thead>
              <tbody>
                {aggregates.map((a) => (
                  <tr key={a.type}><td>{a.type}</td><td>{a._count._all}</td></tr>
                ))}
              </tbody>
            </table>
          )}
          <p className="form-note">Per-user event detail is visible to super admins and backend developers.</p>
        </>
      )}
    </>
  );
}

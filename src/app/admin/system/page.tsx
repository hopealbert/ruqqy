import fs from 'node:fs';
import path from 'node:path';
import { redirect } from 'next/navigation';
import { auth, googleEnabled } from '@/auth';
import { prisma } from '@/lib/prisma';
import { capiConfigured, pixelConfigured } from '@/lib/meta';
import { emailConfigured, supportEmail } from '@/lib/email';
import { canAccessSystem, canManageSettings, canSeeEventLog, getViewer } from '@/lib/permissions';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { getAdminOverview, listActivity, listSettings } from '@/lib/api/learning';
import { listProgrammes } from '@/lib/api/catalogue';
import { parseMetaPixels } from '@/lib/meta-pixels';
import { manageMetaPixel, setAdSenseEnabled, updateSettings } from '../go-actions';

/** Known settings keys (platform service closed set) — labels only; the
 *  action in go-actions.ts holds the same list. */
const KNOWN_SETTINGS = [
  'adsense_publisher_id',
  'adsense_slot_blog_list',
  'adsense_slot_blog_post',
  'meta_pixel_id',
  'meta_capi_token',
  'meta_test_event_code',
  'resend_api_key',
  'support_email',
] as const;

export const dynamic = 'force-dynamic';

function appVersion(): string {
  try {
    const pkg = JSON.parse(fs.readFileSync(path.join(process.cwd(), 'package.json'), 'utf8'));
    return pkg.version || '—';
  } catch {
    return '—';
  }
}

const SETTING_LABELS: Record<string, string> = {
  adsense_publisher_id: 'Google AdSense publisher ID (ca-pub-…)',
  adsense_slot_blog_list: 'AdSense ad-unit slot ID — blog index (digits only)',
  adsense_slot_blog_post: 'AdSense ad-unit slot ID — blog article (digits only)',
  meta_pixel_id: 'Meta Pixel ID',
  meta_capi_token: 'Meta Conversions API token',
  meta_test_event_code: 'Meta test event code',
  resend_api_key: 'Resend API key',
  support_email: 'Support email',
};

export default async function AdminSystemPage() {
  if (apiEnabled('ADMIN_SYSTEM')) return <GoAdminSystemPage />;
  return <LegacyAdminSystemPage />;
}

// --- New path: platform overview/activity/settings (read-only dev area) -----
// Settings values are never displayed — only whether each key is set, and
// the edit form only sends non-empty fields (empty leaves a key alone).
// Known gaps: contact submissions have no read endpoint (GET
// /admin/contact was not built); Google sign-in status has no endpoint.
async function GoAdminSystemPage() {
  const viewer = await getGoViewer();
  if (!viewer || !canAccessSystem(viewer)) redirect('/admin');
  const showLog = canSeeEventLog(viewer);
  const canEditSettings = viewer.superAdmin || canManageSettings(viewer);
  const [overview, settings, programmes] = await Promise.all([
    getAdminOverview(),
    listSettings(),
    listProgrammes(),
  ]);
  const events = showLog ? await listActivity({ limit: 50 }) : [];
  const settingSet = new Map(settings.map((s) => [s.key, s.value]));
  const has = (key: string) => {
    const v = settingSet.get(key);
    return v !== undefined && v !== '';
  };
  // Ad pixels: tokens are stripped here — the page never renders them.
  const pixels = parseMetaPixels(settingSet.get('meta_pixels')).map(
    ({ token: _token, ...rest }) => rest,
  );
  const enabledPixels = pixels.filter((p) => p.enabled);
  const capiReady = pixels.some((p) => p.enabled && p.hasToken)
    || (pixels.length === 0 && has('meta_pixel_id') && has('meta_capi_token'));
  const modules = programmes.reduce((n, p) => n + (p.module_count ?? 0), 0);
  const lessons = programmes.reduce((n, p) => n + (p.session_count ?? 0), 0);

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
        <div><dt>Platform API</dt><dd>Reachable (overview served)</dd></div>
        <div><dt>Programmes</dt><dd>{programmes.length}</dd></div>
        <div><dt>Courses</dt><dd>{modules}</dd></div>
        <div><dt>Lessons</dt><dd>{lessons}</dd></div>
        <div><dt>Activity events recorded</dt><dd>{overview.counts.activity_events}</dd></div>
        <div><dt>Waitlist signups</dt><dd>{overview.counts.waitlist_signups}</dd></div>
        <div><dt>Contact submissions</dt><dd>{overview.counts.contact_submissions}</dd></div>
        <div><dt>At-risk students</dt><dd>{overview.counts.at_risk_students}</dd></div>
      </dl>

      <h3>Integrations</h3>
      <dl className="totals">
        <div><dt>Meta ad pixels</dt><dd>{enabledPixels.length > 0
          ? `${enabledPixels.length} enabled (of ${pixels.length})`
          : pixels.length > 0
            ? 'All disabled'
            : has('meta_pixel_id')
              ? '1 — legacy single-pixel config'
              : 'Not configured'}</dd></div>
        <div><dt>Meta Conversions API</dt><dd>{capiReady ? 'Configured' : 'Not configured'}</dd></div>
        <div><dt>Google AdSense</dt><dd>{!has('adsense_publisher_id')
          ? 'Not configured — no ads load'
          : settingSet.get('adsense_enabled') === 'true'
            ? !has('adsense_slot_blog_list') && !has('adsense_slot_blog_post')
              ? 'On — but no ad-unit slot IDs set, so no ads render'
              : 'On — ads on blog pages'
            : 'Off — publisher ID saved, advertising switched off'}</dd></div>
        <div><dt>Transactional email (Resend)</dt><dd>{has('resend_api_key') ? 'Configured' : 'Not configured — sends are skipped'}</dd></div>
        <div><dt>Support email</dt><dd>{has('support_email') ? 'Set' : 'Not set'}</dd></div>
        <div><dt>Google sign-in</dt><dd>Unknown — no API exposes it</dd></div>
      </dl>
      <p className="form-note">Contact submissions are counted above but cannot be listed — the contact-submissions read endpoint was not built.</p>

      {canEditSettings && (
        <>
          <h3>Settings</h3>
          <p className="form-note">
            Values are never shown. Fill in a field to set that key; leave it blank to leave the key unchanged.
          </p>
          <form action={updateSettings} className="admin-form">
            {KNOWN_SETTINGS.map((key) => (
              <div className="form-row" key={key}>
                <label>
                  {SETTING_LABELS[key] || key}
                  <input
                    name={`setting_${key}`}
                    type={key === 'support_email' ? 'email' : 'password'}
                    autoComplete="off"
                    placeholder={has(key) ? 'Configured — blank keeps the current value' : 'Not set'}
                  />
                </label>
              </div>
            ))}
            <button type="submit" className="btn btn-primary btn-sm">Save settings</button>
          </form>
          {has('adsense_publisher_id') && (
            <form action={setAdSenseEnabled} className="admin-form">
              <input
                type="hidden"
                name="adsense_enabled"
                value={settingSet.get('adsense_enabled') === 'true' ? 'false' : 'true'}
              />
              <p className="form-note">
                Advertising is {settingSet.get('adsense_enabled') === 'true' ? 'on' : 'off'}.
                The publisher ID stays saved either way; switching it off stops all ads on the
                next page load — no rebuild, no redeploy.
              </p>
              <button type="submit" className="btn btn-sm">
                {settingSet.get('adsense_enabled') === 'true'
                  ? 'Switch advertising off'
                  : 'Switch advertising on'}
              </button>
            </form>
          )}

          <h3>Ad pixels</h3>
          <p className="form-note">
            Pixels take effect immediately — no rebuild, no redeploy. The browser loads the
            enabled pixel IDs at runtime; the platform service sends server events to every
            enabled pixel with a token. The legacy single-pixel keys (meta_pixel_id /
            meta_capi_token) above apply only while no pixel list is saved.
          </p>
          {pixels.length === 0 ? (
            <p>No ad pixels saved yet.</p>
          ) : (
            <table className="table">
              <thead><tr><th>Label</th><th>Pixel ID</th><th>CAPI token</th><th>Status</th><th>Actions</th></tr></thead>
              <tbody>
                {pixels.map((p) => (
                  <tr key={p.pixelId}>
                    <td>{p.label || '—'}</td>
                    <td>{p.pixelId}</td>
                    <td>{p.hasToken ? 'Set' : 'Not set'}</td>
                    <td>{p.enabled ? 'Enabled' : 'Disabled'}</td>
                    <td>
                      <form action={manageMetaPixel} style={{ display: 'inline' }}>
                        <input type="hidden" name="pixel_action" value={p.enabled ? 'disable' : 'enable'} />
                        <input type="hidden" name="pixel_id" value={p.pixelId} />
                        <button type="submit" className="btn btn-sm">{p.enabled ? 'Disable' : 'Enable'}</button>
                      </form>{' '}
                      <form action={manageMetaPixel} style={{ display: 'inline' }}>
                        <input type="hidden" name="pixel_action" value="remove" />
                        <input type="hidden" name="pixel_id" value={p.pixelId} />
                        <button type="submit" className="btn btn-sm">Remove</button>
                      </form>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          <form action={manageMetaPixel} className="admin-form">
            <input type="hidden" name="pixel_action" value="add" />
            <div className="form-row">
              <label>
                Label
                <input name="label" maxLength={64} placeholder="e.g. Main ads pixel" />
              </label>
            </div>
            <div className="form-row">
              <label>
                Pixel ID
                <input name="pixel_id" inputMode="numeric" placeholder="Numeric ID from Meta Events Manager" />
              </label>
            </div>
            <div className="form-row">
              <label>
                CAPI access token
                <input name="capi_access_token" type="password" autoComplete="off" />
              </label>
            </div>
            <div className="form-row">
              <label>
                <input type="checkbox" name="enabled" defaultChecked /> Enabled
              </label>
            </div>
            <button type="submit" className="btn btn-primary btn-sm">Add pixel</button>
          </form>
          {pixels.length > 0 && (
            <form action={manageMetaPixel} className="admin-form">
              <input type="hidden" name="pixel_action" value="update" />
              <div className="form-row">
                <label>
                  Pixel
                  <select name="pixel_id">
                    {pixels.map((p) => (
                      <option key={p.pixelId} value={p.pixelId}>{p.label ? `${p.label} (${p.pixelId})` : p.pixelId}</option>
                    ))}
                  </select>
                </label>
              </div>
              <div className="form-row">
                <label>
                  New label
                  <input name="label" maxLength={64} placeholder="Blank keeps the current label" />
                </label>
              </div>
              <div className="form-row">
                <label>
                  New CAPI token
                  <input name="capi_access_token" type="password" autoComplete="off" placeholder="Blank keeps the current token" />
                </label>
              </div>
              <div className="form-row">
                <label>
                  Status
                  <select name="enabled" defaultValue="">
                    <option value="">Keep current</option>
                    <option value="enabled">Enabled</option>
                    <option value="disabled">Disabled</option>
                  </select>
                </label>
              </div>
              <button type="submit" className="btn btn-sm">Save changes</button>
            </form>
          )}
        </>
      )}

      {showLog ? (
        <>
          <h3>Recent activity (latest 50)</h3>
          {events.length === 0 ? <p>No activity recorded yet.</p> : (
            <table className="table">
              <thead><tr><th>When</th><th>User</th><th>Event</th><th>Detail</th></tr></thead>
              <tbody>
                {events.map((e) => (
                  <tr key={e.id}>
                    <td>{e.created_at.slice(0, 16).replace('T', ' ')}</td>
                    <td>{e.user_id || '—'}</td>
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
          {Object.keys(overview.counts.activity_by_type).length === 0 ? <p>No activity recorded yet.</p> : (
            <table className="table">
              <thead><tr><th>Event</th><th>Count</th></tr></thead>
              <tbody>
                {Object.entries(overview.counts.activity_by_type).sort(([a], [b]) => a.localeCompare(b)).map(([type, count]) => (
                  <tr key={type}><td>{type}</td><td>{count}</td></tr>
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

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminSystemPage() {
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

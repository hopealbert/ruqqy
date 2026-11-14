import Link from 'next/link';
import { redirect } from 'next/navigation';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { capiConfigured, pixelConfigured } from '@/lib/meta';
import { emailConfigured } from '@/lib/email';
import {
  canAccessSystem,
  canManagePricing,
  canManageSettings,
  canManageUsers,
  getViewer,
  hasAnyProgrammeScope,
  summariseGrants,
} from '@/lib/permissions';
import { apiEnabled } from '@/lib/api/flags';
import { getGoViewer } from '@/lib/api/viewer';
import { getAdminOverview, listSettings } from '@/lib/api/learning';
import { listProgrammes } from '@/lib/api/catalogue';
import { parseMetaPixels } from '@/lib/meta-pixels';

export const dynamic = 'force-dynamic';

export default async function AdminOverviewPage() {
  if (apiEnabled('ADMIN')) return <GoAdminOverviewPage />;
  return <LegacyAdminOverviewPage />;
}

// --- New path: platform overview + settings presence + catalogue counts -----
// Settings values are never displayed — only whether each integration key
// is set. Exact registered-user and completed-order totals have no API
// (list endpoints are cursor-paginated without totals), so the overview
// shows what the platform overview provides plus catalogue counts.
async function GoAdminOverviewPage() {
  const viewer = await getGoViewer();
  if (!viewer) redirect('/signin');
  const areas: { href: string; label: string; show: boolean }[] = [
    { href: '/admin/users', label: 'Users — learners, access and progress', show: canManageUsers(viewer) },
    { href: '/admin/content', label: 'Content — programmes, modules, lessons and documents', show: hasAnyProgrammeScope(viewer) },
    { href: '/admin/pricing', label: 'Pricing & discounts — per-programme prices, codes, orders', show: canManagePricing(viewer) },
    { href: '/admin/system', label: 'System — build, integrations and activity', show: canAccessSystem(viewer) },
  ];
  const [overview, settings, programmes] = await Promise.all([
    getAdminOverview(),
    listSettings(),
    listProgrammes(),
  ]);
  const settingMap = new Map(settings.map((s) => [s.key, s.value]));
  // Tokens are stripped here — the page never renders them.
  const pixels = parseMetaPixels(settingMap.get('meta_pixels')).map(
    ({ token: _token, ...rest }) => rest,
  );
  const enabledPixels = pixels.filter((p) => p.enabled);
  const pixelOn = enabledPixels.length > 0 || (pixels.length === 0 && settingMap.has('meta_pixel_id'));
  const capiOn = pixels.some((p) => p.enabled && p.hasToken)
    || (pixels.length === 0 && settingMap.has('meta_pixel_id') && settingMap.has('meta_capi_token'));
  const emailOn = settingMap.has('resend_api_key');
  const modules = programmes.reduce((n, p) => n + (p.module_count ?? 0), 0);
  const lessons = programmes.reduce((n, p) => n + (p.session_count ?? 0), 0);
  return (
    <>
      <p className="form-note">
        Signed in as {viewer.superAdmin ? 'super admin (full control)' : `staff — ${summariseGrants(viewer.grants).join(', ') || 'no grants'}`}.
      </p>
      <h2>Your areas</h2>
      <ul className="plain-list">
        {areas.filter((a) => a.show).map((a) => (
          <li key={a.href}><Link href={a.href}>{a.label}</Link></li>
        ))}
      </ul>

      <div className="stat-row">
        <div className="stat"><strong>{overview.counts.activity_events}</strong><span>activity events recorded</span></div>
        <div className="stat"><strong>{overview.counts.waitlist_signups}</strong><span>waitlist signups</span></div>
        <div className="stat"><strong>{overview.counts.contact_submissions}</strong><span>contact submissions</span></div>
        <div className="stat"><strong>{overview.counts.at_risk_students}</strong><span>at-risk students</span></div>
        <div className="stat"><strong>{programmes.length} programmes · {modules} courses · {lessons}</strong><span>lessons in the catalogue</span></div>
      </div>

      {canManageSettings(viewer) && (
        <>
          <h2>Integrations</h2>
          <dl className="totals">
            <div><dt>Ad pixels</dt><dd>{enabledPixels.length > 0
              ? `${enabledPixels.length} enabled (of ${pixels.length})`
              : pixelOn ? 'Configured (legacy single-pixel config)' : 'Not configured'}</dd></div>
            <div><dt>Conversions API</dt><dd>{capiOn ? 'Configured' : 'Not configured'}</dd></div>
            <div><dt>Transactional email</dt><dd>{emailOn ? 'Configured (Resend API key is set)' : 'Not configured — email flows complete but sends are skipped'}</dd></div>
          </dl>
          <p>Configuration comes from the platform settings only — see /admin/system. Secret values are never shown here.</p>
        </>
      )}
    </>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAdminOverviewPage() {
  const session = await auth();
  if (!session?.user) redirect('/signin');
  const viewer = (await getViewer(session.user))!;
  const areas: { href: string; label: string; show: boolean }[] = [
    { href: '/admin/users', label: 'Users — learners, access and progress', show: canManageUsers(viewer) },
    { href: '/admin/content', label: 'Content — programmes, modules, lessons and documents', show: hasAnyProgrammeScope(viewer) },
    { href: '/admin/pricing', label: 'Pricing & discounts — per-programme prices, codes, orders', show: canManagePricing(viewer) },
    { href: '/admin/system', label: 'System — build, integrations and activity', show: canAccessSystem(viewer) },
  ];
  return (
    <>
      <p className="form-note">
        Signed in as {viewer.superAdmin ? 'super admin (full control)' : `staff — ${summariseGrants(viewer.grants).join(', ') || 'no grants'}`}.
      </p>
      <h2>Your areas</h2>
      <ul className="plain-list">
        {areas.filter((a) => a.show).map((a) => (
          <li key={a.href}><Link href={a.href}>{a.label}</Link></li>
        ))}
      </ul>

      {viewer.superAdmin && <SuperAdminStats />}
      {canManageSettings(viewer) && (
        <>
          <h2>Integrations</h2>
          <dl className="totals">
            <div><dt>Browser pixel</dt><dd>{pixelConfigured() ? 'Configured (a pixel ID is set)' : 'Not configured'}</dd></div>
            <div><dt>Conversions API</dt><dd>{capiConfigured() ? 'Configured (pixel ID + access token set)' : 'Not configured'}</dd></div>
            <div><dt>Transactional email</dt><dd>{emailConfigured() ? 'Configured (Resend API key + From address set)' : 'Not configured — email flows complete but sends are skipped'}</dd></div>
          </dl>
          <p>Configuration comes from environment variables only — see README-DEPLOY. Secret values are never shown here.</p>
        </>
      )}
    </>
  );
}

async function SuperAdminStats() {
  const [users, admins, completions, orders, courses, lessons] = await Promise.all([
    prisma.user.count(),
    prisma.user.count({ where: { role: 'ADMIN' } }),
    prisma.sessionProgress.count(),
    prisma.order.count({ where: { status: 'COMPLETED' } }),
    prisma.course.count(),
    prisma.lesson.count(),
  ]);
  const enrolled = await prisma.user.count({ where: { access: true } });
  return (
    <div className="stat-row">
      <div className="stat"><strong>{users}</strong><span>registered users ({admins} admin)</span></div>
      <div className="stat"><strong>{enrolled}</strong><span>with access override</span></div>
      <div className="stat"><strong>{completions}</strong><span>session completions</span></div>
      <div className="stat"><strong>{orders}</strong><span>completed orders</span></div>
      <div className="stat"><strong>{courses} courses · {lessons}</strong><span>lessons in the catalogue</span></div>
    </div>
  );
}

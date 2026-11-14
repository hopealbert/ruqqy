import { redirect } from 'next/navigation';
import { Suspense } from 'react';
import Link from 'next/link';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import SignOutButton from '@/components/SignOutButton';
import VerifyEmailBanner from '@/components/VerifyEmailBanner';
import VerifyCompleteRegistration from '@/components/VerifyCompleteRegistration';
import { apiEnabled } from '@/lib/api/flags';
import { getCurrentUser } from '@/lib/api/auth';
import { getProgramme } from '@/lib/api/catalogue';
import { ChangePasswordForm, ProfileForm } from '@/components/AccountForms';

export const dynamic = 'force-dynamic';

export default async function AccountPage({
  searchParams,
}: {
  searchParams: Promise<{ verify?: string }>;
}) {
  const params = await searchParams;
  if (apiEnabled('ACCOUNT')) return <GoAccountPage verify={params.verify} />;
  return <LegacyAccountPage verify={params.verify} />;
}

// --- New path: identity /me + catalogue programme titles --------------------
// Note: GET /identity/me does not return email-verification state, so the
// Go path cannot show "Email verified" or the verify banner yet — that is
// an identity API gap, not a UI choice.
async function GoAccountPage({ verify }: { verify?: string }) {
  const me = await getCurrentUser();
  if (!me) redirect('/signin');
  const override = me.role === 'ADMIN' || me.access;
  const titles = new Map<string, string>();
  await Promise.all(
    me.enrolled_programme_slugs.map(async (slug) => {
      const d = await getProgramme(slug);
      if (d) titles.set(slug, d.title);
    }),
  );
  return (
    <div className="container narrow">
      {/* Fires the browser CompleteRegistration when the verify flow
          redirected here with ?verify=done&eid=<event_id> — the same
          event_id the server CAPI event carries, so Meta deduplicates
          the pair. No-ops without an eid (legacy path, Google sign-in). */}
      <Suspense fallback={null}>
        <VerifyCompleteRegistration />
      </Suspense>
      <h1>Your account</h1>
      {verify === 'done' && <p className="form-status" role="status">Thank you — your email address is verified.</p>}
      {verify === 'invalid' && (
        <p className="form-error" role="alert">That verification link is invalid or has expired. You can request a fresh one below.</p>
      )}
      <dl className="totals">
        <div><dt>Name</dt><dd>{me.name || '—'}</dd></div>
        <div><dt>Email</dt><dd>{me.email || '—'}</dd></div>
        <div><dt>Username</dt><dd>{me.username || '—'}</dd></div>
        <div><dt>Role</dt><dd>{me.role === 'ADMIN' ? 'Administrator' : 'Learner'}</dd></div>
        <div>
          <dt>Enrolment</dt>
          <dd>
            {override
              ? 'Full access (administrator grant)'
              : me.enrolled_programme_slugs.length > 0
                ? `Enrolled in ${me.enrolled_programme_slugs.length} programme${me.enrolled_programme_slugs.length === 1 ? '' : 's'}`
                : 'Not enrolled yet'}
          </dd>
        </div>
      </dl>
      {me.enrolled_programme_slugs.length > 0 && (
        <ul className="plain-list">
          {me.enrolled_programme_slugs.map((slug) => (
            <li key={slug}>{titles.get(slug) || slug}</li>
          ))}
        </ul>
      )}
      {!override && me.enrolled_programme_slugs.length === 0 && (
        <p><Link href="/dashboard" className="btn btn-primary">Browse programmes and enrol</Link></p>
      )}
      <ProfileForm initialName={me.name || ''} />
      <ChangePasswordForm />
      <SignOutButton everywhere />
    </div>
  );
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function LegacyAccountPage({ verify }: { verify?: string }) {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const user = session.user;
  const dbUser = await prisma.user.findUnique({
    where: { id: user.id },
    select: { emailVerified: true, passwordHash: true, username: true },
  });
  const enrolledProgrammeIds = await getEnrolledProgrammeIds(user.id);
  const enrolledProgrammes = enrolledProgrammeIds.size
    ? await prisma.programme.findMany({ where: { id: { in: [...enrolledProgrammeIds] } }, select: { title: true, slug: true }, orderBy: { ordering: 'asc' } })
    : [];
  const verified = !!dbUser?.emailVerified;
  const showVerifyBanner = !!dbUser?.passwordHash && !verified;
  return (
    <div className="container narrow">
      {/* Fires the browser CompleteRegistration when the verify flow
          redirected here with ?verify=done&eid=<event_id> — the same
          event_id the server CAPI event carries, so Meta deduplicates
          the pair. No-ops without an eid (legacy path, Google sign-in). */}
      <Suspense fallback={null}>
        <VerifyCompleteRegistration />
      </Suspense>
      <h1>Your account</h1>
      {verify === 'done' && <p className="form-status" role="status">Thank you — your email address is verified.</p>}
      {verify === 'invalid' && (
        <p className="form-error" role="alert">That verification link is invalid or has expired. You can request a fresh one below.</p>
      )}
      {showVerifyBanner && <VerifyEmailBanner />}
      <dl className="totals">
        <div><dt>Name</dt><dd>{user.name || '—'}</dd></div>
        <div><dt>Email</dt><dd>{user.email || '—'}</dd></div>
        <div><dt>Username</dt><dd>{dbUser?.username || '—'}</dd></div>
        <div><dt>Email verified</dt><dd>{verified ? 'Yes' : 'Not yet'}</dd></div>
        <div><dt>Role</dt><dd>{user.role === 'ADMIN' ? 'Administrator' : 'Learner'}</dd></div>
        <div>
          <dt>Enrolment</dt>
          <dd>
            {hasPlatformOverride(user)
              ? 'Full access (administrator grant)'
              : enrolledProgrammes.length > 0
                ? `Enrolled in ${enrolledProgrammes.length} programme${enrolledProgrammes.length === 1 ? '' : 's'}`
                : 'Not enrolled yet'}
          </dd>
        </div>
      </dl>
      {enrolledProgrammes.length > 0 && (
        <ul className="plain-list">
          {enrolledProgrammes.map((p) => (
            <li key={p.slug}>{p.title}</li>
          ))}
        </ul>
      )}
      {!hasPlatformOverride(user) && enrolledProgrammes.length === 0 && (
        <p><Link href="/dashboard" className="btn btn-primary">Browse programmes and enrol</Link></p>
      )}
      <SignOutButton />
    </div>
  );
}

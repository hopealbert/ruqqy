import { redirect } from 'next/navigation';
import Link from 'next/link';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { getEnrolledProgrammeIds, hasPlatformOverride } from '@/lib/payments';
import SignOutButton from '@/components/SignOutButton';
import VerifyEmailBanner from '@/components/VerifyEmailBanner';

export const dynamic = 'force-dynamic';

export default async function AccountPage({
  searchParams,
}: {
  searchParams: Promise<{ verify?: string }>;
}) {
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const user = session.user;
  const params = await searchParams;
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
      <h1>Your account</h1>
      {params.verify === 'done' && <p className="form-status" role="status">Thank you — your email address is verified.</p>}
      {params.verify === 'invalid' && (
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

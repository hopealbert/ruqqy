import Link from 'next/link';
import { notFound, redirect } from 'next/navigation';
import { auth } from '@/auth';
import { computeTotals, getProgrammeForCheckout, userEnrolledInProgramme } from '@/lib/payments';
import CheckoutForm from '@/components/CheckoutForm';

export const dynamic = 'force-dynamic';

export default async function CheckoutPage({ params }: { params: Promise<{ programme: string }> }) {
  const { programme: programmeSlug } = await params;
  const session = await auth();
  if (!session?.user?.id) redirect('/signin');
  const programme = await getProgrammeForCheckout(programmeSlug);
  if (!programme) notFound();
  // Repeat checkout for an enrolled programme is a no-op: straight to the dashboard.
  if (await userEnrolledInProgramme(session.user, programme.id)) redirect('/dashboard');
  const totals = await computeTotals(programme);
  return (
    <div className="container narrow">
      <h1>Enrol in {programme.title}</h1>
      <p>
        One enrolment covers the whole programme: every module, session, checkpoint quiz,
        project, exam and appendix inside it. Review the total below and complete enrolment
        to open the content. See our <Link href="/terms">terms</Link> and{' '}
        <Link href="/privacy">privacy policy</Link>.
      </p>
      <CheckoutForm
        programme={{ slug: programme.slug, title: programme.title }}
        initial={{ subtotal: totals.subtotal, discountAmount: 0, total: totals.total, currency: totals.currency }}
      />
      <p className="auth-alt">
        Not this programme? <Link href="/dashboard">Browse all programmes</Link>
      </p>
    </div>
  );
}

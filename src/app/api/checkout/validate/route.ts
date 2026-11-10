import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { computeTotals, getProgrammeForCheckout } from '@/lib/payments';

export async function POST(req: Request) {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const { programmeSlug, code } = await req.json().catch(() => ({}));
  const programme = typeof programmeSlug === 'string' ? await getProgrammeForCheckout(programmeSlug) : null;
  if (!programme) return NextResponse.json({ error: 'Programme not found.' }, { status: 404 });
  const totals = await computeTotals(programme, typeof code === 'string' ? code : '');
  if ('error' in totals && totals.error) {
    return NextResponse.json({ error: totals.error, subtotal: totals.subtotal, currency: totals.currency, total: totals.total }, { status: 422 });
  }
  return NextResponse.json({
    subtotal: totals.subtotal,
    discountAmount: totals.discountAmount,
    total: totals.total,
    currency: totals.currency,
    appliedCode: totals.discount ? totals.discount.code.code : null,
  });
}

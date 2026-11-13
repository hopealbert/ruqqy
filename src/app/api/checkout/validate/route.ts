// BFF: discount-code validation. New path (Go): forwards to commerce
// POST /checkout/validate and returns the old flat shape the
// CheckoutForm already renders. The response also carries the subtotal
// (from the public pricing read) so the form can show the full totals.
import { NextResponse } from 'next/server';
import { auth } from '@/auth';
import { computeTotals, getProgrammeForCheckout } from '@/lib/payments';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch } from '@/lib/api/client';
import { getPricing } from '@/lib/api/commerce';

export async function POST(req: Request) {
  if (!apiEnabled('CHECKOUT')) return oldValidate(req);
  const { programmeSlug, code } = await req.json().catch(() => ({}));
  if (typeof programmeSlug !== 'string' || !programmeSlug) {
    return NextResponse.json({ error: 'Programme not found.' }, { status: 404 });
  }
  const pricing = await getPricing(programmeSlug);
  if (!pricing) return NextResponse.json({ error: 'Programme not found.' }, { status: 404 });
  const subtotal = pricing.price;
  const rawCode = typeof code === 'string' ? code : '';
  if (!rawCode.trim()) {
    return NextResponse.json({
      subtotal,
      discountAmount: 0,
      total: subtotal,
      currency: pricing.currency,
      appliedCode: null,
    });
  }
  try {
    const { data } = await gatewayFetch<{
      valid: boolean;
      discount_amount: number;
      total: number;
      currency?: string;
      message?: string;
    }>('/api/v1/commerce/checkout/validate', {
      method: 'POST',
      body: { programme_slug: programmeSlug, code: rawCode },
    });
    if (!data.valid) {
      return NextResponse.json(
        {
          error: data.message || 'That discount code is not valid.',
          subtotal,
          currency: pricing.currency,
          total: subtotal,
        },
        { status: 422 },
      );
    }
    return NextResponse.json({
      subtotal,
      discountAmount: data.discount_amount,
      total: data.total,
      currency: data.currency || pricing.currency,
      appliedCode: rawCode.trim().toUpperCase(),
    });
  } catch (e) {
    const err = e as ApiError;
    return NextResponse.json({ error: err.message || 'That code could not be applied.' }, { status: err.status || 500 });
  }
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldValidate(req: Request) {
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

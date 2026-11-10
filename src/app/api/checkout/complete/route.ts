import { NextResponse } from 'next/server';
import crypto from 'node:crypto';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { computeTotals, getProgrammeForCheckout, processCharge, userEnrolledInProgramme } from '@/lib/payments';
import { sendCapiEvent, consentFromCookies } from '@/lib/meta';
import { recordEvent, EVENT } from '@/lib/events';
import { sendOrderConfirmationEmail } from '@/lib/email';

export async function POST(req: Request) {
  const session = await auth();
  if (!session?.user?.id) return NextResponse.json({ error: 'Not signed in' }, { status: 401 });
  const userId = session.user.id;

  const { programmeSlug, code } = await req.json().catch(() => ({}));
  const programme = typeof programmeSlug === 'string' ? await getProgrammeForCheckout(programmeSlug) : null;
  if (!programme) return NextResponse.json({ error: 'Programme not found.' }, { status: 404 });

  // Already enrolled in this programme: no duplicate order.
  if (await userEnrolledInProgramme(session.user, programme.id)) {
    return NextResponse.json({ ok: true, alreadyEnrolled: true });
  }

  const totals = await computeTotals(programme, typeof code === 'string' ? code : '');
  if ('error' in totals && totals.error) {
    return NextResponse.json({ error: totals.error }, { status: 422 });
  }

  const charge = await processCharge({ userId, total: totals.total, currency: totals.currency });
  if (!charge.ok) return NextResponse.json({ error: charge.error }, { status: 402 });

  const order = await prisma.$transaction(async (tx) => {
    const created = await tx.order.create({
      data: {
        userId,
        programmeId: programme.id,
        subtotal: totals.subtotal,
        discountCodeId: totals.discount ? totals.discount.code.id : null,
        discountAmount: totals.discountAmount,
        total: totals.total,
        currency: totals.currency,
        status: 'COMPLETED',
      },
    });
    if (totals.discount) {
      await tx.discountCode.update({
        where: { id: totals.discount.code.id },
        data: { redeemedCount: { increment: 1 } },
      });
    }
    return created;
  });

  await recordEvent(userId, EVENT.CHECKOUT_COMPLETED, {
    programmeSlug: programme.slug,
    programmeId: programme.id,
    orderId: order.id,
    total: order.total,
    currency: order.currency,
  });
  if (totals.discount) {
    await recordEvent(userId, EVENT.DISCOUNT_REDEEMED, {
      programmeSlug: programme.slug,
      code: totals.discount.code.code,
      discountAmount: totals.discountAmount,
    });
  }
  if (session.user.email) {
    void sendOrderConfirmationEmail(session.user.email, { total: order.total, currency: order.currency });
  }

  // Checkout completion is the conversion moment: CompleteRegistration and
  // Purchase fire server-side here; the browser fires the same events with
  // these event_ids so Meta deduplicates each pair. Skipped without consent.
  const consent = consentFromCookies(req.headers.get('cookie'));
  const registrationEventId = crypto.randomUUID();
  const purchaseEventId = crypto.randomUUID();
  const base = process.env.NEXTAUTH_URL || '';
  await Promise.all([
    sendCapiEvent({
      eventName: 'CompleteRegistration',
      email: session.user.email,
      eventId: registrationEventId,
      eventSourceUrl: `${base}/checkout/${programme.slug}`,
      consent,
    }),
    sendCapiEvent({
      eventName: 'Purchase',
      email: session.user.email,
      eventId: purchaseEventId,
      eventSourceUrl: `${base}/checkout/${programme.slug}`,
      customData: {
        value: order.total,
        currency: order.currency,
        order_id: order.id,
        content_ids: [programme.slug],
        content_name: programme.title,
        content_type: 'product',
      },
      consent,
    }),
  ]);

  return NextResponse.json({
    ok: true,
    orderId: order.id,
    total: order.total,
    currency: order.currency,
    registrationEventId,
    purchaseEventId,
  });
}

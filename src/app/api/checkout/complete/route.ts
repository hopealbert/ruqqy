// BFF: checkout completion. New path (Go): forwards to commerce POST
// /checkout/complete with the idempotency key (header wins in the
// service; the body field is the fallback). A paid total is refused by
// commerce with 402 and no order is persisted — the charge step stays
// the deferred seam and is never faked here.
//
// After a successful completion the access token is stale: the learning
// dashboard resolves enrolments from the token's `enrolled[]` claim, so
// this handler rotates the refresh token and persists the fresh pair on
// the response. Without that step the dashboard would render "not
// enrolled" until the token expired (≤ 15 min).
import { NextResponse } from 'next/server';
import crypto from 'node:crypto';
import { auth } from '@/auth';
import { prisma } from '@/lib/prisma';
import { computeTotals, getProgrammeForCheckout, processCharge, userEnrolledInProgramme } from '@/lib/payments';
import { sendCapiEvent, consentFromCookies } from '@/lib/meta';
import { recordEvent, EVENT } from '@/lib/events';
import { sendOrderConfirmationEmail } from '@/lib/email';
import { apiEnabled } from '@/lib/api/flags';
import { ApiError, gatewayFetch, refreshTokens } from '@/lib/api/client';
import { setAuthCookies } from '@/lib/api/auth';

export async function POST(req: Request) {
  if (!apiEnabled('CHECKOUT')) return oldComplete(req);
  const { programmeSlug, code, idempotencyKey, tracking } = await req.json().catch(() => ({}));
  if (typeof programmeSlug !== 'string' || !programmeSlug) {
    return NextResponse.json({ error: 'Programme not found.' }, { status: 404 });
  }
  const key = typeof idempotencyKey === 'string' && idempotencyKey ? idempotencyKey : crypto.randomUUID();
  try {
    const { data } = await gatewayFetch<{
      id: string;
      total: number;
      currency: string;
      already_enrolled?: boolean;
      event_id?: string;
    }>('/api/v1/commerce/checkout/complete', {
      method: 'POST',
      body: {
        programme_slug: programmeSlug,
        discount_code: typeof code === 'string' && code ? code : undefined,
        idempotency_key: key,
        // The browser's tracking identifiers (_fbp/_fbc/fbclid), so the
        // server Purchase carries the same browser identity.
        tracking:
          tracking && typeof tracking === 'object'
            ? {
                fbp: typeof tracking.fbp === 'string' ? tracking.fbp : undefined,
                fbc: typeof tracking.fbc === 'string' ? tracking.fbc : undefined,
                fbclid: typeof tracking.fbclid === 'string' ? tracking.fbclid : undefined,
              }
            : undefined,
      },
      headers: { 'Idempotency-Key': key },
    });
    // Refresh so the fresh `enrolled[]` claim is in the cookie before
    // the browser navigates to the dashboard. Best-effort: the order
    // already completed, so a refresh failure still returns success.
    try {
      const { cookies } = await import('next/headers');
      const store = await cookies();
      const refresh = store.get('refresh_token')?.value;
      if (refresh) {
        const tokens = await refreshTokens(refresh);
        if (tokens) await setAuthCookies(tokens);
      }
    } catch {
      // Ignore — the dashboard recovers at the next token rotation.
    }
    return NextResponse.json({
      ok: true,
      orderId: data.id,
      total: data.total,
      currency: data.currency,
      alreadyEnrolled: data.already_enrolled === true,
      // The deterministic event_id for this order (order.completed) —
      // the browser fires the Purchase with it, so Meta deduplicates
      // the pair. Empty when no order exists (enrolment from elsewhere).
      purchaseEventId: data.event_id || undefined,
    });
  } catch (e) {
    const err = e as ApiError;
    // 402 = positive total, payment not enabled (the processCharge seam).
    // 502 = order created but enrolment provisioning failed — retry with
    // the same key. 503 = enrolment check unavailable, fail closed.
    return NextResponse.json({ error: err.message || 'Checkout could not be completed.' }, { status: err.status || 500 });
  }
}

// --- Old path: Auth.js session + Prisma (rollback) --------------------------
async function oldComplete(req: Request) {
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

import type { Prisma } from '@prisma/client';
import { prisma } from '@/lib/prisma';

// Activity event types recorded in the ActivityEvent log. The log is the
// history a future student-relations integration (Hermes) will read: who
// signed up, who is progressing, who checked out, and when.
export const EVENT = {
  SIGNUP: 'SIGNUP',
  SIGNIN: 'SIGNIN',
  EMAIL_VERIFIED: 'EMAIL_VERIFIED',
  PASSWORD_RESET_REQUESTED: 'PASSWORD_RESET_REQUESTED',
  PASSWORD_RESET_COMPLETED: 'PASSWORD_RESET_COMPLETED',
  SESSION_COMPLETED: 'SESSION_COMPLETED',
  SESSION_REOPENED: 'SESSION_REOPENED',
  SCORE_SAVED: 'SCORE_SAVED',
  MILESTONE_COMPLETED: 'MILESTONE_COMPLETED',
  CHECKOUT_COMPLETED: 'CHECKOUT_COMPLETED',
  DISCOUNT_REDEEMED: 'DISCOUNT_REDEEMED',
  // Coming-soon programme interest from the public homepage (no user account;
  // the email and programme slug ride in the event metadata).
  WAITLIST_SIGNUP: 'waitlist_signup',
} as const;

export type EventType = (typeof EVENT)[keyof typeof EVENT];

/** Record an activity event. Never throws into the caller. */
export async function recordEvent(
  userId: string | null | undefined,
  type: EventType | string,
  metadata?: Record<string, unknown>,
): Promise<void> {
  try {
    await prisma.activityEvent.create({
      data: { userId: userId ?? null, type, metadata: metadata ? (metadata as Prisma.InputJsonValue) : undefined },
    });
  } catch (err) {
    console.error('recordEvent failed', type, err);
  }
}

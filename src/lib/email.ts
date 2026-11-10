// Transactional email via Resend's HTTP API (plain fetch, no SDK).
// Config: RESEND_API_KEY, EMAIL_FROM, SUPPORT_EMAIL. RESEND_API_URL may
// override the API base (e.g. a local stub in tests).
// When RESEND_API_KEY (or EMAIL_FROM) is unset, sends degrade to a logged
// no-op so sign-up, checkout and recovery flows still complete — nothing
// sensitive is stored; the outcome is reported in the return value and logs.

const API_BASE = process.env.RESEND_API_URL || 'https://api.resend.com';

export interface SendResult {
  sent: boolean;
  skipped?: boolean;
  id?: string;
  error?: string;
}

export interface EmailInput {
  to: string;
  subject: string;
  text: string;
}

export function emailConfigured(): boolean {
  return !!(process.env.RESEND_API_KEY && process.env.EMAIL_FROM);
}

export function supportEmail(): string | null {
  return process.env.SUPPORT_EMAIL || null;
}

function siteBase(): string {
  return (process.env.NEXTAUTH_URL || '').replace(/\/$/, '');
}

/** POST one email to Resend. Never throws. */
export async function sendEmail(input: EmailInput): Promise<SendResult> {
  if (!emailConfigured()) {
    console.log(`[email] skipped (not configured): "${input.subject}" to ${input.to}`);
    return { sent: false, skipped: true };
  }
  try {
    const res = await fetch(`${API_BASE}/emails`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${process.env.RESEND_API_KEY}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        from: process.env.EMAIL_FROM,
        to: [input.to],
        subject: input.subject,
        text: input.text,
        ...(supportEmail() ? { reply_to: supportEmail() } : {}),
      }),
      signal: AbortSignal.timeout(5000),
    });
    if (!res.ok) {
      const detail = await res.text().catch(() => '');
      console.error('[email] send failed', res.status, detail.slice(0, 200));
      return { sent: false, error: `Resend responded ${res.status}` };
    }
    const data = (await res.json().catch(() => ({}))) as { id?: string };
    return { sent: true, id: data.id };
  } catch (err) {
    console.error('[email] send error', err);
    return { sent: false, error: 'Network error sending email' };
  }
}

const footer = () => {
  const support = supportEmail();
  return support ? `\n\nQuestions? Contact us at ${support}.` : '';
};

export function sendWelcomeEmail(to: string, name?: string | null): Promise<SendResult> {
  return sendEmail({
    to,
    subject: 'Welcome — your account is ready',
    text:
      `Hello${name ? ` ${name}` : ''},\n\n` +
      `Your account has been created. Sign in at ${siteBase()}/signin to continue enrolment and open your courses.` +
      footer(),
  });
}

export function sendVerificationEmail(to: string, token: string): Promise<SendResult> {
  const link = `${siteBase()}/verify-email?token=${encodeURIComponent(token)}`;
  return sendEmail({
    to,
    subject: 'Verify your email address',
    text:
      `Please verify your email address by opening this link:\n\n${link}\n\n` +
      `The link expires in 24 hours. If you did not create an account, you can ignore this email.` +
      footer(),
  });
}

export function sendPasswordResetEmail(to: string, token: string): Promise<SendResult> {
  const link = `${siteBase()}/reset-password?token=${encodeURIComponent(token)}`;
  return sendEmail({
    to,
    subject: 'Reset your password',
    text:
      `We received a request to reset your password. Open this link to choose a new one:\n\n${link}\n\n` +
      `The link expires in 1 hour and can be used once. If you did not request this, you can ignore this email — your password will not change.` +
      footer(),
  });
}

export function sendOrderConfirmationEmail(
  to: string,
  order: { total: number; currency: string },
): Promise<SendResult> {
  const amount = new Intl.NumberFormat('en-GB', { style: 'currency', currency: order.currency }).format(order.total);
  return sendEmail({
    to,
    subject: 'Enrolment confirmed',
    text:
      `Your enrolment is complete and your courses are open.\n\n` +
      `Order total: ${amount}\n\n` +
      `Go to your dashboard: ${siteBase()}/dashboard` +
      footer(),
  });
}

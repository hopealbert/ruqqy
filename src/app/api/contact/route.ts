import { NextResponse } from 'next/server';
import { errorJson, gatewayPost } from '@/lib/api/bff';
import type { ContactSubmission } from '@/lib/api/types';

// Contact form submissions → platform service (POST /contact), which
// stores them in contact_submissions. No old path exists: the /contact
// page is new in Phase 6.
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

export async function POST(req: Request) {
  const body = (await req.json().catch(() => null)) as { name?: unknown; email?: unknown; message?: unknown } | null;
  const name = typeof body?.name === 'string' ? body.name.trim() : '';
  const email = typeof body?.email === 'string' ? body.email.trim().toLowerCase() : '';
  const message = typeof body?.message === 'string' ? body.message.trim() : '';

  if (!name) return errorJson('Please enter your name.', 400);
  if (!email || email.length > 254 || !EMAIL_RE.test(email)) {
    return errorJson('Please enter a valid email address.', 400);
  }
  if (!message) return errorJson('Please write a message.', 400);

  const res = await gatewayPost<ContactSubmission>('/api/v1/platform/contact', { name, email, message });
  if (!res.ok) return errorJson(res.message || 'Something went wrong — please try again.', res.status >= 500 ? 502 : res.status);
  return NextResponse.json({ ok: true });
}

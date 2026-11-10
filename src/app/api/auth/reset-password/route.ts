import { NextResponse } from 'next/server';
import bcrypt from 'bcryptjs';
import { prisma } from '@/lib/prisma';
import { consumeToken } from '@/lib/tokens';
import { recordEvent, EVENT } from '@/lib/events';

export async function POST(req: Request) {
  const body = await req.json().catch(() => ({}));
  const token = String(body.token || '');
  const password = String(body.password || '');
  if (password.length < 8) {
    return NextResponse.json({ error: 'Password must be at least 8 characters.' }, { status: 400 });
  }
  const userId = await consumeToken('reset', token);
  if (!userId) {
    return NextResponse.json(
      { error: 'That reset link is invalid or has expired. Please request a new one.' },
      { status: 400 },
    );
  }
  const passwordHash = await bcrypt.hash(password, 12);
  await prisma.user.update({ where: { id: userId }, data: { passwordHash } });
  await recordEvent(userId, EVENT.PASSWORD_RESET_COMPLETED);
  return NextResponse.json({ ok: true });
}

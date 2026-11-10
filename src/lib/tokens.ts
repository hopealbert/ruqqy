import crypto from 'node:crypto';
import { prisma } from '@/lib/prisma';

// Single-use, hashed, expiring tokens for email verification and password
// reset, stored in the Auth.js VerificationToken table under namespaced
// identifiers ("verify:<userId>" / "reset:<userId>"). Only the SHA-256 hash
// of each token is stored; the raw token travels in the email link only.

const hash = (raw: string) => crypto.createHash('sha256').update(raw).digest('hex');

export async function issueToken(kind: 'verify' | 'reset', userId: string, ttlMs: number): Promise<string> {
  const identifier = `${kind}:${userId}`;
  const raw = crypto.randomBytes(32).toString('hex');
  await prisma.verificationToken.deleteMany({ where: { identifier } });
  await prisma.verificationToken.create({
    data: { identifier, token: hash(raw), expires: new Date(Date.now() + ttlMs) },
  });
  return raw;
}

/** Validate and consume a token. Returns the userId it was issued for, or null. */
export async function consumeToken(kind: 'verify' | 'reset', raw: string): Promise<string | null> {
  if (!raw) return null;
  const row = await prisma.verificationToken.findFirst({
    where: { token: hash(raw), identifier: { startsWith: `${kind}:` } },
  });
  if (!row) return null;
  await prisma.verificationToken.deleteMany({ where: { identifier: row.identifier, token: row.token } });
  if (row.expires < new Date()) return null;
  return row.identifier.slice(kind.length + 1);
}

export const VERIFY_TTL_MS = 24 * 60 * 60 * 1000;
export const RESET_TTL_MS = 60 * 60 * 1000;

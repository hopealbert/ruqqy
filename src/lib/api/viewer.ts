// Viewer (permission picture) built from the access JWT's claims, for
// the Go path. Reuses the pure helpers in `@/lib/permissions` — the
// Viewer shape is identical to the Prisma-built one, so the same
// canManage*/hasAnyProgrammeScope checks apply. Grants are loaded into
// the token at issue time, so a grant changed after sign-in appears at
// the next refresh; the services re-check the live grants themselves.
//
// Note: the JWT carries no `access` override flag and no
// email-verification state — those come from GET /identity/me, which
// the pages fetch separately.
import { cookies } from 'next/headers';
import { ACCESS_COOKIE, decodeJwtClaims } from './client';
import type { Viewer } from '@/lib/permissions';

export async function getGoViewer(): Promise<Viewer | null> {
  const store = await cookies();
  const token = store.get(ACCESS_COOKIE)?.value;
  const claims = decodeJwtClaims(token);
  if (!claims) return null;
  const superAdmin = claims.role === 'ADMIN';
  const grants = (claims.grants ?? []).map((g) => ({
    permission: g.permission,
    programmeId: g.programme_id,
  }));
  const permissions = new Set(grants.map((g) => g.permission));
  let programmeScope: 'ALL' | string[] = [];
  if (superAdmin) programmeScope = 'ALL';
  else if (permissions.has('MANAGE_COURSES')) {
    const scoped = grants.filter((g) => g.permission === 'MANAGE_COURSES');
    programmeScope = scoped.some((g) => g.programmeId === null)
      ? 'ALL'
      : scoped.map((g) => g.programmeId).filter((x): x is string => !!x);
  }
  return {
    id: claims.sub,
    role: claims.role,
    superAdmin,
    grants,
    permissions,
    programmeScope,
    staff: superAdmin || grants.length > 0,
  };
}

/** The raw claims, for callers that need `enrolled[]` or `exp` too. */
export async function getGoClaims() {
  const store = await cookies();
  return decodeJwtClaims(store.get(ACCESS_COOKIE)?.value);
}

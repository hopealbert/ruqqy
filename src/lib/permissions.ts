import { prisma } from '@/lib/prisma';

// Granular staff permissions. role ADMIN is the SUPER ADMIN (the owner):
// everything, including granting permissions and promoting/demoting super
// admins. Everyone else needs explicit StaffPermission rows, checked here —
// in pages AND server actions — never by hiding UI alone.
//
// MANAGE_COURSES is scoped at PROGRAMME level: a scoped manager can edit
// every module (course), lesson and document inside their granted
// programmes, and nothing outside them.

export const PERMISSION = {
  MANAGE_USERS: 'MANAGE_USERS',
  MANAGE_COURSES: 'MANAGE_COURSES',
  MANAGE_PRICING: 'MANAGE_PRICING',
  MANAGE_SETTINGS: 'MANAGE_SETTINGS',
  DEV_BACKEND: 'DEV_BACKEND',
  DEV_FRONTEND: 'DEV_FRONTEND',
} as const;

export type PermissionKey = (typeof PERMISSION)[keyof typeof PERMISSION];

/** Permissions that are simple on/off grants (programmeId always null). */
export const SIMPLE_PERMISSIONS: { key: PermissionKey; label: string; hint: string }[] = [
  { key: PERMISSION.MANAGE_USERS, label: 'Manage users', hint: 'View learners, grant/revoke learner access, reset progress, delete users. Cannot change roles, permissions, or super admins.' },
  { key: PERMISSION.MANAGE_PRICING, label: 'Manage pricing', hint: 'Programme prices, currency, discount codes and the orders list.' },
  { key: PERMISSION.MANAGE_SETTINGS, label: 'Manage settings', hint: 'Integration status (pixel, Conversions API, email) and the system area.' },
  { key: PERMISSION.DEV_BACKEND, label: 'Backend developer', hint: 'System area including the recent activity event log.' },
  { key: PERMISSION.DEV_FRONTEND, label: 'Frontend developer', hint: 'System area (status and aggregate counts, no per-user event detail).' },
];

export interface StaffGrant {
  permission: string;
  programmeId: string | null;
}

export interface Viewer {
  id: string;
  role: string;
  superAdmin: boolean;
  grants: StaffGrant[];
  permissions: Set<string>;
  /** 'ALL' | programmeId[] for MANAGE_COURSES (super admin = 'ALL'). */
  programmeScope: 'ALL' | string[];
  staff: boolean;
}

type SessionUserLike = { id: string; role: string } | null | undefined;

/** Load the full permission picture for a user (fresh from the DB). */
export async function getViewer(user: SessionUserLike): Promise<Viewer | null> {
  if (!user) return null;
  const superAdmin = user.role === 'ADMIN';
  const rows = superAdmin
    ? []
    : await prisma.staffPermission.findMany({
        where: { userId: user.id },
        select: { permission: true, programmeId: true },
      });
  const permissions = new Set(rows.map((r) => r.permission));
  let programmeScope: 'ALL' | string[] = [];
  if (superAdmin) programmeScope = 'ALL';
  else if (permissions.has(PERMISSION.MANAGE_COURSES)) {
    const scoped = rows.filter((r) => r.permission === PERMISSION.MANAGE_COURSES);
    programmeScope = scoped.some((r) => r.programmeId === null)
      ? 'ALL'
      : scoped.map((r) => r.programmeId).filter((x): x is string => !!x);
  }
  return {
    id: user.id,
    role: user.role,
    superAdmin,
    grants: rows,
    permissions,
    programmeScope,
    staff: superAdmin || rows.length > 0,
  };
}

export function canManageUsers(v: Viewer): boolean {
  return v.superAdmin || v.permissions.has(PERMISSION.MANAGE_USERS);
}
export function canManagePricing(v: Viewer): boolean {
  return v.superAdmin || v.permissions.has(PERMISSION.MANAGE_PRICING);
}
export function canManageSettings(v: Viewer): boolean {
  return v.superAdmin || v.permissions.has(PERMISSION.MANAGE_SETTINGS);
}
export function canAccessSystem(v: Viewer): boolean {
  return (
    v.superAdmin ||
    v.permissions.has(PERMISSION.MANAGE_SETTINGS) ||
    v.permissions.has(PERMISSION.DEV_BACKEND) ||
    v.permissions.has(PERMISSION.DEV_FRONTEND)
  );
}
/** DEV_BACKEND (and super admin) see the per-user activity log detail. */
export function canSeeEventLog(v: Viewer): boolean {
  return v.superAdmin || v.permissions.has(PERMISSION.DEV_BACKEND);
}
/** Can the viewer manage content inside this programme (all its modules)? */
export function canManageProgramme(v: Viewer, programmeId: string): boolean {
  return v.programmeScope === 'ALL' || v.programmeScope.includes(programmeId);
}
/** Can the viewer manage this module (course)? Resolves via its programme. */
export async function canManageCourse(v: Viewer, courseId: string): Promise<boolean> {
  if (v.programmeScope === 'ALL') return true;
  const course = await prisma.course.findUnique({ where: { id: courseId }, select: { programmeId: true } });
  return !!course && v.programmeScope.includes(course.programmeId);
}
/** Creating a new programme or module needs the all-programmes grant. */
export function canCreateProgramme(v: Viewer): boolean {
  return v.programmeScope === 'ALL' && (v.superAdmin || v.permissions.has(PERMISSION.MANAGE_COURSES));
}
/** Any content-management ability at all (used for nav/listing gates). */
export function hasAnyProgrammeScope(v: Viewer): boolean {
  return v.superAdmin || v.permissions.has(PERMISSION.MANAGE_COURSES);
}

/** Human-readable summary of a viewer's grants, for lists and audit logs. */
export function summariseGrants(grants: StaffGrant[], programmeTitleById?: Map<string, string>): string[] {
  const out: string[] = [];
  for (const g of grants) {
    if (g.permission === PERMISSION.MANAGE_COURSES) {
      out.push(g.programmeId ? `Programmes: ${programmeTitleById?.get(g.programmeId) || g.programmeId}` : 'Programmes: ALL');
    } else {
      out.push(g.permission);
    }
  }
  return out;
}

export async function userIsStaff(userId: string): Promise<boolean> {
  const n = await prisma.staffPermission.count({ where: { userId } });
  return n > 0;
}

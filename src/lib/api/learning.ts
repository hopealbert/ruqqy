// Learning + commerce-admin + content-admin + platform-admin reads and
// writes through the gateway (Phase 6, Worker 2). Worker 1 owns
// client.ts / types.ts / catalogue.ts / commerce.ts / content.ts — the
// types here are the ones those files do not carry yet (learning shapes,
// orders, discounts, staff permissions, settings, activity, overview).
// If the coordinator later merges them into types.ts, these become
// re-exports; do not duplicate them elsewhere.
import { ApiError, gatewayFetch } from './client';
import type { LessonRef } from './types';

// --- Learning (docs/api/learning.yaml) ------------------------------------

export interface ProgrammeProgressSummary {
  programme_slug: string;
  progress_percent: number;
  completed_sessions: number;
  total_sessions: number;
  current_lesson: import('./types').ResumeTarget | null;
}

export interface CapstoneState {
  course_slug: string;
  milestones_done: number;
  milestones_total: number;
  capstone_score: number | null;
  capstone_passed: boolean;
  graded: boolean;
}

export interface LearningDashboard {
  resume_target: import('./types').ResumeTarget | null;
  programmes: ProgrammeProgressSummary[];
  capstone_state: CapstoneState | null;
  certificate_state: { available: boolean; note: string };
}

export interface ModuleProgress {
  course_slug: string;
  course_title: string;
  completed_sessions: number;
  total_sessions: number;
  progress_percent: number;
}

export interface ProgrammeProgress {
  programme_slug: string;
  modules: ModuleProgress[];
}

export interface CourseScore {
  id: string;
  user_id: string;
  course_id: string;
  course_slug: string;
  exercises: number;
  quizzes: number;
  project: number;
  exam: number;
  weighted_total: number;
  passed: boolean;
  updated_at: string;
}

export interface CalendarModule {
  course_slug: string;
  course_code: string;
  title: string;
  weeks: string;
  completed: number;
  total: number;
}

export interface CalendarMilestone {
  key: string;
  label: string;
  detail: string;
  done: boolean;
}

export interface LearningCalendar {
  modules: CalendarModule[];
  milestones: CalendarMilestone[];
}

export async function getLearningDashboard(): Promise<LearningDashboard | null> {
  try {
    const { data } = await gatewayFetch<LearningDashboard>('/api/v1/learning/dashboard');
    return data;
  } catch (e) {
    if ((e as ApiError)?.status === 401) return null;
    throw e;
  }
}

export async function getProgrammeProgress(slug: string): Promise<ProgrammeProgress | null> {
  try {
    const { data } = await gatewayFetch<ProgrammeProgress>(
      `/api/v1/learning/programmes/${encodeURIComponent(slug)}/progress`,
    );
    return data;
  } catch (e) {
    if ((e as ApiError)?.status === 403 || (e as ApiError)?.status === 404) return null;
    throw e;
  }
}

export async function listScores(): Promise<CourseScore[]> {
  const { data } = await gatewayFetch<CourseScore[]>('/api/v1/learning/scores?limit=100');
  return data ?? [];
}

export async function getLearningCalendar(): Promise<LearningCalendar | null> {
  try {
    const { data } = await gatewayFetch<LearningCalendar>('/api/v1/learning/calendar');
    return data;
  } catch (e) {
    if ((e as ApiError)?.status === 401) return null;
    throw e;
  }
}

/** Lesson refs for one course, derived from the programme lesson list
 *  (there is no per-course lesson-list endpoint). */
export async function listCourseLessons(programmeSlug: string, courseId: string): Promise<LessonRef[]> {
  const { data } = await gatewayFetch<LessonRef[]>(
    `/api/v1/catalogue/programmes/${encodeURIComponent(programmeSlug)}/lessons?limit=500`,
  );
  return (data ?? []).filter((l) => l.course_id === courseId).sort((a, b) => a.number - b.number);
}

// --- Commerce admin (docs/api/commerce.yaml) -------------------------------

export interface Order {
  id: string;
  user_id: string;
  programme_id: string;
  subtotal: number;
  discount_code_id: string | null;
  discount_amount: number;
  total: number;
  currency: string;
  status: string;
  idempotency_key: string | null;
  created_at: string;
  already_enrolled?: boolean;
}

export interface DiscountCode {
  id: string;
  code: string;
  type: 'PERCENT' | 'FIXED';
  value: number;
  programme_id: string | null;
  active: boolean;
  expires_at: string | null;
  max_redemptions: number | null;
  redeemed_count: number;
  created_at: string;
}

export async function listOrders(limit = 50): Promise<Order[]> {
  const { data } = await gatewayFetch<Order[]>(`/api/v1/commerce/admin/orders?limit=${limit}`);
  return data ?? [];
}

export async function listDiscounts(): Promise<DiscountCode[]> {
  const { data } = await gatewayFetch<DiscountCode[]>('/api/v1/commerce/admin/discounts?limit=100');
  return data ?? [];
}

// --- Identity admin (docs/api/identity.yaml) -------------------------------

export interface StaffPermission {
  id: string;
  user_id: string;
  permission: string;
  programme_id: string | null;
  created_at: string;
}

export async function listAdminUsers(limit = 100): Promise<import('./types').ApiUser[]> {
  const { data } = await gatewayFetch<import('./types').ApiUser[]>(
    `/api/v1/identity/admin/users?limit=${limit}`,
  );
  return data ?? [];
}

export async function getUserPermissions(userId: string): Promise<StaffPermission[]> {
  const { data } = await gatewayFetch<StaffPermission[]>(
    `/api/v1/identity/admin/users/${encodeURIComponent(userId)}/permissions`,
  );
  return data ?? [];
}

// --- Content admin (docs/api/content.yaml) ---------------------------------
// Note: GET /content/blog lists PUBLISHED posts only, even for admins —
// drafts are invisible through the API (no admin blog list exists).

export async function listWaitlist(): Promise<import('./types').WaitlistSignup[]> {
  const { data } = await gatewayFetch<import('./types').WaitlistSignup[]>(
    '/api/v1/content/waitlist?limit=500',
  );
  return data ?? [];
}

// --- Platform admin (docs/api/platform.yaml) -------------------------------

export interface ActivityEvent {
  id: string;
  event_id: string | null;
  user_id: string | null;
  type: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface Setting {
  key: string;
  value: string;
  updated_at: string;
}

export interface AdminOverview {
  counts: {
    activity_events: number;
    activity_by_type: Record<string, number>;
    waitlist_signups: number;
    contact_submissions: number;
    at_risk_students: number;
  };
  at_risk_students: {
    user_id: string;
    last_order_completed_at: string;
    last_lesson_completed_at: string | null;
  }[];
  recent_events: ActivityEvent[];
}

export async function getAdminOverview(): Promise<AdminOverview> {
  const { data } = await gatewayFetch<AdminOverview>('/api/v1/platform/admin/overview');
  return data;
}

export async function listActivity(params: { limit?: number; type?: string; userId?: string } = {}): Promise<ActivityEvent[]> {
  const q = new URLSearchParams();
  q.set('limit', String(params.limit ?? 50));
  if (params.type) q.set('type', params.type);
  if (params.userId) q.set('user_id', params.userId);
  const { data } = await gatewayFetch<ActivityEvent[]>(`/api/v1/platform/admin/activity?${q.toString()}`);
  return data ?? [];
}

export async function listSettings(): Promise<Setting[]> {
  const { data } = await gatewayFetch<Setting[]>('/api/v1/platform/admin/settings');
  return data ?? [];
}

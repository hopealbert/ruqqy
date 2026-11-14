// API types for the Go backend, hand-written from the OpenAPI specs in
// docs/api/*.yaml (identity, catalogue, learning, commerce, content,
// platform). Kept in sync by hand: if a spec field you need is missing
// here, the spec is the gap — do not invent a field, note it for the
// coordinator instead. See docs/REBUILD-FRONTEND-PLAN.md §2.

// --- Envelope (backend plan §7) -------------------------------------------
export interface ApiErrorBody {
  code:
    | 'UNAUTHENTICATED'
    | 'FORBIDDEN'
    | 'NOT_FOUND'
    | 'VALIDATION_FAILED'
    | 'CONFLICT'
    | 'RATE_LIMITED'
    | 'INTERNAL'
    | 'NOT_CONFIGURED'
    | 'NOT_IMPLEMENTED';
  message: string;
  details?: { field?: string; message?: string }[];
}

export interface ApiSuccess<T> {
  data: T;
  next_cursor?: string | null;
}

export interface ApiFailure {
  error: ApiErrorBody;
}

// --- Identity (docs/api/identity.yaml) ------------------------------------
export interface ApiUser {
  id: string;
  email: string;
  username: string | null;
  name: string | null;
  role: 'USER' | 'ADMIN';
  access: boolean;
  email_verified_at: string | null;
  image: string | null;
  created_at: string;
  updated_at: string;
}

export interface MeResponse {
  id: string;
  email: string;
  username: string | null;
  name: string | null;
  role: 'USER' | 'ADMIN';
  access: boolean;
  enrolled_programme_slugs: string[];
  staff: boolean;
}

export interface AuthTokens {
  access_token: string;
  token_type: 'Bearer';
  expires_in: number;
  refresh_token: string;
}

/** Decoded access-JWT claims (payload only — the gateway is the authority
 *  on validity; the frontend only reads claims for UI gating). */
export interface JwtClaims {
  sub: string;
  role: string;
  staff: boolean;
  enrolled: string[];
  grants?: { permission: string; programme_id: string | null }[];
  exp: number;
}

// --- Catalogue (docs/api/catalogue.yaml) ----------------------------------
export interface Programme {
  id: string;
  slug: string;
  title: string;
  description: string;
  price: number;
  published: boolean;
  ordering: number;
  module_count?: number;
  session_count?: number;
  created_at?: string;
  updated_at?: string;
}

export interface Course {
  id: string;
  programme_id: string;
  code: string;
  slug: string;
  title: string;
  description: string;
  topics?: string;
  semester?: number;
  block?: number;
  slot?: string;
  ordering: number;
  published: boolean;
  lesson_count?: number;
  progress_summary?: { completed: number; total: number; percent: number } | null;
  created_at?: string;
  updated_at?: string;
}

export interface CapstoneSummary {
  course_id: string;
  code: string;
  slug: string;
  title: string;
  description: string;
  lesson_count: number;
}

export interface ProgrammeDetail extends Programme {
  modules: Course[];
  capstone: CapstoneSummary | null;
}

export interface ApiVideo {
  title: string;
  url: string;
}

export interface Lesson {
  id: string;
  course_id: string;
  number: number;
  title: string;
  body: string;
  videos?: ApiVideo[];
  published: boolean;
}

export interface LessonRef {
  id: string;
  course_id: string;
  course_slug: string;
  programme_id: string;
  programme_slug: string;
  number: number;
  title: string;
  published: boolean;
}

export interface ProgrammeDocument {
  id: string;
  programme_id: string;
  slug: string;
  title: string;
  body: string;
  ordering?: number;
  published: boolean;
}

export interface Pathway {
  id: string;
  slug: string;
  school: 'Engineering' | 'Creator' | 'Marketing' | 'Business' | 'Career';
  title: string;
  overview: string;
  outcomes: string[];
  published: boolean;
  ordering: number;
  created_at?: string;
  updated_at?: string;
}

export interface SearchResults {
  query: string;
  programmes: Programme[];
  courses: Course[];
  lessons: Lesson[];
  pathways: Pathway[];
  articles: unknown[];
}

// --- Learning (docs/api/learning.yaml) ------------------------------------
export interface ResumeTarget {
  programme_slug: string;
  course_slug: string;
  lesson_number: number;
  lesson_title: string;
  lesson_url: string;
}

export interface Dashboard {
  resume_target: ResumeTarget | null;
  programmes: unknown[];
  capstone_state: unknown | null;
  certificate_state: unknown;
}

// --- Commerce (docs/api/commerce.yaml) ------------------------------------
export interface Pricing {
  programme_slug: string;
  price: number;
  currency: string;
  active_discounts?: unknown[];
}

// --- Content (docs/api/content.yaml) --------------------------------------
export interface BlogPost {
  id: string;
  slug: string;
  title: string;
  excerpt: string;
  body: string;
  category: string;
  author: string;
  status: 'draft' | 'published';
  published_at: string | null;
  read_minutes: number;
  seo_title: string | null;
  seo_description: string | null;
  cover_image: string | null;
  created_at: string;
  updated_at: string;
}

export interface SitePageBlock {
  heading?: string;
  body?: string;
}

export interface SitePage {
  id: string;
  slug: string;
  title: string;
  blocks: SitePageBlock[];
  updated_at: string;
}

export interface Announcement {
  id: string;
  programme_id: string | null;
  title: string;
  body: string;
  published: boolean;
  published_at: string | null;
  ordering: number;
  created_at: string;
  updated_at: string;
}

export interface WaitlistSignup {
  id: string;
  email: string;
  programme: string;
  created_at: string;
  /** Deterministic CAPI event_id for this signup (waitlist.signed_up)
   *  — set on a new signup only; a duplicate returns no event_id. */
  event_id?: string;
}

// --- Platform (docs/api/platform.yaml) ------------------------------------
export interface ContactSubmission {
  id: string;
  name: string;
  email: string;
  message: string;
  created_at: string;
}

// Presentation mapping for API shapes that lack a field the old
// file-based data carried. These are display-only derivations, not facts
// invented about a programme: the API is the source for titles, schools
// and overviews; only the two-letter monogram and the certification flag
// are derived, because the catalogue Pathway schema carries neither.
//
// School labels: the API enum (Engineering | Creator | Marketing |
// Business | Career) maps to the site's school names (Creator =
// "Content Creation", Career = "Job search"). The three Career pathways
// are the old "Job search" rows, which were the only ones with
// certification: false — so certification is false exactly for them.
// Monograms: the old file data's two-letter marks, keyed by slug, with
// an initials fallback for any future pathway.
import type { Pathway } from './types';

export type SchoolLabel = 'Engineering' | 'Content Creation' | 'Marketing' | 'Business' | 'Job search';

export function schoolLabel(school: Pathway['school']): SchoolLabel {
  switch (school) {
    case 'Creator':
      return 'Content Creation';
    case 'Career':
      return 'Job search';
    default:
      return school;
  }
}

export function pathwayIsCertification(p: Pathway): boolean {
  return p.school !== 'Career';
}

const MARK_OVERRIDES: Record<string, string> = {
  'full-stack-web-development': 'FS',
  'python-and-apis': 'Py',
  'devops-and-cloud-foundations': 'DO',
  'youtube-automation': 'YA',
  'video-production-and-editing': 'VP',
  'content-creation-foundations': 'CC',
  'facebook-ads-mastery': 'FA',
  'social-media-marketing': 'SM',
  'seo-and-content-marketing': 'SE',
  'business-automation-with-ai': 'BA',
  'start-and-grow-a-service-business': 'SB',
  'e-commerce-foundations': 'EC',
  'portfolio-and-capstone-review': 'PF',
  'technical-interview-preparation': 'TI',
  'freelance-client-playbook': 'FC',
};

export function pathwayMark(p: Pathway): string {
  const known = MARK_OVERRIDES[p.slug];
  if (known) return known;
  const words = p.title.split(/[\s-]+/).filter((w) => w.toLowerCase() !== 'and');
  const initials = words.slice(0, 2).map((w) => w.charAt(0).toUpperCase()).join('');
  return initials || 'RU';
}

export function pathwayTitle(p: Pathway): string {
  return pathwayIsCertification(p) ? `${p.title} Certification` : p.title;
}

/** The homepage curriculum stack groups by school in this order. */
export const SCHOOL_ORDER: SchoolLabel[] = ['Engineering', 'Content Creation', 'Marketing', 'Business'];

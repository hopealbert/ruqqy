// Rollback copy for the marketing pages (API_PAGES flag off). This is the
// same copy the content service was seeded with — kept here only so the
// routes still render when the flag rolls a page back to the old path.
// The content service is the source of truth when the flag is on.
import type { SitePageBlock } from '@/lib/api/types';

export const FALLBACK_BLOCKS: Record<string, { title: string; blocks: SitePageBlock[] }> = {
  faq: {
    title: 'Frequently asked questions',
    blocks: [
      {
        heading: 'How do I earn a Ruqqi certification?',
        body: "For each certification, you complete the programme's guided sessions, pass its graded projects and exams, and defend a final capstone project. Pass the programme at 70% or above — and the capstone at 75% — and the certificate is issued to your account, verifiable by anyone with the link.",
      },
      {
        heading: 'Is Ruqqi Academy really free to start?',
        body: 'Yes. You can create an account and start learning free, including full preview lessons from every school. Some programmes are free entirely while the academy builds its first cohorts.',
      },
      {
        heading: 'I am a beginner. Where should I start?',
        body: 'Start at the beginning of the pathway for the skill you want — each one assumes motivation, not prior experience in that field. If you are more experienced, you can move faster; the grading, not the calendar, decides when you are done.',
      },
      { heading: '', body: 'Happy learning!' },
    ],
  },
  'why-ruqqi': {
    title: 'Why learn with Ruqqi Academy',
    blocks: [
      { heading: 'Project-Based Curriculum', body: 'You learn by shipping real projects, graded against clear standards — never by passively watching videos.' },
      { heading: 'Verifiable Certifications', body: 'Every pathway ends in a capstone and a certificate any employer can verify in one click.' },
      { heading: 'A Community That Shows Up', body: 'Learn alongside students on the same path, with weekly live sessions and people who answer.' },
      { heading: 'Priced for Real People', body: 'Start free, and pay prices set for the people the academy exists to serve — not for corporate training budgets.' },
    ],
  },
  about: {
    title: 'About Ruqqi Academy',
    blocks: [
      {
        heading: '',
        body: 'Ruqqi Academy is an online academy built on a simple belief: serious, career-changing education should be structured, practical, and within everyone\u2019s reach. We accomplish this with project-based programmes, graded capstones, and verifiable certifications across Engineering, Content Creation, Marketing, and Business.',
      },
      { heading: '', body: 'Ruqqi Academy is independently run and student-supported.' },
      {
        heading: 'The first cohort is learning now',
        body: 'Ruqqi Academy opened in November 2026. The first cohort of Go Backend Development learners is working through the programme right now — alumni stories will appear here as they graduate.',
      },
    ],
  },
};

// Pathway interest pages: the certifications shown in the homepage
// curriculum stack that are not (yet) live programmes in the catalogue.
// Each entry powers a public /pathways/<slug> page with an honest,
// forward-looking overview and a register-your-interest form (which posts
// to the existing /api/waitlist). No module counts, prices, dates or
// graduate claims are stated for these — they open as the academy builds
// them, and the interest list decides the order.

export interface Pathway {
  slug: string;
  /** Display name without the "Certification" suffix. */
  name: string;
  /** School grouping used on the homepage curriculum stack. */
  school: 'Engineering' | 'Content Creation' | 'Marketing' | 'Business' | 'Job search';
  /** Two-letter monogram shown in the curriculum row tile. */
  mark: string;
  /** Whether the page presents it as a certification. */
  certification: boolean;
  overview: string;
  outcomes: string[];
}

export const SCHOOL_ORDER = ['Engineering', 'Content Creation', 'Marketing', 'Business'] as const;

export const PATHWAYS: Pathway[] = [
  // ---------------------------------------------------------- Engineering
  {
    slug: 'full-stack-web-development',
    name: 'Full-Stack Web Development',
    school: 'Engineering',
    mark: 'FS',
    certification: true,
    overview:
      'Build complete web applications, front to back: semantic HTML and modern CSS, JavaScript and a component framework, server-side APIs, databases and deployment. This pathway is for people who want to ship whole products rather than single pages — and to understand every layer they touch.',
    outcomes: [
      'Build responsive, accessible interfaces with HTML, CSS and JavaScript',
      'Develop front-end applications with a modern component framework',
      'Design and build server-side APIs backed by a real database',
      'Add authentication, validation and secure session handling',
      'Deploy, monitor and update a production web application',
    ],
  },
  {
    slug: 'python-and-apis',
    name: 'Python and APIs',
    school: 'Engineering',
    mark: 'Py',
    certification: true,
    overview:
      "Python is the language of automation, data work and a large share of the world's backends. This pathway takes you from Python fundamentals to building, testing and documenting APIs that other developers rely on — a practical route into backend and scripting roles.",
    outcomes: [
      'Write clean, idiomatic Python with functions, modules and environments',
      'Work with files, JSON and external APIs confidently',
      'Build REST APIs with a Python web framework',
      'Test, document and version an API for other developers',
      'Automate repetitive tasks with well-structured scripts',
    ],
  },
  {
    slug: 'devops-and-cloud-foundations',
    name: 'DevOps and Cloud Foundations',
    school: 'Engineering',
    mark: 'DO',
    certification: true,
    overview:
      "Modern software is only finished when it runs reliably for other people. This pathway covers the operational craft — Linux, containers, CI/CD and cloud infrastructure — that turns 'works on my machine' into a service a whole team can trust.",
    outcomes: [
      'Administer Linux servers and automate routine operations',
      'Package applications with Docker and run them with Compose',
      'Build CI/CD pipelines that test and deploy on every change',
      'Provision and manage core cloud services safely',
      'Monitor services and respond to incidents with a runbook',
    ],
  },
  // ------------------------------------------------------ Content Creation
  {
    slug: 'youtube-automation',
    name: 'YouTube Automation',
    school: 'Content Creation',
    mark: 'YA',
    certification: true,
    overview:
      'Build a channel as a system rather than a hobby: choosing a niche with evidence, scripting for retention, producing efficiently — including faceless formats — and reading analytics to decide what to make next. For creators who want a repeatable process standing behind every upload.',
    outcomes: [
      'Research niches and competitors with data, not guesswork',
      'Write scripts structured to hold attention to the end',
      'Run a production workflow for faceless and on-camera formats',
      'Design thumbnails and titles that earn the click honestly',
      'Read channel analytics and turn them into a content plan',
    ],
  },
  {
    slug: 'video-production-and-editing',
    name: 'Video Production and Editing',
    school: 'Content Creation',
    mark: 'VP',
    certification: true,
    overview:
      'From first frame to final export: planning shoots, capturing clean picture and sound, and editing with pace and intent. This pathway is for people who want their videos to look and sound deliberate — on modest equipment as well as professional gear.',
    outcomes: [
      'Plan shoots with shot lists, scripts and schedules',
      'Capture clean video and audio in real-world conditions',
      'Edit for story and pace in a professional editor',
      'Use colour, captions and sound design with intent',
      'Export and deliver correctly for each platform',
    ],
  },
  {
    slug: 'content-creation-foundations',
    name: 'Content Creation Foundations',
    school: 'Content Creation',
    mark: 'CC',
    certification: true,
    overview:
      'The starting point for a creator career: finding your subject, understanding how platforms distribute work, and building a publishing rhythm you can actually sustain. You finish with a working content system — ideas, formats, a calendar, and the core production skills every platform rewards.',
    outcomes: [
      'Choose a niche and audience you can serve consistently',
      'Generate and test content ideas systematically',
      'Produce solid short-form and long-form content',
      'Build a realistic publishing calendar and stick to it',
      'Understand how platforms distribute and reward content',
    ],
  },
  // ------------------------------------------------------------ Marketing
  {
    slug: 'facebook-ads-mastery',
    name: 'Facebook Ads Mastery',
    school: 'Marketing',
    mark: 'FA',
    certification: true,
    overview:
      "Run Meta advertising as a disciplined craft: correct tracking, honest creative, structured testing and budget decisions based on evidence. Built for people who will spend real money — their own or a client's — and need to be able to defend every pound of it.",
    outcomes: [
      'Set up Ads Manager, pixels and conversion tracking correctly',
      'Structure campaigns, ad sets and audiences that can scale',
      'Write and brief ad creative that respects the reader',
      'Run structured tests and read results without self-deception',
      'Report performance clearly to a client or employer',
    ],
  },
  {
    slug: 'social-media-marketing',
    name: 'Social Media Marketing',
    school: 'Marketing',
    mark: 'SM',
    certification: true,
    overview:
      'Marketing on social platforms is a system, not a posting habit. This pathway covers strategy, content planning, community management and measurement — how a brand earns attention repeatedly and turns it into enquiries and sales.',
    outcomes: [
      'Build a channel strategy tied to business goals',
      'Plan content pillars and a month of posts in advance',
      'Write posts, hooks and calls to action that fit each platform',
      'Manage comments and community professionally',
      'Measure reach, engagement and conversion — and report them plainly',
    ],
  },
  {
    slug: 'seo-and-content-marketing',
    name: 'SEO and Content Marketing',
    school: 'Marketing',
    mark: 'SE',
    certification: true,
    overview:
      'Search is where buyers go looking. This pathway teaches how search engines rank pages, how to research what people actually ask, and how to plan and write content that compounds — bringing in readers and customers month after month.',
    outcomes: [
      'Understand how search engines crawl, index and rank pages',
      'Research keywords and search intent with free and paid tools',
      'Fix the technical basics: structure, speed, metadata, internal links',
      'Plan a content calendar around topics, not guesses',
      'Write articles that rank and still read well to humans',
    ],
  },
  // ------------------------------------------------------------- Business
  {
    slug: 'business-automation-with-ai',
    name: 'Business Automation with AI',
    school: 'Business',
    mark: 'BA',
    certification: true,
    overview:
      "Put modern AI tools to work inside a small business: drafting, follow-up, scheduling, invoicing and reporting — the repetitive work that eats an owner's week. Practical and tool-by-tool, with a human always approving anything a customer will see.",
    outcomes: [
      "Map a business's repetitive work and spot what to automate first",
      'Set up AI assistants for drafting, summaries and follow-up',
      'Connect tools with automation platforms and simple workflows',
      'Keep a human approval step wherever customers are affected',
      'Measure time saved and costs before scaling anything',
    ],
  },
  {
    slug: 'start-and-grow-a-service-business',
    name: 'Start and Grow a Service Business',
    school: 'Business',
    mark: 'SB',
    certification: true,
    overview:
      'For skilled people who want clients, not just a job: choosing an offer, pricing it, finding the first customers and delivering work that gets referred. This pathway treats freelancing and small agencies as businesses, with numbers that have to add up.',
    outcomes: [
      'Define an offer a specific customer can say yes to',
      'Price work on value and costs, not anxiety',
      'Find first clients through outreach, referrals and platforms',
      'Write proposals and contracts that protect both sides',
      'Manage delivery, invoicing and cash flow like a business',
    ],
  },
  {
    slug: 'e-commerce-foundations',
    name: 'E-commerce Foundations',
    school: 'Business',
    mark: 'EC',
    certification: true,
    overview:
      'Sell products online without the hype: choosing what to sell, setting up a store that converts, handling payments, fulfilment and returns, and bringing in traffic that pays for itself. Built for first-time sellers and small retailers moving online.',
    outcomes: [
      'Choose products and a niche with real demand signals',
      'Set up a store with clean product pages and checkout',
      'Handle payments, shipping, returns and customer messages',
      'Bring in traffic through search, social and email',
      'Read store numbers and fix the weakest step first',
    ],
  },
  // ----------------------------------------------------------- Job search
  {
    slug: 'portfolio-and-capstone-review',
    name: 'Portfolio and Capstone Review',
    school: 'Job search',
    mark: 'PF',
    certification: false,
    overview:
      'Your capstone is the strongest evidence you own — this review pathway helps you present it properly: a portfolio that shows the work, explains the decisions behind it, and gives an employer a clear reason to start a conversation.',
    outcomes: [
      'Select and present project work an employer can evaluate quickly',
      'Write case studies that show decisions, not just screenshots',
      'Polish code samples, demos and READMEs to a professional standard',
      'Build a personal site or profile that ties the evidence together',
    ],
  },
  {
    slug: 'technical-interview-preparation',
    name: 'Technical Interview Preparation',
    school: 'Job search',
    mark: 'TI',
    certification: false,
    overview:
      'Interviews reward preparation as much as knowledge. This pathway covers the formats employers actually use — screening calls, technical questions, take-home tasks and system discussions — with practice structured around honest feedback.',
    outcomes: [
      'Prepare concise, evidence-based answers about your experience',
      'Practise the technical question styles used in your field',
      'Approach take-home tasks with a plan and a time budget',
      'Handle salary and logistics conversations professionally',
    ],
  },
  {
    slug: 'freelance-client-playbook',
    name: 'Freelance Client Playbook',
    school: 'Job search',
    mark: 'FC',
    certification: false,
    overview:
      'A practical playbook for winning and keeping freelance clients: positioning, first conversations, proposals, pricing, and the delivery habits that turn one project into a relationship. For graduates taking their skills to market independently.',
    outcomes: [
      'Position your skills for a specific kind of client',
      'Run discovery calls that qualify as much as they sell',
      'Write proposals with scope, price and terms in plain language',
      'Set boundaries and communication rhythms clients respect',
    ],
  },
];

export function getPathway(slug: string): Pathway | null {
  return PATHWAYS.find((p) => p.slug === slug) ?? null;
}

export function pathwayTitle(p: Pathway): string {
  return p.certification ? `${p.name} Certification` : p.name;
}

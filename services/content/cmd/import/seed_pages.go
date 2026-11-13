package main

// Marketing-page seed copy (Phase 5).
//
// The dedicated /faq, /why-ruqqi, /about and /contact pages do not
// exist as page.tsx files in the live site — the copy lives in the
// homepage sections and the footer, which the frontend plan
// (REBUILD-FRONTEND-PLAN.md §"New marketing pages") turns into
// dedicated pages reading from this service. The seed below is a
// verbatim transcription of that live copy; nothing is invented.
//
//   - faq: the FAQS list + section heading in src/app/page.tsx
//     (section "Frequently asked questions", sign-off "Happy
//     learning!").
//   - why-ruqqi: the PRINCIPLES list + band heading "Why learn with
//     Ruqqi Academy:" in src/app/page.tsx.
//   - about: the mission footer in src/app/layout.tsx ("Ruqqi
//     Academy is an online academy built on a simple belief…",
//     "Ruqqi Academy is independently run and student-supported.")
//     plus the "The first cohort is learning now" band in
//     src/app/page.tsx.
//   - contact: NO live copy exists. The live site has no contact
//     page — only a mailto: link to SUPPORT_EMAIL (src/lib/email.ts;
//     unset in .env.example, value "") in the footer/menu. The owner
//     supplied the support address on 2026-11-13
//     (megaman9237@yahoo.com — the email they signed up for Muse
//     with, NOT their GitHub address) as a stopgap until they settle
//     a domain name and domain email, so the page is seeded with one
//     block carrying that address. When the domain email is ready,
//     change the block here AND the support_email setting
//     (PUT /admin/settings) — the settings row wins over the env
//     fallback for notifications.
type seedBlock struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
}

type seedPage struct {
	Slug   string
	Title  string
	Blocks []seedBlock
}

var seedPages = []seedPage{
	{
		Slug:  "faq",
		Title: "Frequently asked questions",
		Blocks: []seedBlock{
			{
				Heading: "How do I earn a Ruqqi certification?",
				Body:    "For each certification, you complete the programme's guided sessions, pass its graded projects and exams, and defend a final capstone project. Pass the programme at 70% or above — and the capstone at 75% — and the certificate is issued to your account, verifiable by anyone with the link.",
			},
			{
				Heading: "Is Ruqqi Academy really free to start?",
				Body:    "Yes. You can create an account and start learning free, including full preview lessons from every school. Some programmes are free entirely while the academy builds its first cohorts.",
			},
			{
				Heading: "I am a beginner. Where should I start?",
				Body:    "Start at the beginning of the pathway for the skill you want — each one assumes motivation, not prior experience in that field. If you are more experienced, you can move faster; the grading, not the calendar, decides when you are done.",
			},
			{
				Heading: "",
				Body:    "Happy learning!",
			},
		},
	},
	{
		Slug:  "why-ruqqi",
		Title: "Why learn with Ruqqi Academy",
		Blocks: []seedBlock{
			{
				Heading: "Project-Based Curriculum",
				Body:    "You learn by shipping real projects, graded against clear standards — never by passively watching videos.",
			},
			{
				Heading: "Verifiable Certifications",
				Body:    "Every pathway ends in a capstone and a certificate any employer can verify in one click.",
			},
			{
				Heading: "A Community That Shows Up",
				Body:    "Learn alongside students on the same path, with weekly live sessions and people who answer.",
			},
			{
				Heading: "Priced for Real People",
				Body:    "Start free, and pay prices set for the people the academy exists to serve — not for corporate training budgets.",
			},
		},
	},
	{
		Slug:  "about",
		Title: "About Ruqqi Academy",
		Blocks: []seedBlock{
			{
				Heading: "",
				Body:    "Ruqqi Academy is an online academy built on a simple belief: serious, career-changing education should be structured, practical, and within everyone's reach. We accomplish this with project-based programmes, graded capstones, and verifiable certifications across Engineering, Content Creation, Marketing, and Business.",
			},
			{
				Heading: "",
				Body:    "Ruqqi Academy is independently run and student-supported.",
			},
			{
				Heading: "The first cohort is learning now",
				Body:    "Ruqqi Academy opened in November 2026. The first cohort of Go Backend Development learners is working through the programme right now — alumni stories will appear here as they graduate.",
			},
		},
	},
	{
		Slug:  "contact",
		Title: "Contact",
		Blocks: []seedBlock{
			{
				Heading: "Email us",
				Body:    "You can reach Ruqqi Academy at megaman9237@yahoo.com — we read every message.",
			},
		},
	},
}

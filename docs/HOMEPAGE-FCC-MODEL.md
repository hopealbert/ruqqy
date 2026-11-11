# Ruqqi Academy Homepage — freeCodeCamp Model (Design Brief & Full Writeup)

Direction set by the user 2026-11-11: copy freeCodeCamp's design architecture and principles. **Do NOT build the homepage around the flagship programme.** Present Ruqqi as a full academy from the start — four schools (Engineering, Creator, Marketing, Business), every pathway shown as a real certification programme. Reference captures: `design-refs/freecodecamp-*.png` (supplied by the user).

## The freeCodeCamp principles being copied

1. **One promise, one action.** The hero is a single huge sentence + a single amber button, repeated through the page ("Get started").
2. **Radically compact header.** Almost nothing is visible: a search field, the centred wordmark, Sign in — everything else is packed into ONE "Menu" dropdown (Curriculum, Catalog, Forum, News, Contribute… + a Night Mode toggle). Navigation chrome never competes with content.
3. **Proof early, proof plain.** Right under the hero: one line of outcome proof + a row of employer names. No hype paragraphs.
4. **The curriculum IS the catalogue.** Programmes are a calm vertical stack of full-width certification rows (icon + name + chevron), grouped under plain subheads. No card grid, no marketing tiles — the list itself is the design.
5. **Alumni stories, told straight.** Stacked horizontal cards: photo, name, place, job title, one honest paragraph. Then the same single CTA again.
6. **"Why us" as four short icon points on a dark band** — community, affordability, certifications, curriculum — each one line.
7. **Mission footer.** A plain-language mission paragraph, practical link columns (their "Trending Guides"), legal small print. The institution sounds like a cause, not a funnel.

Ruqqi's own principles, stated the same way (these headline the "Why learn with Ruqqi Academy" band):
- **Learn by building, not by watching.** Every programme is graded projects and a capstone, not video playlists.
- **Pathways, not playlists.** A certification is a complete route from first lesson to job-ready proof.
- **Proof you can show.** A verifiable certificate + a portfolio of real work at the end of every pathway.
- **Priced for real people.** Start free; the full academy stays within reach of the people who need it most.

## The homepage, section by section (full writeup)

### Header (compact, dark ink bar)
- Left: search field — placeholder "Search programmes, lessons, topics…"
- Centre: **Ruqqi Academy** wordmark.
- Right: a visible **Blog** link (the ONE exception to the everything-in-the-menu rule — the user publishes posts regularly, 2026-11-11, so the blog earns a permanent spot) + a **Menu** button (dropdown) + amber **Sign in** button.
- Menu dropdown contents: All Programmes · Curriculum · Why Ruqqi · Community · Blog · FAQ · About · Contact — divider — Dark mode toggle.

### Blog placement (user direction 2026-11-11 — "blogs should be given a good spot")
1. **Header:** permanent visible Blog link (above).
2. **Homepage section** "From the Ruqqi Blog" — 3 latest-post cards (category tag, title, one-line excerpt, read time) + "Read all articles →", placed between the testimonials and the curriculum stack. Mock posts for design: "From Hello World to HTTP Server: Your First Week of Go" (Engineering) · "The Anatomy of a Video That Earns Its First Million Views" (Creator) · "Five Automations Every Small Business Should Be Running" (Business).
3. **Menus:** Blog also remains a Menu item in visitor, student and admin menus (previous message's lists stand as settled with this amendment).

### Hero (soft warm gradient, photo of learners blended right)
- H1: **Build Your Skills. Prove Them.**
- Subline: "Advance your career with structured, project-based programmes in Engineering, Content Creation, Marketing, and Business — learn in your browser, and graduate with real work and a verifiable certificate."
- Button: **Get started (it's free)**
- Small line under: "No card required · Learn at your own pace · Certificates verifiable by employers"

### Proof strip
- Line: "Ruqqi graduates put their skills to work in roles such as" — Backend Developer · Content Creator · Media Buyer · Operations Lead · Freelance Consultant *(role-based proof; employer-logo row is a mock placeholder in design.)*

### Why learn with Ruqqi Academy (dark band, 4 icon points)
1. **Project-Based Curriculum** — "You learn by shipping real projects, graded against clear standards — never by passively watching videos."
2. **Verifiable Certifications** — "Every pathway ends in a capstone and a certificate any employer can verify in one click."
3. **A Community That Shows Up** — "Learn alongside students on the same path, with weekly live sessions and people who answer."
4. **Priced for Real People** — "Start free, and pay prices set for the people the academy exists to serve — not for corporate training budgets."
- Button: **Start Learning Now (it's free)**

### Alumni testimonials (mock copy for design — replace with real alumni before any public claim)
Heading: "Here is what our alumni say about Ruqqi Academy:"
1. **Amara Okafor — Lagos, Nigeria — Backend Developer at a fintech company.** "I had written code for years but never in Go, and never in a structured way. Ruqqi's pathway took me from my first Go program to a capstone I could actually show in interviews. The grading kept me honest — I couldn't skip the hard parts. Three months after finishing, I signed my first backend contract."
2. **Daniel Kiprop — Nairobi, Kenya — YouTube Creator, 210,000 subscribers.** "I treated my channel like a hobby for two years. The Creator programme taught me systems — research, scripting, production, automation — and my channel became a business. The capstone was my own channel relaunch. It paid for the course many times over."
3. **Sara Mitchell — London, United Kingdom — Media Buyer & Agency Owner.** "Most marketing courses sell motivation. Ruqqi's Facebook Ads programme made me build real campaigns, with real budgets and real reporting, before I ever touched a client's money. I left with a certification, a portfolio of case studies, and my first three clients."

### Curriculum (the catalogue — stacked certification rows, grouped)
Heading: **"Recommended curriculum:"**

**Engineering**
- Go Backend Development Certification
- Full-Stack Web Development Certification
- Python and APIs Certification
- DevOps and Cloud Foundations Certification

**Content Creation**
- YouTube Automation Certification
- Video Production and Editing Certification
- Content Creation Foundations Certification

**Marketing**
- Facebook Ads Mastery Certification
- Social Media Marketing Certification
- SEO and Content Marketing Certification

**Business**
- Business Automation with AI Certification
- Start and Grow a Service Business Certification
- E-commerce Foundations Certification

Sub-block: **"Try a free preview lesson:"** — row: "Go — Your First HTTP Server" · row: "YouTube — Anatomy of a Viral Video"
Sub-block: **"Prepare for the job search:"** — Portfolio and Capstone Review · Technical Interview Preparation · Freelance Client Playbook

*(Rows are full-width, icon left, title, chevron right — exactly freeCodeCamp's pattern. In the design, every row is a live-looking link; the academy is presented as complete.)*

### FAQ (plain text Q&A, freeCodeCamp style)
- **How do I earn a Ruqqi certification?** "For each certification, you complete the programme's guided sessions, pass its graded projects and exams, and defend a final capstone project. Pass the programme at 70% or above — and the capstone at 75% — and the certificate is issued to your account, verifiable by anyone with the link."
- **Is Ruqqi Academy really free to start?** "Yes. You can create an account and start learning free, including full preview lessons from every school. Some programmes are free entirely while the academy builds its first cohorts."
- **I am a beginner. Where should I start?** "Start at the beginning of the pathway for the skill you want — each one assumes motivation, not prior experience in that field. If you are more experienced, you can move faster; the grading, not the calendar, decides when you are done."
- **I don't see the tool I want to learn in the curriculum.** "The four schools cover thousands of lessons and projects across engineering, creation, marketing and business. Use the search — if a skill matters to your career, it is very likely already here, or on the academy's roadmap."
- Closing line: "Happy learning!" + button **Get started (it's free)**

### Footer (mission style)
- Left column: "Ruqqi Academy is an online academy built on a simple belief: serious, career-changing education should be structured, practical, and within everyone's reach. We accomplish this with project-based programmes, graded capstones, and verifiable certifications across Engineering, Content Creation, Marketing, and Business." + "Ruqqi Academy is independently run and student-supported."
- Link columns: **Popular Pathways** (Go Backend Development · YouTube Automation · Facebook Ads Mastery · Business Automation with AI · Full-Stack
…[truncated 615 chars]
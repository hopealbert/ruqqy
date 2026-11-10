GO BACKEND ENGINEERING CURRICULUM
    GO205
    DevOps for Go Backends
    Semester 2 · Block 6 · Course Pack
    24 sessions · 48 contact hours · Go 1.27.3
    
    Build once. Promote the same artefact. Deploy by script. Roll back by design.
  


## Contents


## How to use this pack

This pack is the complete self-study text for GO205. Each of the 24 chapters is one session of about two hours, at roughly 35% theory and 65% hands-on work. Sessions run in order and assume the ones before; the four weeks build one system — the Capstone e-commerce order system — from a container image to a deployed, rollback-proven production service.

**What you need before Session 1:** GO102's and GO106's outcomes (a working Go HTTP service of your own), a GitHub account, a machine that runs Docker Engine with Compose v2, and — from Week 3 — a small cloud VPS or a local VM running a current Ubuntu LTS (the outline sanctions the VM as an identical-steps fallback for every server lab). Trivy is installed in Session 5, kind and kubectl in Session 19. Go 1.27.3 is the programme pin, declared in every `go.mod`; Docker and CI both read it from there.

**How each chapter is built:** objectives and a time budget; theory (the why, with mechanisms); worked examples — complete, verified material with real output; a guided lab with checkpoints; practice exercises (Core feeds your session-exercises grade; Stretch is optional depth); common errors; a summary; and verified video recommendations. Worked examples throughout use ordersvc, the pack's teaching build of the Capstone order API. You perform each session's deliverable on your own service (Weeks 1) and on the Capstone itself (Weeks 2–4).

**A note on verification, stated plainly:** the worked examples in this pack were built and executed during its production wherever the tooling allowed — every Go program compiled and ran, the deploy and rollback scripts were executed against a faithful simulation of the server layout, backups were restored and verified, YAML was parse-checked, the systemd unit passed `systemd-analyze verify`. Docker image builds, Compose runs, GitHub Actions executions, Kubernetes cluster operations, and the VPS itself require your machine — there is no Docker or cluster in the pack's build environment — and chapters say so at the point of use. Where output is shown, it is real captured output unless a chapter explicitly labels a listing as learner-machine material for you to reproduce.

**Assessment:** session exercises 20%, weekly checkpoint quizzes 15%, the course project ("Ship the Capstone") 35%, final exam 30%. Pass mark 70%. The four quizzes, the project brief, and the exam are in this pack after Session 24; every exercise solution is in the appendices — attempt the exercises first; the learning is in the attempt.


## Course syllabus (condensed)

**Course:** GO205 — DevOps for Go Backends. Semester 2, Block 6 (programme Weeks 22–25), running in parallel with GO206. Primary exit outcome EO8 (containerise, test in CI, deploy services); supporting EO5 (secrets) and EO10 (Capstone milestone). Prerequisites: GO102, GO106.

**Learning outcomes.** On completing this course you can: (1) design and build minimal, reproducible Go container images (multi-stage, scratch/distroless) and justify base choices; (2) analyse and harden images — pinned digests, scanning, non-root, least privilege — against a written standard; (3) compose multi-service local stacks with health-gated startup, seeding, and one-command workflows mirroring production topology; (4) implement environment-supplied configuration and a secrets workflow keeping secrets out of git, images, and logs, with a stated rotation practice; (5) construct a GitHub Actions pipeline enforcing format/vet/lint/test/race gates and publishing versioned images on merge; (6) deploy a Go service to a VPS under systemd behind a TLS-terminating proxy (Caddy; nginx compared) with scripted, repeatable releases; (7) execute health-gated rollbacks and evaluate when data changes make rollback unsafe; (8) deploy to a local Kubernetes cluster (Pods, Deployments, Services, ConfigMaps, Secrets) and evaluate in writing when Kubernetes is and is not the right platform; (9) deliver the Capstone DevOps milestone — the order system containerised, CI/CD-built, VPS-deployed, secrets-managed, evidenced by runbook, release records, and a rollback drill.

**Week 1 — Containers and images.** S1 Why containers (images, namespaces, cgroups) · S2 First Dockerfile · S3 Static binaries, scratch and distroless · S4 Multi-stage builds and layer caching · S5 Image hygiene, scanning, healthchecks · S6 Operating containers day to day. **Milestone: production image checkpoint.**

**Week 2 — Compose, configuration, secrets.** S7 Compose: the full local stack · S8 Compose workflows, one command · S9 Environment-supplied configuration · S10 Secrets management · S11 Build once, promote the same artefact · S12 Migrations, backups, disposable state. **Milestone: local platform checkpoint.**

**Week 3 — CI/CD and the VPS.** S13 GitHub Actions for Go · S14 Quality gates: tests, race, lint · S15 Publishing images from CI · S16 VPS provisioning and systemd · S17 Caddy reverse proxy and TLS · S18 Scripted releases and the rollback drill. **Milestone: live deployment checkpoint.**

**Week 4 — Kubernetes and the milestone.** S19 Kubernetes concepts and a first cluster · S20 Pods and Deployments · S21 Services, ConfigMaps, Secrets · S22 The platform reality check (ADR) · S23 Capstone sprint I: the full pipeline · S24 Capstone sprint II: hardening, rollback proof, evidence pack. **Milestone: GO205 Capstone DevOps milestone verification.**

**Tools:** Docker Engine + Compose v2, Trivy, GitHub Actions + GHCR, kind + kubectl, Caddy (nginx for comparison), Make and POSIX shell, golang-migrate. No paid services beyond the VPS rental; a local VM substitutes throughout.


## Exit Outcomes and Assessment at a Glance

This programme certifies ten exit outcomes (EO1–EO10). GO205's centre of gravity is EO8 — containerise, test in CI, and deploy services — with EO5 (secrets management) carried jointly with GO202's authentication work and EO10 (the Capstone) advanced to its deployment milestone. The mapping below is the one the Week 4 milestone verification uses; it is included so you can see, at any point in the course, which outcome a session's evidence feeds.


| **Outcome** | **What it claims** | **Where GO205 evidences it** |
| --- | --- | --- |
| EO5 | Secrets and sensitive configuration are handled safely across the lifecycle | Session 10's audit and delivery re-wiring; Session 16's file layout; Session 24's rotation drill |
| EO8 | Services are containerised, gated in CI, published as immutable artefacts, deployed and rolled back by procedure | Every week: the image standard (W1), the stack (W2), the pipeline and the VPS (W3), the milestone sprints (W4) |
| EO10 | The Capstone is delivered as a production-grade system with operating evidence | The course project, "Ship the Capstone"; the Session 24 evidence pack is the artefact the Week 26 defense examines |


Supporting threads run underneath: EO-level testing discipline (from GO104) is enforced as CI gates in Sessions 13–14; data competence (GO201) is operated in Sessions 7 and 12; architectural separation (GO203) is what makes the artefact/configuration split of Sessions 9–11 possible. The course assumes those outcomes and spends its hours on delivery alone — which is why its prerequisites are stated as outcomes, not as course codes to have sat through.

**Study rhythm.** The pack is written for the programme's standard week: two courses in parallel, this one in the first daily slot, roughly two hours per session at the stated theory/hands-on split. The deliverables are cumulative — each week's artefact is next week's input — so a missed deliverable is not a skipped lesson but a missing component; the milestone briefs (after Session 24) are the checklist to recover against, and Appendix F maps any weak assessment component back to the exact sessions to review. Keep the evidence as you go: screenshots, transcripts, digests, and drill logs are cheap on the day and unrecoverable a month later, and the course's grading standard — an artefact another person can open — is applied from Session 1 onwards, by you, to yourself.


## Conventions and Verification Labels

**Listings.** Code fences carry the language that matters (`go`, `sh`, `yaml`, `dockerfile`, `sql`, `ini`, `nginx`). Shell listings assume a POSIX shell on Linux; commands that differ on Docker Desktop or WSL2 are identical in substance at this course's level. Placeholders in listings wear square brackets — `[date]`, `[sha]`, `[your seconds]` — and are the only parts you should ever replace with your own values; everything else in a listing is meant to run or apply as printed. Ellipses inside captured output (`...`) mark elision of lines that do not affect the point, and chapters say when a path prefix has been shortened the same way.

**Verification labels.** This pack was produced under a rule the course itself teaches: no claim without an artefact. Worked material therefore carries one of three statuses, stated in the production record and at the point of use wherever it changes how you should read a listing. **Executed** — the program, script, or procedure was run during the pack's production and the output shown is the captured output (the Go programs, the configuration and race demonstrations, the deploy/rollback simulation, the backup round trip, the git-history leak hunt). **Syntax-verified** — the artefact was checked by a real tool but not run end-to-end in the production environment (the YAML files, the shell scripts' `bash -n`, the systemd unit under `systemd-analyze verify`). **Learner-machine** — the artefact is written for your environment and statically reviewed, because the production sandbox contains no Docker, no Kubernetes cluster, and no public VPS (all image builds, Compose runs, cluster operations, and the server labs). The distinction is not a disclaimer; it is the same evidence discipline the milestone grading applies to you, applied by the pack to itself.

**British English** is used throughout the prose; code, commands, and quoted tool output keep their original spelling, which is occasionally American and always verbatim.

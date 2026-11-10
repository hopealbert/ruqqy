# Go Backend Engineering Curriculum — Deliverables

A six-month, self-contained study programme that takes one learner — experienced in another programming language, new to Go — to a production-ready, intermediate-level Go backend developer.

**The shape of it:** 26 weeks · 2 semesters · 12 courses · 288 sessions of ~2 hours (two per study day, six study days a week, ~576 contact hours) · one running project in Semester 1 and one production-grade capstone — an e-commerce order system — built milestone by milestone across Semester 2.

**Toolchain:** Go **1.27.3**, pinned in every `go.mod` and used to compile and run every code listing in the packs (specification §8: latest stable at generation time; this supersedes the Go 1.25 line recorded at plan time — see the note in `00-Master-Plan` §5). Core stack: PostgreSQL 17 · Redis 8 · Docker + Compose · GitHub Actions · NATS (Kafka conceptual only) · Gin as the primary framework, standard library first throughout.

---

## Deliverables in this folder

| File | What it is |
|---|---|
| `00-Master-Plan.md` | The programme plan: course map, prerequisites, exit-outcome coverage matrix, calendar model, grading, technical baseline, capstone milestones. |
| `01-Course-Outlines.md` | Index and QA record for the twelve course outlines. |
| `outlines/` | The twelve approved course outlines (24 sessions each; learning outcomes mapped to exit outcomes EO1–EO10; assessment plans; video plans). |
| `GOxxx-*.pdf` × 12 | The course packs — the actual study material. One self-contained PDF per course (see table below). |
| `02-Study-Calendar.md` | The 26-week day-by-day calendar: all 288 sessions in study order, with the weekly checkpoint rhythm, block checkpoints and the two assessment weeks. |
| `03-Capstone-Brief.md` | The full capstone specification: milestone map M1–M6, per-milestone requirements, deliverables and acceptance criteria, the rubric, and the production-readiness checklist used at the Week 26 defense. |
| `04-Video-Index.md` | Every verified video in the programme, by course: 140 distinct videos counted per course (136 unique programme-wide), 277 session placements. |
| `qa/` | Phase 4 QA records: one Section 10 report and one video table per pack, the cross-course report, and the consolidated fix list. |

## The twelve course packs

| Code | Course | Pages | Block |
|---|---|---|---|
| GO101 | Go Language Fundamentals | 154 | 1 (Semester 1) |
| GO102 | Backend Engineering Foundations | 152 | 1 |
| GO103 | Idiomatic Go | 180 | 2 |
| GO104 | Testing, Debugging and Code Quality | 151 | 2 |
| GO105 | Concurrency in Go | 150 | 3 |
| GO106 | HTTP Services with Go | 150 | 3 |
| GO201 | Databases and Data Access | 150 | 4 (Semester 2) |
| GO202 | API Design, Authentication and Security | 163 | 4 |
| GO203 | Software Architecture in Go | 152 | 5 |
| GO204 | Distributed Systems and Messaging | 151 | 5 |
| GO205 | DevOps for Go Backends | 150 | 6 |
| GO206 | Observability, Performance and Reliability | 102 | 6 |
| | **Total** | **1,805 pages** | |

Each pack is self-contained: 24 session chapters in the fixed shape (objectives and time budget → theory → worked examples with real, executed output → guided lab → exercises with solutions → pitfalls → summary), four checkpoint quizzes with answer keys, the course project, a final exam with marking scheme, and appendices. Every code listing was compiled and executed against Go 1.27.3 during production, with the real output printed; the only external material in any pack is its verified videos (`04-Video-Index`).

## Assessment

Per course, fixed programme-wide: **session exercises 20% · weekly checkpoint quizzes 15% · course project 35% · final exam 30%** (theory 40% / practical 60%). **Pass mark 70%** per course. **Graduation: all 12 courses passed, and the Capstone scored at ≥75%** against the production-readiness checklist at the Week 26 defense.

## Quality assurance (Phase 4)

- Every pack was independently QA'd against the specification's Section 10 checklist (sessions, timing, executed code, solutions, verified-videos-only, language scope, terminology, prerequisites, outcome mapping, navigability) — **all 12 packs pass**. Each reviewer's code samples were re-run independently, and a cross-course pass spot-re-verified one printed claim per pack (12/12 confirmed).
- Confirmed defects were fixed and grep-verified in the rebuilt PDFs: 32 PDF fix items, 5 pack-records items and 3 programme-document items, all itemised in `qa/fix-list.md`. Among them: one pack's swapped assessment weights and mislabelled course codes, one genuine prerequisite defect (a concept used six sessions before its teaching course — now glossed at both use sites), terminology standardisations, and programme-wide alignment of chapter titles to the outlines verbatim.
- **One recorded deviation:** GO206 is 102 pages, below the specification's 150–300-page band. Its Section 10 QA passes in full — all 24 sessions, exercises, solutions and measurements are present and real — but its elaboration is thinner than its sibling packs (chapters average ~3.0 pages against ~5.4). It is recorded as a Section 7 deviation and stands **pending the owner's accept-or-expand decision**; it is not a hidden shortfall.
- Honesty labels in the packs stand as printed: material that could not be executed in the production sandbox (e.g. GO205's Docker/Kubernetes runtime labs) is labelled as such in the pack itself, and sandbox-blocked or compile-only items are never presented as run.

## How a learner works through the set

1. **Start with `02-Study-Calendar`.** It fixes the order: two sessions a day, six days a week, courses in parallel pairs per block.
2. **Study from the two packs of the current block.** For each calendar day, work the named chapter in each course's PDF — theory, worked examples, guided lab, exercises — and watch that session's videos from `04-Video-Index` where listed.
3. **Close every week with its checkpoints** (weekly milestone + checkpoint quiz in each course) and every block with its block checkpoint: a running-project stage in Semester 1, capstone milestones in Semester 2.
4. **Build the projects as you go.** Semester 1's task manager grows block by block toward the Week 13 demo; Semester 2's capstone follows `03-Capstone-Brief` milestone by milestone toward capstone v1.0 and the Week 26 defense.
5. **Track progress in the programme Space** ("Go Backend Engineering Curriculum"), which holds the course map, this calendar, per-course trackers and score forms, and the capstone milestone checklist.

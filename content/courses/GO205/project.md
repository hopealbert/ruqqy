## Course Project — Ship the Capstone (35%)

### Brief

Take the e-commerce order system built across Semester 2 — GO201's data layer, GO202's authentication, GO203's architecture, GO204's asynchronous pipeline — to a production-style delivery, using only the mechanisms this course built. The order API is the component this pack's worked examples follow; the project applies the same standard to every component of your Capstone (order API, inventory gRPC service, background worker).

### Requirements

+ **Containers.** Every component ships as a multi-stage, non-root, minimal image (scratch or distroless class) built to the course image standard: pinned bases (digest-pinned for the final submission), `CGO_ENABLED=0` static binaries, a working health signal, and a scan-and-remediation report with no unaddressed findings.
+ **Local stack.** The full system runs from one Compose command with health-gated startup (`service_healthy` / `service_completed_successfully` used correctly), migrations as a one-shot step, seed data for development, and file-based secrets — nothing sensitive in git or in any image.
+ **Configuration.** Every component loads configuration from its environment with fail-fast validation and a redacted boot summary, documented in a configuration reference table (name, purpose, default, secret or not, per-environment values).
+ **CI/CD.** GitHub Actions enforces gofmt, `go vet`, project-configured lint, the full test suite, and the race detector on every pull request, with branch protection requiring the checks. Merges to `main` and version tags publish versioned images to GHCR; `latest` is never published; the binary's version stamp, the image tag, and the git ref are one computed value.
+ **Deployment.** The system runs on a cloud VPS (or the sanctioned local-VM fallback): services under systemd with hardened units, Caddy terminating TLS with a real certificate, scripted health-gated releases (release directories + `current` symlink), and a rehearsed rollback with a drill log.
+ **Secrets.** All credentials are delivered as files or platform secrets, per-environment, with a documented rotation procedure that has been performed at least once on the live deployment.
+ **Operations evidence.** A runbook covering deploy, rollback, backup/restore, and secret rotation; a platform ADR (which may conclude "the VPS", defended against the alternatives with revisit triggers); the Kubernetes manifest set from Sessions 20–21; release records for at least two releases, one of them a rollback.

### Acceptance criteria

A grader with the repository URL and the runbook — and nothing else, asking the author nothing — can:

+ bring the stack up locally with one command and place an order against the seeded system;
+ follow the CI history from a commit to the published image digest that is live, and verify the running service's `/version` corroborates it;
+ open the live HTTPS endpoint and place an order through it;
+ execute the documented rollback and watch the previous release return, verified by its version stamp;
+ restore the database from the documented backup procedure and verify the data by content.

Each criterion is binary: it works unaided, or the project is not finished.

### Milestones inside the project

The four weekly checkpoints are the project's graded spine (see the syllabus): Week 1, the production image; Week 2, the local platform demonstrated cold; Week 3, the live deployment with a rollback drill log; Week 4, this project's evidence pack, verified item by item in Session 24.

### Marking rubric

The specification's six dimensions, applied to the project's artefacts:


| **Correctness** | Pipelines run green; deploys succeed; the rollback demonstrably restores service; acceptance criteria pass unaided. |
| --- | --- |
| **Code quality** | Dockerfiles, Compose files, workflow YAML, systemd units, and shell/Makefile scripts are clean, idiomatic to their format, and commented where non-obvious. |
| **Tests** | CI gates include the full suite under the race detector; post-deploy smoke tests exist, run, and are evidenced. |
| **Error handling** | Fail-fast configuration, health-gated releases, scripts that stop on first failure rather than deploying through an error. |
| **Documentation** | Runbook, configuration reference, tagging convention, ADR, and release records are complete enough for a stranger to operate the system. |
| **Design** | Environment parity, artefact immutability, and the secrets architecture are coherent and defended in writing. |


### Reference solution outline

A model submission is recognisable by shape rather than by novelty: the Session 4 production Dockerfile per component; the Session 7 stack extended to all components with the Session 8 override/test profile; the Session 9 loader pattern and reference table; Session 10's delivery wiring and audit report; Session 13–15 workflows as printed in this pack, adapted only in names; Session 16's layout and unit, Session 17's Caddyfile, Session 18's scripts and Makefile; the Session 20–21 manifests; the Session 22 ADR; Session 23's checklist and Session 24's evidence pack, complete. Deviations from this shape are welcome when the writing defends them — the rubric grades the defence, not the conformity.


## Weekly Milestone Briefs

The four graded checkpoints of the outline, stated as submission briefs. Each is assessed at the end of its week, alongside that week's quiz. Everything listed is an artefact that can be opened and checked — claims without artefacts score as absent.

### Week 1 Milestone — Production Image Checkpoint (Sessions 1–6)

**Submit:**
+ The production multi-stage Dockerfile (Session 4 form) for your service, with cache mounts and a pinned toolchain.
+ The size/contents comparison table (Session 3): v1 single-stage, scratch, distroless — your measured sizes.
+ The scan-and-remediation report (Session 5): scanner output before and after; every finding fixed or explicitly accepted with a reason and review date.
+ The half-page image standard for the project.
+ Evidence of the health signal: the container flipping to `(unhealthy)` when its dependency stops.
+ The container-operations runbook (Session 6), with the four broken-container diagnoses recorded by root cause.

**Pass standard:** static binary; non-root execution; pinned bases; no unaddressed findings; the image demonstrably contains no source or toolchain in its runtime stage. Graded against LO1–LO2.

### Week 2 Milestone — Local Platform Checkpoint (Sessions 7–12)

**Submit:**
+ The Capstone Compose stack: base file, development override, test profile, migrations, seed data (Sessions 7–8).
+ A cold-start demonstration from a clean checkout: one command to a working, seeded order placement (grader re-runs it).
+ The configuration reference table and the fail-fast loader (Session 9), with two-environment boot summaries from one digest.
+ The secrets audit report, before and after (Session 10): rotations evidenced, delivery re-wired to files, re-audit at zero findings.
+ The tagging-and-promotion convention note and the same-digest promotion evidence (Session 11).
+ The backup/restore runbook procedure with a completed round trip: dump, destroy, restore, rows verified by content (Session 12).

**Pass standard:** the grader's cold start succeeds unaided; the secrets audit is at zero; the restore proof names its verification content. Graded against LO3–LO4.

### Week 3 Milestone — Live Deployment Checkpoint (Sessions 13–18)

**Submit:**
+ The CI workflow with all gates and branch protection evidence, including the race-injection PR the gate stopped (Sessions 13–14).
+ The release workflow and the GHCR package record: `sha-` and version tags, digests, and the confirmed absence of `latest` (Session 15).
+ The VPS provisioning record: unit file, env-file layout with owners and modes, firewall state (Session 16).
+ The Caddy configuration and the live HTTPS endpoint, with the certificate's details (Session 17).
+ Deploy/rollback scripts and Makefile (Session 18) plus the timed rollback drill log: restoration time, what the health gate caught, the fumble note.

**Pass standard:** the endpoint serves over HTTPS; `/version` corroborates the release record; the drill log shows a genuine broken release refused and restored. Graded against LO5–LO7.

### Week 4 Milestone — Capstone DevOps Milestone Verification (Sessions 19–24)

**Submit:**
+ The Kubernetes manifest set (Sessions 20–21) with the two failure-observation notes (pod replacement; stalled rollout and undo).
+ The platform ADR with measurable revisit triggers (Session 22).
+ The Session 23 release: completed checklist with evidence, smoke output, release record.
+ The Session 24 evidence pack, complete: image, pipeline, deployment, secrets, and operations evidence, plus the final drills (rotation, restore, timed rollback/roll-forward) and the readiness review with dated verdicts.

**Pass standard:** the Session 24 self-check, performed by the grader unaided — one-command local stack, CI-to-digest traceability, an order over live HTTPS, a documented rollback executed. Graded against LO8–LO9. This pack is the course's contribution to the Week 26 Capstone defense.

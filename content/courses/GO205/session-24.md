## Session 24 — Capstone Deployment Sprint II: Hardening, Rollback Proof, and Course Close

**Session 24 of 24 · about 2 hours (30 min theory / 90 min hands-on)**

**Objectives.** Prove the deployed system is operable — secrets posture, recovery, rollback — and assemble the GO205 Capstone milestone evidence pack, checked item by item against the milestone definition. This session's deliverable is the input your Week 26 Capstone defense examines.

### Theory: the production-readiness review, delivery layer

One structured pass over everything the course built, asking of each layer "what is its state **right now**, and what is the evidence?" — the review you will repeat before every significant release of your career:


| **Layer** | **Review question** |
| --- | --- |
| Images | Running digests match the release record; images non-root; latest scan report has no unaddressed findings (Session 5's standard). |
| Pipeline | Last runs green; publishing restricted to merges and tags; no long-lived tokens exist (Sessions 13–15). |
| Server | Firewall shows exactly the intended ports; service runs under the hardened unit; SSH is key-only (Session 16). |
| Proxy / TLS | Certificate validity window healthy; renewal path automatic; HTTP redirects (Session 17). |
| Secrets | Every credential delivered as a file or platform secret, per-environment, permissions verified; rotation procedure exists and has been **performed** (Session 10, drilled below). |
| Data | Most recent backup exists, is recent enough for the business's tolerance, and has a restore test younger than the last schema change (Session 12, drilled below). |
| Releases | Rollback target identified and present on disk; drill log current (Session 18, re-drilled below). |


**Revert-first incident thinking** is the mindset the drills install: when something breaks after a change, the first move is to restore the known-good state (roll back, restore, revoke), and the diagnosis happens afterwards, on a healthy system, with users unaffected. It inverts the instinct to debug live. Every mechanism in this course — immutable artefacts, symlink switch, health gates, expand-and-contract, rotation order — exists to make the revert **cheap enough to be first**.

**What GO206 adds** (a coordination note, not content): observability — structured logging depth, metrics, tracing, profiling — and a hardening pass, all delivered **through this pipeline**: new images, same gates, same deploy scripts, same rollback. The delivery mechanism you built is the substrate; nothing in GO206 replaces it, which is why this course's evidence matters beyond its own grade.

### Deepening: a completed readiness review (model)

One row worked in full, as the standard for the rest — the **Secrets** row, on a hypothetical-but-typical submission:


> 
> **Secrets — verdict: PASS with one action.** Evidence: delivery inventory lists four credentials (database URL, Redis password, GHCR token class — none, by design: the workflow token is used — and the smoke-account password). Database URL delivered as file `/etc/ordersvc/db_url`, `0640 root:ordersvc`, verified on disk this review (`stat` output filed). Redis runs without authentication inside the backend network only; risk accepted in writing at Session 7, revisited here: accepted again, because the network boundary is the control and no other tenant shares the host — **revisit if the topology changes** (recorded as a standing note, not a silent fact). Rotation drill performed this session on the database credential: log filed, duration 3 minutes including verification; old credential revoked and confirmed refused. Grid: the `.env` on the server contains no credential values (inspected). Action: the development laptop's `secrets/` directory holds a stale pre-rotation URL file — deleted during this review; no exposure resulted (file never left the machine, confirmed by git history sweep attached). Next review: at the next release or in 30 days, whichever is sooner.
> 


The properties to imitate: verdicts are **dated observations with evidence**, not vibes; an accepted risk is written as an acceptance with its condition attached; an imperfection found during the review is recorded **and** closed in the same entry, in the open. Graders trust packs that contain a found-and-fixed blemish far more than packs claiming none existed — the former is what operating actually looks like, and the evidence standard ("an artefact another person can open") applies to this table row by row.

### The final drills

#### Drill 1 — rotate a production secret

Session 10's procedure, performed on the live deployment with the scripted guardrails (create-new-first; write the file atomically at 0600; restart; health check; only then revoke):

```text
step 1: create the NEW credential in the database first (manual)
        both old and new credentials must work before continuing
step 2: paste the new secret value (input hidden), end with Ctrl-D:
step 3: restarting service
step 4: health check
step 5: service healthy on the new credential —
        NOW revoke the old credential in the database.
```

The script's refusal path matters as much as its success path: if the health check fails it stops **before** revocation and tells you the old credential still works — the drill includes reading that branch and stating when you would meet it. Evidence for the pack: the drill log line (date, which credential, success), never the values.

#### Drill 2 — restore the database from backup

Restore Session 23's pre-release backup into a scratch database (not over production — the drill proves the **procedure**, and production is not the practice range), then verify by content: the known orders, queried and compared. Session 12's round trip, repeated against the real artefact at production distance. Evidence: dump filename, restore duration (your recovery-time data point), verification query output.

#### Drill 3 — final timed rollback and roll-forward

Session 18's drill, once more, against the two real releases now on the server: rollback to the previous version, verify `/version` and the smoke path, roll forward again. Beat your Session 18 time; log both. Evidence: the drill log with times and version witnesses.

### Guided lab: assemble the evidence pack

(Course-closing lab; core lab 24. The pack is checked against the milestone definition — containers, CI/CD pipeline, VPS deployment, secrets management — plus this week's Kubernetes artefacts.)

+ Work the readiness review table top to bottom on the live system; record a verdict and evidence link per row. Any row that fails gets fixed **now**, inside the sprint, or written into the pack as a known gap with a remediation date — the one unacceptable verdict is "not checked".
+ Perform the three drills; file their logs.
+ Assemble the pack, in the milestone's own order:
  - Image evidence: production Dockerfile, image standard, latest scan-and-remediation report, digests of the live releases.
  - Pipeline evidence: workflow files, run history links for the milestone release, branch protection screenshot/record.
  - Deployment evidence: unit file, env-file layout (values redacted), Caddyfile, the release records for at least two releases — one of them a rollback (the drills supply it).
  - Secrets evidence: the audit report (before/after), the rotation drill log, the delivery inventory (which secret, which mechanism, which permissions).
  - Operations evidence: runbook (deploy, rollback, backup/restore, rotation), backup/restore drill log with timings.
  - Platform judgment: the Session 22 ADR; the Kubernetes manifest set (Sessions 20–21).
+ Self-check against the project acceptance criteria, in the grader's voice: from the repository alone, can a stranger bring the stack up in one command, trace CI to the live digest, place an order over HTTPS, and execute the documented rollback — without asking you anything? Walk all four, literally, as the final act of the course.


> ***Guided lab.***
>
> 
> the **GO205 Capstone milestone evidence pack**, complete, every claim inside it backed by an artefact another person can open. If a claim rests on "it worked when I ran it", the evidence is missing — produce it or downgrade the claim. This standard, applied to yourself, is the course's real graduation requirement.
> 


### Practice exercises

+ **(Core)** Core lab 24: the three drills plus the complete evidence pack.
+ **(Core)** Write the course's final reflection (one page): which single mechanism in this course would have prevented the most pain in systems you have previously built or used — and which of the course's disciplines you expect to decay first under deadline pressure, with the countermeasure you are installing now (a checklist item, a gate, a script) to protect it.
+ **(Core)** Handover test: give the runbook (only) to a peer and watch them execute a rollback on your system without speaking. Every question they need to ask is a runbook defect; fix each before submission.
+ **(Stretch)** Forward-look: draft the GO206 readiness addendum — the five observability questions this deployment currently cannot answer (for example: "what is the p95 latency of POST /orders since the release?"), each mapped to the pipeline change that will deliver its answer next course. It will be marked as a planning artefact only — but it is the correct first page of next term's work.

### Common errors and pitfalls

- **Evidence assembled from memory at the end.** The pack's standard — an artefact another person can open — is unmeetable by recollection. Everything in it was produced **during** the sprints; this session organises and verifies, it does not recreate.
- **Drills performed gently.** A rollback drill that starts from "let me just check everything is fine first" rehearses a ceremony, not a recovery. Session 18's rule holds at the final: break it for real, clock running, then revert-first.
- **Redaction lapses in the pack itself.** Evidence packs get shared — with graders, with teams, in portfolios. A screenshot with a live credential converts the course's best artefact into Session 10's next case study. Redact as you file, and re-scan the pack before submission.
- **Declaring the system "done".** The review table is a snapshot with dates. The course closes; the system's operations do not — the pack's final page names the review's next scheduled run and its owner (you).

### Session summary


> ***Key points.***
>
> 
> The course ends where professional delivery lives: not in the building but in the **evidence** — a readiness review with verdicts, three drills performed on the live system (rotate, restore, roll back and forward), and an evidence pack a grader can verify without asking the author anything. Underneath every item sits the course's single idea, now visible end to end: delivery that is repeatable, verifiable, and boring — one artefact, gated by machines, deployed by script, reversible by design, its secrets filed and rotated, its data backed up and **proven** restorable. GO206 builds observability on top of this foundation, through this very pipeline. The pipeline is yours now; keep it boring.
> 


### Recommended videos

- **Docker Tutorial for Beginners [FULL COURSE in 3 Hours]** — TechWorld with Nana, about 2 h 50 min. The segment **Deploy our containerized app** at 2:19:06 is a useful final comparison: watch another complete delivery path and note, against your evidence pack, which of its steps your pipeline performs with more evidence — and which with less. https://www.youtube.com/watch?v=3c-iBn73dDE

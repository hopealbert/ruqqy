## Final Exam (30%)

Theory 40% · Practical 60% · Pass mark 70% (course level). Suggested time: 90 minutes theory, 3 hours practical. The theory paper is closed-book; the practical is performed live on a provided environment, with the course runbook format expected.

### Part A — Theory (40%)

Answer all six questions. Marks are for mechanism, not command recall: each answer should state **what happens and why**.

+ **Layer caching (7 marks).** A Dockerfile copies the full source tree, then runs `go mod download`, then builds. A one-line change in a handler triggers a full module download on the next build. Explain the invalidation rule that causes this, and give the corrected instruction order with the reason each line sits where it does. Then state what BuildKit cache mounts add beyond layer caching, and one situation in which they cannot save a build.
+ **Static linking and empty images (7 marks).** A colleague's service runs on `golang:bookworm` but exits instantly on `scratch` with `no such file or directory`, although the binary is present at the path in `ENTRYPOINT`. Diagnose fully. Your answer names the property of the binary responsible, the build flag that changes it, the command that proves it on the build machine, and two further scratch failures (with their one-file fixes) the colleague will meet next.
+ **Readiness (6 marks).** "We set `depends_on`, but the API still crashes twice before the database accepts it." Explain what `depends_on` actually ordered, why the crashes are the expected behaviour of a correct application, and the Compose mechanism that closes the gap. Name the analogous problem and mechanism in Kubernetes.
+ **Artefact identity (6 marks).** Production misbehaves; staging, "on the same code", does not. Both were built by CI from the same commit, but each environment's image was built separately. Explain why "same commit" does not settle the matter, what identity would, and the pipeline change that makes the question unaskable in future. Include the role of `latest` in your answer.
+ **Rollback and data (7 marks).** A release pairs new code with a migration that renames a column the old code reads. The deploy's health gate fails. The operator runs the rollback script; the old binary starts and crashes. Reconstruct the failure chain end-to-end, then describe the migration discipline (with the sequence for this rename) that would have kept the rollback legal.
+ **Platform judgment (7 marks).** A three-person startup, one product, steady traffic, no dedicated operations staff, is advised to "move to Kubernetes before you scale". Write the evaluation: two genuine benefits they would receive, three concrete costs they would pay, the platform you recommend for the next twelve months, and two measurable triggers that should reopen the decision.

#### Part A — Marking scheme (examiner's copy)

+ Invalidation is per-layer and flows downhill: a changed layer rebuilds itself and all successors (2). Manifests copied first isolate the download layer from source churn; download precedes source copy (2). Cache mounts persist builder-side directories across builds without entering layers (2); they cannot help when dependencies themselves change / on a cold cache with no export (1).
+ The binary is dynamically linked; its interpreter is absent on scratch; the error names the interpreter, not the file (2). `CGO_ENABLED=0` produces a fully static binary (2); proof via `file`/`ldd` ("not a dynamic executable") (1). CA certificates missing → x509 failures, fixed by copying `ca-certificates.crt` or a distroless base (1); tzdata missing → `LoadLocation` failures, fixed by copying zoneinfo or `_ "time/tzdata"` (1). (Also credit: no `/etc/passwd` → named-user failure, numeric UID or a copied passwd line.)
+ `depends_on` orders container **starts** only; PostgreSQL starting is not PostgreSQL accepting (2). A fail-fast application **should** crash rather than serve against an unready dependency (1). Healthchecks + `condition: service_healthy` (and `service_completed_successfully` for jobs) (2). Kubernetes analogue: readiness probes gating Service endpoints (1).
+ Separate builds can differ (timestamps, resolved dependencies, toolchain drift) even from identical source; evidence about one artefact does not transfer to another (2). Identity is the content digest (1). Fix: build once in CI, publish, promote the same digest across environments (2). `latest` is a mutable pointer: names no identity, cannot be pinned or rolled back to (1).
+ Chain: migration renames → new code healthy against new schema is irrelevant because the gate failed for another reason **or** the new code failed → rollback restores old binary → old binary queries the old column name against the renamed schema → crash (3). Discipline: expand-and-contract — add new column (expand), dual-write/backfill, deploy code reading new while tolerating old, contract (drop old) in a later release once rollback to pre-change code is no longer required (4).
+ Benefits (any two, concretely tied to their situation): machine-level self-healing; elastic replicas; uniform deployment model as services multiply (2). Costs (any three): control-plane/upgrade burden; debugging in layers; standing cloud spend; on-call knowledge tax on a team of three; security surface (3). A defended recommendation either way (1). Two measurable triggers — traffic numbers, service count, team size, deploy-frequency pain (1).

### Part B — Practical (60%)

**Scenario.** You are given a repository containing a broken delivery setup for a small Go service, and a fresh virtual machine. The repository's faults are representative, not exotic:

- its Dockerfile is single-stage, and a build argument carrying the database password has been used, baking the credential into the image;
- its CI workflow publishes the image tagged `latest` only;
- its deploy is a manual copy of files onto the server, with no versioning, no health gate, and no rollback.

**Tasks (in order).**

+ **Audit (10 marks).** Find and document every delivery fault in the repository, including the leaked credential's location. State the remediation for the credential itself, in the correct order of operations.
+ **Repair the image (12 marks).** Rewrite the Dockerfile to the course standard (multi-stage, static, non-root, minimal base, health signal, no secret material in any layer). Show the service running from the new image.
+ **Repair the pipeline (12 marks).** Rewrite the workflow: full quality gates (format, vet, lint, tests, race) on pull requests, and publishing on merge with an immutable version/commit tag — never `latest` — with the binary's version stamp computed from the same value.
+ **Deploy (14 marks).** Provision the VM to the course baseline (deploy user, key-only SSH, firewall), install the service under systemd with a hardened unit and file-delivered secrets, and put it behind a TLS-terminating proxy with a valid certificate for the provided name.
+ **Prove the rollback (12 marks).** Deploy a second, deliberately broken release through your scripts, and demonstrate the health gate refusing it and the previous release serving. Then execute the documented rollback procedure once more, cleanly, narrating each step's evidence (`/version` witnesses included).

**Marking.** Each task is marked against the course rubric's six dimensions as they apply: correctness of the result; quality of the artefacts produced; error handling (fail-fast, gated, stop-on-error); documentation produced as you go. The credential task is gated: a submission that "fixes" the leak by deletion without rotation scores zero on Task 1 regardless of other merit — the course's one non-negotiable. Time discipline is part of the assessment: a perfect Task 5 reached by abandoning Tasks 2–4 does not pass.

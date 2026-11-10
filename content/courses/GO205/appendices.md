## Appendix A — Exercise Solutions

Attempt every exercise before reading its solution. Lab deliverables are assessed on the evidence they produce; the solutions below state what correct evidence contains and give the reasoning answers in full.

### Session 1

+ **Inspection note.** Model definitions, in the learner's own words — accept any wording that preserves the mechanism. Image: an immutable, layered filesystem (a stack of content-addressed diffs) plus start metadata; it does nothing by itself. Container: a process run from an image, inside namespaces (PID/NET/MNT/UTS/IPC/USER visibility) and cgroups (resource limits), with a private writable layer. Registry: a store that serves image layers and manifests by name/tag, content-addressed by digest underneath. Layer: the filesystem diff one Dockerfile instruction (or one base-image step) contributes. Namespace: a kernel mechanism giving a process a private view of one system resource. Examples should come from the lab (e.g. nginx as PID 1 inside, ordinary PID outside).
+ **Prediction drill.** The disagreement: `/proc/1/cmdline` inside shows the container's entrypoint (nginx), because PID 1 in the container's PID namespace **is** nginx; host `ps` shows nginx with an ordinary large PID among all host processes, and the container's PID 1 is the host's init, a different process entirely. Same processes, two numberings — the namespace is the whole explanation.
+ **Two containers, one image.** The file is invisible in `b` because each container gets its own writable top layer over the shared image layers; writes land in the writer's layer (MNT namespace + the container's own mount stack). The image layers beneath are shared read-only — which is why the containers are cheap.
+ **Stretch — unshare by hand.** A complete answer combines `unshare -p -f --mount-proc`, `-u` with a chosen hostname, `-m` with a bind/chroot into an extracted rootfs, and runs a shell as PID 1 of the new namespace. The written note should name what Docker additionally does: image assembly and layering, networking setup (veth pairs, DNS), cgroup limits, logging capture, and lifecycle management — the runtime is bookkeeping around the same kernel primitives.

### Session 2

+ **Core lab 2.** A correct submission: Dockerfile with a pinned `golang` tag (full version, no `latest`), `.dockerignore` including `.git` and `.env`, exec-form `CMD`/`ENTRYPOINT`, and a demonstration transcript (build + run + a successful API call).
+ **Context audit.** The bloated build spends its extra time in "sending build context" (and any `COPY` layer containing the dummy changes hash, busting cache). The context is transferred to the builder before any instruction runs; `.dockerignore` shrinks both the transfer and accidental layer contents.
+ **Layer archaeology.** The `FROM golang:...` base contributes the most bytes by an order of magnitude (the toolchain layer stack); Session 3 removes it from the **runtime** image, Session 4 from the shipped artefact entirely.
+ **Stretch — ENTRYPOINT vs CMD.** With `ENTRYPOINT ["/app"]`, `docker run img /bin/true` passes `/bin/true` as an **argument** to `/app` (the service still runs, likely confused); with `CMD`, it **replaces** the command and `/bin/true` runs instead. For a service, entrypoint semantics (the container **is** the service; signals and arguments behave) are the correct default.

### Session 3

+ **Core lab 3.** The table must contain the learner's measured sizes for all three variants (v1 in the hundreds of MB; distroless and scratch in the tens, typically within a few MB of each other plus base differences), the x509 error captured verbatim from the deliberately broken scratch build, and non-root execution proven from the host side.
+ **Error reading.** (1) Is the binary static? — `file`/`ldd` on the build machine; if dynamic, rebuild `CGO_ENABLED=0`. (2) Is the path in `ENTRYPOINT` the path the binary was copied to? (3) Is the file executable and for the right architecture (`GOOS`/`GOARCH`)? Each maps to: rebuild static; fix the COPY destination/entrypoint; fix permissions or target platform.
+ **CGO and DNS.** With CGO, the binary uses the system (glibc) resolver, honouring `nsswitch` and system resolver behaviour; with `CGO_ENABLED=0`, Go's built-in resolver reads `/etc/resolv.conf` and queries DNS directly. It matters where name resolution depends on system-specific configuration (split-horizon DNS, mDNS, unusual search domains) rather than plain DNS.
+ **Stretch — four binaries.** Expected shape (ordersvc-class service): dynamic+unstripped largest (≈19 MB class), static+stripped smallest (≈13 MB class), with `-s -w` and CGO effects separable in the matrix. For a CPU-bound internal tool the conclusion is unchanged for linking (static still wins on deployability); the strip decision may flip if the tool's debugging relies on full symbol information — a legitimate, arguable difference.

### Session 4

+ **Core lab 4.** Deliverable: the two-stage Dockerfile with cache mounts and a timings table. Warm rebuilds after a one-line change should be dramatically faster with correct ordering (module download and dependency compile cached) than with the v1 ordering; absolute numbers vary by machine and are not graded — the **ratio and the layer evidence** (`CACHED` markers) are.
+ **Cache reasoning.** (a) `main.go` change: only the compile layers rebuild; download and manifest layers hit cache. (b) New dependency: the manifest layer changes → download layer and everything after rebuilds (cache mounts soften the download/compile cost). (c) `VERSION` change: only layers from the `ARG`/compile step onward — by design, since `ARG` is declared late. (d) README change: it is in `.dockerignore` (`*.md`) in the reference setup, so the context is unchanged and nothing rebuilds; without the ignore entry, `COPY . .` would change and the compile layer would rebuild pointlessly — the teaching point of the question.
+ **Merging the compile RUNs.** One `RUN` building both binaries rebuilds both when **either** source changes; split `RUN`s let the untouched binary's layer stay cached. Merging wins when the two sources change together almost always (tiny projects); splitting wins when one changes much more often (here: the service changes weekly, the probe effectively never).
+ **Stretch — UPX.** A fair report measures: compressed size (typically 30–40% of the stripped binary), a small startup cost, and notes UPX's costs — no memory sharing of the binary image, occasional antivirus false positives, and an extra build step that must itself be pinned. Either verdict passes if the measurements are real; "smaller at any price" and "never compress" both fail without numbers.

### Session 5

+ **Core lab 5.** The report: scanner output before/after, one line per finding (fixed by **what change**, or accepted with reason and review date), and the half-page image standard covering base pinning, non-root, scan cadence, and the health contract.
+ **Digest discipline.** Pinning by digest makes the build input content-addressed: the same digest is the same bytes, immune to tag moves. It does **not** protect against a vulnerable-but-pinned base ageing (hence scheduled bumps), nor against compromise of the registry account itself, nor does it say anything about your own code's vulnerabilities.
+ **Threat model (Session 2 image).** Representative points: a shell (`/bin/sh`) gives an attacker an interactive toolkit; the Go toolchain + git allow building/downloading further tooling in place; package tools (`apt`) install arbitrary software; a full Debian userland provides `curl`, editors, and compilers for persistence and exploration; more setuid binaries widen local privilege escalation. In the Session 4 image each named tool is simply absent — the attacker must bring everything, through the one exploited process.
+ **Stretch — cosign.** Sign the **digest**; verify in the promotion path before an environment accepts the image; a failed verification blocks promotion exactly like a failed health gate blocks a deploy. The standard gains a paragraph naming the key management choice (keyless/OIDC vs a stored key — with the stored key handled per Session 10).

### Session 6

+ **Core lab 6.** Runbook graded on: the four diagnoses each ending in a **root cause** (not "restarted it"), and the debugging order logs → inspect → exit code/state → networks → sidecar.
+ **Exit 137.** 137 = 128 + 9 (SIGKILL). The kernel's OOM killer sent it because the container's cgroup memory limit was exceeded. `docker inspect` shows `OOMKilled: true` (and the limit in the host config). Legitimate responses: raise the limit when the workload's honest footprint needs it (after measuring), or fix the memory growth when it does not — and record which, because the same 137 will recur for the other reason if you guess.
+ **Silent logs.** Mechanism 1: the application logs to a file inside the container (or to a stream the driver does not capture) — check by inspecting the process's open files / the app's logging config. Mechanism 2: the configured log driver discards or redirects (e.g. `none`, or a remote driver that is down) — check `docker inspect`'s `LogConfig` and the driver's own health. Both produce a running, silent container with different fixes.
+ **Stretch — sidecar visibility.** Sharing NET+PID namespaces, the sidecar sees the target's processes, sockets, and `/proc` entries — effectively everything except the target's filesystem (unless that is shared too). Implication: namespace sharing is a privilege boundary decision; on multi-tenant hosts, anything that can attach to your namespaces can read your process's world, so sidecars are granted deliberately and briefly.

### Session 7

+ **Core lab 7.** Graded evidence: the cold-start transcript (dependency-ordered startup, no crash-loop), the order placement with `db`→`cache` source transition, and the ungated variant's measured failure rate (any honest number with the conditions restored and explained).
+ **Dependency graph.** Edges: migrate → db (`service_healthy`: satisfied when `pg_isready` succeeds); api → db (`service_healthy`); api → redis (`service_healthy`: `redis-cli ping` returns PONG); api → migrate (`service_completed_successfully`: the migrate process exits 0). Three edges are readiness-of-a-server; one is completion-of-a-job — the distinction is the graph's lesson.
+ **Who consumes the API's health.** In this stack, no Compose dependent gates on the API — its consumers are external (the operator, the smoke test). In Session 18 the deploy script's health gate consumes it; in Session 20 the readiness probe does. Same signal, three consumers at three altitudes.
+ **Stretch — the worker.** Defensible edges: worker → redis `service_healthy` (its queue), worker → migrate `service_completed_successfully` (if it writes to migrated tables — usually yes), worker → db `service_healthy` directly if it connects itself rather than through the API. Each edge must name the failure it prevents; an edge "because the diagram looks tidy" fails the exercise.

### Session 8

+ **Core lab 8.** Graded on the clean-clone demonstration: only documented commands, seeded data present, test profile green.
+ **Merge reasoning.** Both ports reach the API: list fields append across files, so the merged service publishes `8080:8080` (base) **and** `9090:8080` (override). The deciding rule: for ports/volumes/expose Compose merges by appending (with per-field nuances), while scalars replace.
+ **Seeding policy.** Schema: migrations only. Reference data the app requires to function: migrations too (it is part of the system's contract, versioned with the schema, present in production). Demo data: development-only seed migrations or a seed step in the override/test profile — never in the base migration chain that production runs, and never inserted by the application at boot.
+ **Stretch — tools profile.** A correct `tools` service: one-shot (`run --rm`), mounts `./backups` writable and `./migrations`-style read-only inputs, depends on db healthy, invokes `pg_dump` with credentials delivered per Session 10 (file, not literal). The README entry is its command line, verbatim.

### Session 9

+ **Core lab 9.** Graded: the loader (single read site, defaults before validation, accumulated problems, non-zero exit), the reference table's completeness against the code (diff them: every `getenv` name appears in the table), and the two-environment boot summaries from one digest.
+ **Precedence audit.** Adding file delivery for a non-secret value: file > env > default, stated in the loader. The argument against routine file delivery for non-secrets: files add an operational artefact (creation, permissions, rotation of the **mount**) for values that gain nothing from secrecy handling; env delivery keeps non-secrets visible in `docker inspect`/unit files where operators expect them. The argument for: uniformity (one mechanism). The course's resolution — files for secrets, env for the rest — stands unless the essay engages it seriously.
+ **Classification.** Borderline cases that must carry justification include: the database URL (secret — embeds the password), a Redis address (configuration — unless it embeds auth), an API key for a **read-only public** data source (arguable; classify by the access disclosure grants, not by the word "key"), a JWT signing key (secret, always), a feature-flag payload (configuration). Delivery mechanisms named per secret: file (Compose/systemd/platform secret) or scoped CI secret for build-time needs.
+ **Stretch — JSON summary.** One JSON object on the boot line with the same redaction (`database` host/user only, password field absent rather than masked — either accepted if argued) and a `jq` one-liner extracting version/env/db-host. Non-negotiable: no code path may log the raw environment.

### Session 10

+ **Core lab 10.** The audit report: three planted findings each with vector, **rotation evidence** (what was changed, when), re-wired delivery, and the zero-findings re-audit. Reports whose remediation column says "deleted" fail the gated point of the exercise.
+ **Force-push paragraph.** Model points: every clone and fork already holds the history; CI systems and caches may retain checkouts; GitHub keeps unreachable commits addressable for a time and support can restore them; collaborators' local copies reintroduce it on the next merge. The credential must be assumed public; only rotation makes its publication harmless.
+ **Own-repo audit.** Graded on the commands actually run (`git log --all -p` greps for the project's patterns, layer inspection, log review) — a clean result with the command transcript is full marks.
+ **Stretch — guardrail CI.** The job must fail the demonstration branch (the seeded credential caught) and pass clean code; note the false-positive policy (allowlist file, reviewed) as part of a complete answer. `gitleaks` or an equivalent; a bare `grep` for one literal string is a partial answer.

### Session 11

+ **Core lab 11.** Evidence: both environments' digest strings recorded and equal; the convention note covering tag classes, who creates them, promotion mechanics, and the `latest` rule.
+ **Incident reasoning.** With digests verified identical, dead hypotheses: code differences, build differences, dependency drift between environments. Surviving hypotheses all live in the **supplied** half: configuration values, secret values (a staging credential in prod, or vice versa), data state, DNS/TLS, dependency versions **outside** the image (database engine version), and traffic shape. First checks follow that list in order of likelihood for the symptom.
+ **Retention policy.** A defensible policy: keep every digest referenced by a live or rollback-target release indefinitely (they are small — your Week 1 sizes make the arithmetic easy: tens of MB each); keep version tags for the project's support window; keep `sha-` tags for the last N merges (N sized to the 10 GB with the measured image size — show the division); garbage-collect untagged layers on the registry's schedule. Rollback targets are never collected while their release is within the rollback window.
+ **Stretch — signing in the convention.** Sign digests at publish (CI), verify at promotion (the environment's deploy step refuses an unsigned or badly signed digest), keys/OIDC handled per Session 10. The note names what a failed verification blocks: promotion itself, not merely a warning.

### Session 12

+ **Core lab 12.** Runbook entries graded for executability by a stranger: exact commands, the verification query with expected content, the announcement rule for restores, and the classification table for the learner's own stack.
+ **Classification.** Graded per component with its design reason. Watch for: queues that hold the only copy of a job (not disposable), Redis used as a primary store anywhere (not disposable), and session stores (disposable only if re-login is acceptable — say so explicitly).
+ **NOT NULL walk-through.** Deploy order failure: migration succeeds (existing rows cannot satisfy the constraint without a default/backfill — the migration itself may fail on a non-empty table, the **good** outcome) or succeeds on an empty table, then the current release's inserts fail immediately; rollback does not help because the old code also writes without the column. Expand-and-contract rewrite: add the column nullable (expand) → backfill → deploy code that always writes it → later release sets NOT NULL (contract). Each step keeps both code versions runnable.
+ **Stretch — rotation.** Correct scripts name dumps unambiguously (timestamped, sorted), prune to the retention count, and log size/duration. The design question's honest answer for most learners: dumps on the same host/disk die with the database; a complete answer moves them off-host (object storage or a second machine) and says who checks they arrived.


### Session 13

+ **Core lab 13.** Graded: workflow present at `.github/workflows/ci.yaml`, green on `main`, triggered on push and PR, toolchain via `go-version-file`, and the learner's recorded failure observations for each gate.
+ **Pinning explanation.** With `go-version-file`, `go.mod` is the pin — one file, read by CI, the Dockerfile base tag convention, and local tooling; it cannot drift without a visible diff. With a `go-version:` string, the pin lives in the workflow file, where nothing forces it to match `go.mod` — the exact drift that produces "CI's Go changed" breakage in both directions.
+ **Duplicate runs.** A branch push with an open PR triggers `push` and `pull_request` runs for the same commit. Clean scopes: (1) run CI on PRs and on pushes to `main` only (`push: branches: [main]`), so branch pushes are covered by their PR; (2) a `concurrency` group keyed on the ref with `cancel-in-progress: true`, so a superseded run dies when its replacement starts.
+ **Stretch — manual Compose job.** `workflow_dispatch` plus a job that checks out, creates the untracked prerequisites from secrets/variables, and runs the test profile. Documented use: pre-release verification and flake reproduction — deliberately **not** a merge gate in its manual form.

### Session 14

+ **Core lab 14.** Evidence set: branch protection settings, the stopped race PR (red check + disabled merge + race report excerpt), the same branch green after a real synchronisation fix.
+ **Flakiness triage.** (1) Timing assumption: the test asserts on wall-clock ordering or a fixed sleep — investigate by running with `-count=50` and reading where the assumption lives. (2) Shared fixture: tests mutate common state and pass/fail by execution order — investigate with `-shuffle=on` and per-test isolation. (3) A genuine race the detector's schedule rarely exposes: the detector reports races it **observes**; investigate by stress (`-count`, higher parallelism, CPU pressure) rather than by re-running CI until green.
+ **Costing the gate.** Compute step durations from the Actions UI/API. The argument must cite the learner's own numbers: the race step typically adds the test suite's duration again (plus instrumentation overhead). Keep on every PR when the suite is minutes-scale (the common case here); a nightly-only race gate is defensible when the suite is genuinely long — with the acknowledgement that races then merge daily and are found in batches. The course default (every PR) stands unless the numbers are extreme.
+ **Stretch — integration job.** The Compose-profile job catches what unit gates cannot: wiring faults (wrong service names, missing env, migration ordering), dependency-version behaviours, and healthcheck truth. Re-run policy written in advance: one automatic re-run for infrastructure-class failures (runner/network), never for assertion failures; two flakes in a week quarantines the test, not the standard.

### Session 15

+ **Core lab 15.** Evidence: GHCR package with a `sha-` tag and a version tag; digests agreeing between registry and local pull; `/version` == tag; a listing showing no `latest`.
+ **Permissions audit.** The diff is `packages: write`. In `ci.yaml` it must be absent because that workflow runs on pull requests — potentially fork code — and a write-capable token there turns a malicious PR into a publishing (supply-chain) attack on the project's images. Read-only is the safe default; the factory earns its one write on merged code only.
+ **Cache economics.** Method: same commit, three runs — cold (no cache), warm without export change, and a changed-dependency run — durations tabulated. Annualised saving = (cold − warm) × pushes/year; state the assumption. `mode=max` matters because it exports **all** layers (including intermediates), so a dependency change still leaves most of the cache useful; without it only final-image layers persist and mid-build changes re-pay the full build.
+ **Stretch — release record artefact.** The record contains version, digest, commit SHA, and run URL, uploaded as a workflow artefact and printed to the run summary. Graded on it existing and matching the registry's facts for the same run.

### Session 16

+ **Core lab 16.** Evidence: unit file, env layout matching the documented table (paths, owners, modes), journal excerpt showing the redacted boot summary, and the kill/reboot survival observations with journal lines.
+ **Restart policies.** (a) API: `on-failure` — a clean exit (operator stop, successful shutdown) should stay down; crashes return. A crash loop appears as repeated start/exit pairs in the journal; the operator notices via the health endpoint being down and journal growth (GO206 adds alerting). (b) One-shot migration: no restart (`Restart=no`) — its exit code **is** the result the release step reads; restarting masks failure as retry. (c) Queue-draining worker that exits 0 when empty: `on-failure` again — exit 0 means "done, stay down"; a crash means "bring me back". (`always` is for services whose clean exit is itself an anomaly.)
+ **Firewall note.** Key-only auth leaves: key theft (mitigated by passphrase/hardware keys), brute-force **noise** filling logs and auth queues, and exposure of any future SSH vulnerability to the whole internet. Restrictions: source-IP allowlist (strong, brittle when IPs change); non-standard port (labelled honestly: reduces noise, adds no real security); fail2ban (reactive, self-inflicted-lockout risk). Any one, defended with its trade-off named, passes.
+ **Stretch — second unit.** `ordersvc-green` mirrors the first with its own `current-green` symlink, `ADDR=:8081`, and its own env file; both units enabled. The comparison work belongs to Session 18's stretch.

### Session 17

+ **Core lab 17.** Evidence: certificate details from a real handshake (issuer, hostname, validity), HTTPS order flow, redirect behaviour, and the annotated nginx config as the comparison note's core.
+ **Header forensics.** The proxy adds/sets `X-Forwarded-For` (appending the client), `X-Forwarded-Proto`, `X-Forwarded-Host`/`Host` preserved, and its own connection headers; it rewrites the immediate peer to itself. Rate limiting keys on the **first** (leftmost) `X-Forwarded-For` entry as seen by the app — keying on the connection's source address limits "everyone behind the proxy" as one client, the classic self-DoS.
+ **Expired-despite-Caddy.** (1) DNS moved away (or to a proxy that blocks the challenge) — look for ACME challenge errors naming the domain in Caddy's log. (2) Port 80 blocked (cloud firewall) — challenge timeouts in the log. (3) Let's Encrypt rate limits after repeated failed issuances (staging misconfigurations are the usual cause) — the log names the limit explicitly; the cure is time plus fixing the cause, and testing against the **staging** CA meanwhile.
+ **Stretch — nginx side-by-side.** Operational differences to report: renewal mechanics (timer + reload hook vs in-process), config surface for the same outcome, failure modes each makes easy/hard. Benchmarks explicitly out of scope.

### Session 18

+ **Core lab 18.** Evidence: scripts + Makefile as specified; two deploys with `/version` witnesses; the drill log with a restoration time and an honest fumble note.
+ **State-file extension.** Insufficient case: release A→B (bad), rollback to A, then deploy C (also bad) — the single slot now names A as C's predecessor **only if** each deploy rewrote it, and a double-bad sequence can strand the "previous" pointer on a bad release. Extension: append-only history (`<timestamp> <from> <to> <result>` lines) with rollback targeting the last **known-good** entry (the last deploy whose gate passed), while the common case stays one command. Simplicity preserved: rollback still defaults to "the last good one".
+ **Gate-window argument.** For an automatic restore on timeout; against when dependencies flap independently of the release. A defensible Capstone policy: gate on the service's own health for up to 15s; if the failure signature is dependency-wide (database also unreachable from the **old** release's checks/monitoring), abort the release **without** marking the new release bad — i.e., distinguish "release unhealthy" (rollback) from "environment unhealthy" (stop, page, decide). Either policy passes if the distinction is reasoned.
+ **Stretch — blue/green comparison.** The symlink design already gives: atomic switch, instant rollback, immutable releases, zero extra runtime cost. Blue/green adds: pre-switch validation of the new version **serving real proxied traffic shape** on its own port, and rollback that does not restart the old binary (it never stopped). It costs: double resources, proxy reconfiguration in the critical path, and session/cache warmth split. An honest verdict either way, from those lists.

### Session 19

+ **Core lab 19.** Exploration notes graded on the vocabulary in the learner's own words, tied to observed objects (nodes, `kube-system` pods mapped to control-plane roles, namespaces).
+ **Limits inventory.** Graded on honesty: for a small Capstone, several rows are correctly "not yet a real risk" (machine-death healing chief among them at this scale); invented risks score worse than admitted non-risks.
+ **Vocabulary drill.** Three copies → Deployment. Stable DNS name → Service. Non-secret setting → ConfigMap. Database URL → Secret. Hostname routing into the cluster → Ingress (survey-level in this session; Session 21 gives it its paragraph).
+ **Stretch — cordon.** `Pending` pods with scheduler events naming the cordon (`node(s) were unschedulable`): desired state unmet and **visible**, healing on uncordon without re-applying anything — reconciliation observed from the other side.

### Session 20

+ **Core lab 20.** Evidence: the manifest in git; observation notes with real `kubectl` output for the pod replacement (new name/age) and the stalled rollout (`ImagePullBackOff`, old replicas serving, `rollout undo` result).
+ **Strategy arithmetic.** replicas 4, surge 1, unavailable 0: the rollout peaks at 5 pods (4 desired + 1 surge), retires an old pod only when a new one is Ready; minimum available throughout = 4. With `maxUnavailable: 1`, the floor drops to 3 — rollouts may proceed faster through degraded capacity, trading availability margin for speed.
+ **Probe judgment.** (a) This API: readiness on `/healthz` (dependency-aware — unready pods leave the endpoints); liveness on a cheaper, dependency-free signal (or `/healthz` with generous thresholds) so a database outage sheds traffic without massacring pods. (b) Stateless validator: both probes on the same simple endpoint is fine — no dependency cascade exists to amplify. Any wiring that restarts pods **because a dependency is down** fails the exercise's point.
+ **Stretch — HPA.** Observations: replica count following CPU with the HPA's decision lag visible in `kubectl get hpa` events; note the dependence on resource **requests** being set (utilisation is relative to them) — the Session 20 numbers stop being decorative here.

### Session 21

+ **Core lab 21.** Evidence: three manifests with redacted values in git; the in-cluster order transcript (DNS name, Service port, port-forward); the Secret-protection paragraph from the learner's own decode.
+ **Service types.** (a) Worker → ClusterIP (in-cluster only). (b) Developer's laptop → not a Service type at all in this course's model: `kubectl port-forward` for a lab, or an Ingress/LoadBalancer on a real staging cluster — a NodePort answer must argue why its exposure is acceptable in staging. (c) Public production → LoadBalancer (cloud) or ClusterIP behind an Ingress; in the architecture deployed **today** in this course, the honest answer notes the Capstone's production front is Caddy on the VPS (Session 17), and the cluster is the lab platform (Session 22's ADR territory).
+ **ConfigMap or Secret.** `APP_ENV` → ConfigMap. Database URL → Secret (embeds a credential). Third-party API key → Secret (disclosure grants billable access). Feature-flag set → ConfigMap. Internal TLS certificate **and its key** → Secret (the both-ways case: the certificate alone is public material and could ride a ConfigMap; the key never may — a complete answer separates the pair and classifies each half).
+ **Stretch — file delivery.** Changed: the manifest only (volume mount + env var pointing at the file); the code already speaks `_FILE` from Session 10 — that is the payoff of the convention. Buys: the value leaves the process environment (no `/proc/<pid>/environ` exposure, no child-process inheritance), aligning cluster delivery with the VPS layout exactly.

### Session 22

+ **Core lab 22.** Scenario answers graded on: a named platform, the strongest counter-argument stated fairly, and costs in the team's own currency (attention, money, failure modes). Reference shapes — Scenario A: VPS + systemd (or a Compose host), Kubernetes' tax buying unneeded insurance. Scenario B: managed Kubernetes (or at minimum a platform with elastic replicas) for the spike, with the **data tier** deliberately not first to move. Scenario C: the simplest possible host (Compose on one small VM), business-hours risk priced honestly. Divergent answers pass when the counter-argument treatment is real.
+ **Revisit triggers.** Sharpened examples: "when deploy-during-business-hours has caused two customer-visible incidents in a quarter"; "when p95 traffic exceeds the single host's measured headroom for five consecutive days"; "when a second service needs independent scaling". Numbers and owners, or the trigger is a mood.
+ **Cost appendix.** Graded on method (line items, sources, labelled estimates), not on matching any reference total.
+ **Stretch — migration sketch.** First to move: stateless services behind the existing proxy/DNS (reversible, low data risk). Last: the database. Down payments named: manifests, probes, the ADR, the digest discipline (images move unchanged — Session 11's whole point).

### Session 23

+ **Core lab 23.** Evidence: the completed checklist with artefacts (not ticks), the versioned image's registry digest, deploy transcript with the gate's verdict, `SMOKE OK` line, and the three-witness version agreement.
+ **Checklist critique.** Graded on the review's honesty: the catching item mapped to a real failure class; the ceremony item argued as incapable of failing (a checkbox that cannot be answered "no" from evidence). "Strengthen one" usually means attaching an artefact (a digest, a filename, a command output) to a bare tick.
+ **Smoke extensions.** Examples of strong additions: an authenticated flow using a dedicated smoke account (failure meaning: auth path or its config broke, distinctly from order flow) and a worker-effect check (enqueue, poll for the visible effect with a bounded timeout; failure meaning: the async path, not the API). Each check's failure meaning in one line — if a check cannot say what its failure means, it is noise.
+ **Stretch — preflight target.** The target prints: latest CI conclusion for the commit (via `gh run list`/`gh api`), the registry digest for the tag, and the live `/version` — formatted as the release record's evidence block. The human still runs the deploy; nothing in the target mutates state.

### Session 24

+ **Core lab 24.** The evidence pack, checked against Session 24's list. Grading follows the acceptance-criteria walk: the grader's four unaided acts (up, trace, order, rollback) plus the restore proof.
+ **Reflection.** No model answer; graded on specificity (a named mechanism, a named decay risk, an installed countermeasure that exists as an artefact — a gate, a checklist line, a script).
+ **Handover test.** Every peer question becomes a runbook patch; the submitted runbook is the patched version, with the questions-and-fixes noted in the drill log.
+ **Stretch — GO206 addendum.** Five unanswerable questions, each with its delivery route (logging change, metrics endpoint, tracing) expressed as a pipeline-shaped change (image/config/deploy), not as a wish.

## Appendix B — Glossary


| **Artefact** | The immutable output of a build — here, a container image identified by digest. |
| --- | --- |
| **Base image** | The image a Dockerfile stage starts FROM; its layers form the bottom of the stack. |
| **Blue/green** | Two full environments (or release slots); traffic switches between them wholesale. |
| **Build context** | The file tree sent to the image builder, minus `.dockerignore` exclusions. |
| **Cache mount** | A BuildKit mount persisting a directory (module/build caches) across builds without entering any layer. |
| **cgroups** | Kernel control groups: limits and accounting for CPU, memory, and I/O per process group. |
| **ConfigMap** | A Kubernetes object holding non-secret configuration as key-value data. |
| **Desired state** | The declared target configuration a controller continuously reconciles reality towards. |
| **Digest** | The content hash (`sha256:...`) identifying an image exactly; the artefact's true identity. |
| **Distroless** | Google's minimal base images containing runtime support files and little else — no shell, no package manager. |
| **Expand-and-contract** | Schema change in backward-compatible steps: expand (add), migrate code, contract (remove) in a later release. |
| **Fail-fast** | Validating inputs (configuration above all) at startup and refusing to run when invalid. |
| **Health gate** | An automated check the new release must pass before a deploy is allowed to succeed. |
| **Layer** | One filesystem diff in an image; each Dockerfile instruction produces one. |
| **Namespace** | A kernel mechanism giving processes a private view of a resource (PIDs, network, mounts, hostname...). |
| **OCI** | Open Container Initiative: the standards for image format and container runtimes. |
| **Promotion** | Moving an artefact to a higher environment by re-pointing that environment at the same digest. |
| **Readiness** | A workload's fitness to receive traffic now (distinct from liveness: fitness to keep running). |
| **Reconciliation** | A controller's loop of comparing desired with actual state and acting on the difference. |
| **Registry** | A service storing and serving images (layers + manifests), e.g. GHCR. |
| **Rollback** | Re-pointing traffic/service to the previous known-good artefact — never a rebuild. |
| **Scratch** | The empty base image: no files at all; everything must be copied in deliberately. |
| **Smoke test** | A small post-deploy check of user-visible behaviour through the real path. |
| **Static binary** | An executable with all dependencies linked in; needs no interpreter or shared libraries. |
| **ACME** | The protocol (used by Let's Encrypt) by which a server proves domain control and obtains certificates automatically. |
| **BuildKit** | Docker's current build engine: layer caching, cache mounts, and multi-stage execution. |
| **ClusterIP** | The default Kubernetes Service type: reachable only inside the cluster. |
| **GHCR** | GitHub Container Registry: the registry this course publishes to, authenticated by GitHub identity. |
| **Healthcheck** | A declared probe whose result marks a container or workload healthy, unhealthy, or starting. |
| **Ingress** | Kubernetes HTTP routing rules directing external traffic to Services, implemented by a controller. |
| **OOMKilled** | The state of a container whose process was killed by the kernel for exceeding its cgroup memory limit. |
| **Pod** | Kubernetes' atomic unit: one or more containers sharing a network namespace and lifecycle. |
| **ReplicaSet** | The controller maintaining a Deployment's desired pod count for one template revision. |
| **RPO / RTO** | Recovery point objective (acceptable data loss, in time) and recovery time objective (acceptable restore duration). |
| **systemd unit** | A declarative service definition: how to start, as whom, with what environment, and what happens on failure. |


## Appendix C — The Delivery Cheat Sheet

The course on one page. Every line is a rule with a session behind it.

- One artefact per release: build once in CI, identify by digest, promote untouched. (S11, S15)
- Tags are names; digests are identity; `latest` is never published. (S11)
- Manifests before source; cache mounts on; `ARG` late. (S4)
- Static or it does not ship: `CGO_ENABLED=0`, `-trimpath`, version stamped by the pipeline. (S3, S15)
- Non-root, minimal base, scanned, findings fixed or accepted **in writing**. (S5)
- Configuration is supplied, validated at boot, summarised redacted. Secrets are files; logs never carry them. (S9, S10)
- A leaked secret is rotated, never just deleted. (S10)
- `depends_on` orders starts; healthchecks gate readiness. (S7)
- Migrations are a release step, written expand-and-contract. (S12)
- A backup is a restore test that passed, verified by content. (S12)
- Deploys switch a symlink and pass a health gate, or they did not happen. Rollback re-points; it never rebuilds. (S18)
- CI checks; it never fixes. Gates are required, deterministic, and fast enough to be a conversation. (S13, S14)
- The proxy is the only public face; the app binds loopback and reads forwarded headers. (S16, S17)
- Kubernetes is a decision with revisit triggers, not a default. (S22)
- Every claim in a release record carries an artefact another person can open. (S23, S24)

## Appendix D — Command Reference

The commands this course reaches for, grouped by job. (Reference only — the chapters teach each in context.)

**Images and containers:** `docker build -t name:tag.`, `docker build -f Dockerfile.scratch.`, `docker history <image>`, `docker images --digests`, `docker run -d --name <n> -p host:container <image>`, `docker ps -a`, `docker logs -f --tail <n> <c>`, `docker inspect <c>`, `docker exec`, `docker top <c>`, `docker rm -f`, `docker rmi`, `trivy image <image>`.

**Compose:** `docker compose up --build`, `docker compose down` (`-v` only when the volume is expendable — S12), `docker compose ps`, `docker compose logs -f <svc>`, `docker compose config` (the merged result), `docker compose --profile test run --rm test`, `docker compose pull`.

**Kubernetes:** `kind create cluster`, `kubectl get pods -A`, `kubectl get nodes`, `kubectl apply -f <file>`, `kubectl describe <kind>/<name>`, `kubectl logs <pod>`, `kubectl rollout status deployment/<n>`, `kubectl rollout undo deployment/<n>`, `kubectl get endpoints <svc>`, `kubectl port-forward svc/<n> <local>:<port>`, `kubectl delete pod <pod>`.

**Server:** `systemctl status|restart|enable --now ordersvc`, `systemctl daemon-reload` (after every unit edit), `journalctl -u ordersvc -f`, `systemd-analyze verify <unit>`, `ufw status`, `ln -sfn <target> <link>`, `readlink <link>`.

**Data:** `migrate -path ./migrations -database $DATABASE_URL up|down`, `pg_dump --format=custom --no-owner`, `pg_restore --clean --if-exists --no-owner`, `pg_isready`, `redis-cli ping`.

**Git and CI:** `git log --all -p | grep`, `git grep <pattern> <rev>`, `gh run list`, `gh run view <id> --log-failed`, `git describe --tags --always --dirty`.

## Appendix E — Troubleshooting Guide


| **Symptom** | **Likely cause** | **Fix / first check** |
| --- | --- | --- |
| `exec ...: no such file or directory` on scratch/distroless | Dynamically linked binary; interpreter absent (S3) | `file`/`ldd` the binary; rebuild with `CGO_ENABLED=0`. |
| `x509: certificate signed by unknown authority` | No CA bundle in the image (S3) | Copy `ca-certificates.crt` in, or use distroless/static. Never `InsecureSkipVerify`. |
| `time: missing Location` / all times UTC | No tzdata (S3) | Copy `/usr/share/zoneinfo`, or import `_ "time/tzdata"`. |
| Container exits instantly; log shows a config error | Fail-fast validation refusing bad/missing env (S9) | Supply the named variable; the message lists every problem — read all of it. |
| Exit code 137 | OOM kill at the cgroup limit (S1, S6) | `docker inspect` → `OOMKilled`; measure, then raise the limit or fix the growth. |
| API crash-loops on stack start, then works | Start order mistaken for readiness (S7) | Healthchecks + `condition: service_healthy` / `service_completed_successfully`. |
| Service cannot resolve `db` / `redis` | Not on the same user-defined network / wrong service name (S6, S7) | Inspect network membership; DNS exists per-network and by service/container name. |
| Port published but unreachable | `EXPOSE` mistaken for publishing, or the mapping names the wrong container port (S2, S6) | `docker port <c>`; publish with `-p` / `ports:` deliberately. |
| CI fails on a YAML error pointing nowhere | Unquoted `: ` in a plain scalar (S13) | Quote the scalar; validate workflow YAML locally before pushing. |
| Race step red; plain tests green | A real data race (S14) | Read the report: it names the address, both goroutines, and the line. Synchronise; do not delete the concurrency. |
| Certificate issuance fails on the VPS | DNS not pointing at the host, port 80 blocked (cloud firewall beyond `ufw`), or ACME rate limits from repeated failures (S17) | Check DNS first, then both firewalls, then the proxy log for the CA's own words. |
| Deploy gate fails but the old release was fine | The new release is unhealthy **or** its dependency is (S18) | Read the new release's journal; distinguish release-unhealthy (gate restores automatically) from environment-unhealthy (stop and decide). |
| `rollback: release ... no longer exists` | The previous release directory was pruned (S18) | Retention policy protects rollback targets (S11); restore the artefact from the registry digest and re-create the release directory. |
| Pods `Pending` forever | Requests exceed schedulable resources, or the node is cordoned (S19, S20) | `kubectl describe pod` — the scheduler's events say which. |
| `ImagePullBackOff` | Tag does not exist or registry auth missing (S20) | Verify the tag in the registry; for private GHCR images, an image-pull secret is required — the lab's public-package default avoids this. |
| Service has no endpoints | Selector matches no **ready** pods (S21) | `kubectl get endpoints`; compare selector with pod labels; check readiness probe results. |
| Config change "not taking effect" in the cluster | Env-injected values are fixed at pod start (S21) | Roll the Deployment (template change) — configuration changes are rollouts. |


## Appendix F — What to Review If You Are Stuck

Remediation map for scores below the 70% pass mark, keyed to the component that fell short. Re-run the named milestone checkpoint after review; targeted re-assessment covers the weak component only.


| **Weak area** | **Review and re-prove** |
| --- | --- |
| Image standard (Week 1 checkpoint) | Sessions 3–5: rebuild to the standard, re-scan, rewrite the remediation report. The usual gaps: a `latest` or unpinned base, root execution, an unexamined scanner report. |
| Layer/caching questions (Quiz 1, Exam A1) | Session 4's invalidation rule and the cache-reasoning exercise (Appendix A, Session 4, exercise 2) until the four cases are instant. |
| Compose stack (Week 2 checkpoint) | Sessions 7–8 from a clean clone. The usual gap: readiness conditions replaced by retries in the application — the stack, not the code, is the fix. |
| Configuration and secrets (Quiz 2, Exam practical Task 1) | Sessions 9–10 in full, including re-running the leak-hunt until the four audit commands are reflex. The rotation-before-deletion order is the gated behaviour. |
| CI/CD (Week 3 evidence, Quiz 3) | Sessions 13–15: rebuild the workflows from the pack's listings, re-perform the break-each-gate and race-injection proofs. |
| Deployment and rollback (Week 3 checkpoint, Exam practical Tasks 4–5) | Sessions 16–18 plus a fresh timed drill. The usual gap: a rollback that exists as a script but was never executed against a genuinely broken release. |
| Kubernetes fundamentals (Quiz 4) | Sessions 19–21 labs, with the two Session 20 observations (pod replacement, stalled rollout) re-witnessed rather than re-read. |
| Platform judgment (Session 22, Exam A6) | Rebuild the ADR from the limits inventory upward; the weakness is almost always missing revisit triggers or an unstated counter-argument. |
| Project acceptance criteria | Session 24's grader's-voice walk: the failing criterion names its own session — return there, repair the mechanism, re-walk all four criteria (they share machinery). |


## Appendix G — The Reference Service in Full

ordersvc, complete and unabridged — the teaching build of the Capstone order API that every chapter's worked example draws on. Read it once through with the course behind you, and notice how much of it is this course's content wearing code: `buildVersion` is Session 4's stamp, read back by Session 11's witnesses and Session 18's drills; `loadConfig` is Session 9's loader with Session 10's `DATABASE_URL_FILE` support built in (the file wins over the variable, and the loader takes its environment and its file reader as parameters so both are testable); `summary()` is the redacted boot line Session 9 promised and Session 16's journal shows; `healthz` is Session 5's readiness contract — it pings both dependencies and answers 503 with the reason; the cache-aside `getOrder` is what made Session 7's `db` → `cache` transition visible; and the graceful shutdown in `run()` is why Session 2 insisted on exec-form entrypoints — SIGTERM reaches this code because no shell sits in between. Its companion `cmd/healthprobe` is printed in Session 5. The unit tests (not printed) cover the config loader: defaults, the missing-URL refusal, the `APP_ENV` rejection, the summary's redaction, and the `_FILE` path — all executed, with the suite also passing under the race detector (Session 14's gate, run on this code).

```go
// Command ordersvc is the GO205 teaching build of the Capstone order API
// (e-commerce order system). It is deliberately small: just enough service
// to containerise, configure, deploy, and operate for real.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx"
	"github.com/redis/go-redis/v9"
)

// buildVersion is set at release time:
//
//	go build -ldflags "-X main.buildVersion=v1.4.2"
var buildVersion = "dev"

type config struct {
	Addr        string
	DatabaseURL string // secret
	RedisAddr   string
	AppEnv      string
}

func loadConfig(getenv func(string) string, readFile func(string) ([]byte, error)) (config, error) {
	// A secret delivered as a file (Docker/Compose secrets, systemd
	// credentials) wins over the plain environment variable.
	if path := getenv("DATABASE_URL_FILE"); path != "" {
		raw, err := readFile(path)
		if err != nil {
			return config{}, fmt.Errorf("read DATABASE_URL_FILE: %w", err)
		}
		getenv = func(k string) string {
			if k == "DATABASE_URL" {
				return strings.TrimSpace(string(raw))
			}
			return os.Getenv(k)
		}
	}
	cfg := config{
		Addr:        getenv("ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
		RedisAddr:   getenv("REDIS_ADDR"),
		AppEnv:      getenv("APP_ENV"),
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.RedisAddr == "" {
		cfg.RedisAddr = "localhost:6379"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "dev"
	}
	var problems []string
	if cfg.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}
	switch cfg.AppEnv {
	case "dev", "staging", "prod":
	default:
		problems = append(problems, "APP_ENV must be one of dev, staging, prod")
	}
	if len(problems) > 0 {
		return config{}, errors.New("invalid configuration: " + strings.Join(problems, "; "))
	}
	return cfg, nil
}

// summary returns the configuration for the boot log with the database
// password redacted — secrets never reach the logs.
func (c config) summary() string {
	dsn := c.DatabaseURL
	if i := strings.Index(dsn, "://"); i >= 0 {
		rest := dsn[i+3:]
		if j := strings.Index(rest, "@"); j >= 0 {
			user := strings.SplitN(rest[:j], ":", 2)[0]
			dsn = dsn[:i+3] + user + ":***@" + rest[j+1:]
		}
	}
	return fmt.Sprintf("addr=%s env=%s redis=%s database=%s version=%s",
		c.Addr, c.AppEnv, c.RedisAddr, dsn, buildVersion)
}

type order struct {
	ID           int64     `json:"id"`
	Customer     string    `json:"customer"`
	Item         string    `json:"item"`
	Qty          int       `json:"qty"`
	TotalCents   int       `json:"total_cents"`
	CreatedAt    time.Time `json:"created_at"`
	Source       string    `json:"source,omitempty"` // "db" or "cache" — teaching visibility
	UnitPriceVal int       `json:"-"`                // set on create only
}

type server struct {
	db  *sql.DB
	rdb *redis.Client
	log *slog.Logger
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unreachable"})
		return
	}
	if err := s.rdb.Ping(ctx).Err(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "redis unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": buildVersion})
}

func (s *server) createOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Customer      string `json:"customer"`
		Item          string `json:"item"`
		Qty           int    `json:"qty"`
		UnitPriceCent int    `json:"unit_price_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if in.Customer == "" || in.Item == "" || in.Qty <= 0 || in.UnitPriceCent < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "customer, item, qty>0 and unit_price_cents>=0 are required"})
		return
	}
	o := order{Customer: in.Customer, Item: in.Item, Qty: in.Qty,
		TotalCents: in.Qty * in.UnitPriceCent}
	err := s.db.QueryRowContext(r.Context(),
		`INSERT INTO orders (customer, item, qty, total_cents)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		o.Customer, o.Item, o.Qty, o.TotalCents).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		s.log.Error("insert order", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not store order"})
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (s *server) getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id must be a number"})
		return
	}
	key := fmt.Sprintf("orders:order:%d", id)
	if cached, err := s.rdb.Get(r.Context(), key).Bytes(); err == nil {
		var o order
		if json.Unmarshal(cached, &o) == nil {
			o.Source = "cache"
			writeJSON(w, http.StatusOK, o)
			return
		}
	}
	var o order
	err = s.db.QueryRowContext(r.Context(),
		`SELECT id, customer, item, qty, total_cents, created_at
		   FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.Customer, &o.Item, &o.Qty, &o.TotalCents, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	if err != nil {
		s.log.Error("load order", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load order"})
		return
	}
	if raw, err := json.Marshal(o); err == nil {
		_ = s.rdb.Set(r.Context(), key, raw, 60*time.Second).Err()
	}
	o.Source = "db"
	writeJSON(w, http.StatusOK, o)
}

func run() error {
	cfg, err := loadConfig(os.Getenv, os.ReadFile)
	if err != nil {
		return err // fail fast: refuse to boot on bad configuration
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	log.Info("starting ordersvc", "summary", cfg.summary())

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(10)

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer func() { _ = rdb.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	s := &server{db: db, rdb: rdb, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /version", s.version)
	mux.HandleFunc("POST /orders", s.createOrder)
	mux.HandleFunc("GET /orders/{id}", s.getOrder)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
		<-sig
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutCancel()
		_ = srv.Shutdown(shutCtx)
	}()
	log.Info("listening", "addr", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ordersvc:", err)
		os.Exit(1)
	}
}
```

## Appendix H — The Model Runbook (Delivery Sections)

The runbook Session 24's evidence pack contains, in its delivery sections — the model to adapt, written for the reference layout. (Observability sections join it in GO206.)

### Deploy

Preconditions: the Session 23 checklist, completed with evidence. (1) Fetch the release artefact from the registry by digest; unpack the binary into `/opt/ordersvc/releases/<version>/` (new directory; never edit an existing one). (2) Run the migration step for this release against the production database; record its output. (3) Take the pre-release backup (see Backup) if the checklist has not already produced one within the hour. (4) `make deploy VERSION=<version>` — the script switches `current`, restarts, and gates on `/healthz`; a non-zero exit means the previous release was restored automatically: stop, read the new release's journal, and treat it as a failed release, not a partial one. (5) `make smoke` against the public HTTPS endpoint; paste the output into the release record. (6) Witness `/version` publicly and complete the record.

### Rollback

Trigger: any post-release failure attributable to the release, or on the incident lead's word — revert first, diagnose after. (1) `make rollback`. (2) Verify: `/healthz` green, `/version` shows the previous release, smoke passes. (3) Log the drill/incident entry: times, versions, witnesses. (4) If rollback itself reports the target missing or unhealthy, stop automating: name the exact target version and use `scripts/deploy.sh <version>`; if that fails, the incident is now a restore-or-forward-fix decision — escalate with the release records open. Data caveat: rollback presumes the current schema tolerates the previous code (expand-and-contract); if the release record flags a contract-phase change, do not roll back without the data plan in that record.

### Backup

`DATABASE_URL=<prod> scripts/backup.sh` — writes a timestamped custom-format dump. Schedule: every release and daily at 02:30. Storage: off-host (object storage bucket named in the project record), seven daily + four release dumps retained. Freshness is checked at every readiness review (Session 24).

### Restore

Announce first — a restore replaces data. (1) Stop the service (`systemctl stop ordersvc`) unless restoring into a scratch database for verification. (2) `DATABASE_URL=<target> scripts/restore.sh <dump>`. (3) Verify by content: the runbook's verification query (order count plus the three known reference rows for the Capstone data set) must match the dump's manifest note. (4) Restart, smoke, record: dump name, restore duration, verification output — this record is the RTO evidence.

### Secret rotation

Per credential, in the Session 10 order, via `scripts/rotate-secret.sh <file>` for file-delivered credentials: create the new credential in its system of record (both work) → script writes the file atomically (0600/0640 per the layout standard) → restart → health check → only then revoke the old credential. If the health check fails, the script stops before revocation: restore the previous file, restart, and diagnose with the old credential still valid. Record the rotation (date, credential, result) in the delivery inventory — never the values.

### Release records index

One entry per release (Session 11's five lines), filed with the checklist: version, digest, commit, pipeline run, configuration diff, migration note, rollback target, drill/incident links. The index is the first document opened in any delivery incident.

## Appendix I — Deliverables Index

Every session's deliverable and its evidence, for learners tracking completion and graders checking it:


| **S** | **Deliverable** | **Evidence** |
| --- | --- | --- |
| 1 | Container inspection note | One page, own words: image/container/registry/layer/namespace |
| 2 | Dockerfile v1 + `.dockerignore`, committed | Repo history; build + API transcript |
| 3 | Minimal images + comparison table | Three measured image sizes; captured x509 error and fix |
| 4 | Production multi-stage Dockerfile | Dockerfile with cache mounts; cold/warm timing table |
| 5 | Hardened image; scan report; image standard | Before/after scans; unhealthy flip observed |
| 6 | Container-operations runbook | Four root-cause diagnoses; unpublished-database stack |
| 7 | Capstone `compose.yaml` | Cold-start transcript; order with db→cache transition |
| 8 | Override + test profile + seeds; README commands | Clean-clone demonstration record |
| 9 | Loader refactor; configuration reference table | Two-environment boot summaries, one digest |
| 10 | Secrets audit report (before/after) | Three rotations; re-audit at zero |
| 11 | Tagging/promotion convention; same-digest proof | Two equal digest strings, recorded |
| 12 | Migration-enabled stack; backup/restore procedure | Destroyed volume; three rows verified |
| 13 | CI workflow green on the repo | Run history; each gate's failure observed |
| 14 | Complete gate set + branch protection | Race PR stopped; merge after genuine fix |
| 15 | Image-publishing pipeline | GHCR tags (`sha-`, version); no `latest` |
| 16 | VPS under systemd | Unit + layout documented; kill and reboot survived |
| 17 | Caddy HTTPS live; comparison note | Real certificate details; annotated nginx config |
| 18 | Deploy/rollback scripts; drill log | Timed rollback; broken release refused by the gate |
| 19 | Local cluster; exploration notes | Own-words object vocabulary; pod replacement witnessed |
| 20 | `deployment.yaml`; failure observations | Replacement + stalled-rollout transcripts |
| 21 | Service/ConfigMap/Secret set | In-cluster order completed end-to-end |
| 22 | Three scenario decisions; Capstone ADR | ADR with measurable revisit triggers |
| 23 | Full release via the pipeline | Completed checklist; smoke output; release record |
| 24 | Milestone evidence pack | Readiness review; rotation/restore/rollback drill logs |


## Appendix J — The Artefact Library

Every file the course's worked examples draw on, printed in full for copying and adaptation. These are the pack's verified reference artefacts: the Go programs were compiled and run during production; the shell scripts passed `bash -n` and the deploy/rollback pair was executed against the simulation layout; all YAML passed a parser; the systemd unit passed `systemd-analyze verify`. Docker, Compose, and Kubernetes execution happens on your machine, per the honesty notes in the chapters.

### Dockerfile.v1 (Session 2)

```dockerfile
# Session 2 — the first, deliberately naive Dockerfile.
# One stage: the build toolchain ships in the final image.
FROM golang:1.27.3-bookworm

WORKDIR /app
COPY . .
RUN go build -trimpath -o /app/ordersvc .

EXPOSE 8080
CMD ["/app/ordersvc"]
```

### Dockerfile — production (Sessions 4–5)

```dockerfile
# syntax=docker/dockerfile:1

# ---------- Build stage: the toolchain lives and dies here ----------
FROM golang:1.27.3-bookworm AS build
WORKDIR /src

# Dependency manifests first: this layer is cached until they change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# CGO_ENABLED=0 is the whole ballgame: a fully static binary that can
# run on an empty base image. -trimpath removes local paths; -s -w
# strips the symbol table and debug info.
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w -X main.buildVersion=${VERSION}" \
      -o /out/ordersvc .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w" \
      -o /out/healthprobe ./cmd/healthprobe

# ---------- Runtime stage: almost nothing ----------
# distroless/static already carries CA certificates and tzdata, and
# provides the nonroot user (uid 65534) — the two things scratch lacks.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ordersvc /ordersvc
COPY --from=build /out/healthprobe /healthprobe

EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/healthprobe", "http://127.0.0.1:8080/healthz"]
ENTRYPOINT ["/ordersvc"]
```

### Dockerfile.scratch (Session 3)

```dockerfile
# syntax=docker/dockerfile:1
# Session 3 variant: same build stage, scratch runtime.
# Everything the binary needs must be copied in deliberately.
FROM golang:1.27.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w -X main.buildVersion=${VERSION}" \
      -o /out/ordersvc .
# A passwd file so the process can run as a named non-root user.
RUN printf 'app:x:65534:65534::/nonexistent:/usr/sbin/nologin\n' > /out/passwd

FROM scratch
# Without these two lines: x509 failures on HTTPS calls, and UTC-only
# timestamps with wrong local times.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /out/passwd /etc/passwd
COPY --from=build /out/ordersvc /ordersvc
EXPOSE 8080
USER app
ENTRYPOINT ["/ordersvc"]
```

### .dockerignore (Session 2)

```text
.git
.github
*.md
.env
secrets/
tmp/
bin/
ordersvc-static
ordersvc-dynamic
coverage.out
```

### compose.yaml (Session 7)

```yaml
name: ordershop

services:
  db:
    image: postgres:17
    environment:
      POSTGRES_USER: orders
      POSTGRES_DB: orders
      # The postgres image reads the password from this file —
      # the secret never appears in the Compose file or the image.
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
    volumes:
      - db-data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U orders -d orders"]
      interval: 5s
      timeout: 3s
      retries: 10
    networks: [backend]

  redis:
    image: redis:8
    command: ["redis-server", "--appendonly", "yes"]
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10
    networks: [backend]

  # One-shot job: runs the migrations to completion, then exits.
  # The API waits for service_completed_successfully, not just start.
  migrate:
    image: migrate/migrate:v4.18.3
    volumes:
      - ./migrations:/migrations:ro
    environment:
      # Assembled from the developer's untracked .env for local use;
      # in the deploy pipeline the URL is built from the secret store.
      DATABASE_URL: ${DATABASE_URL:?set DATABASE_URL in .env}
    command: ["-path", "/migrations", "-database", "${DATABASE_URL}", "up"]
    depends_on:
      db:
        condition: service_healthy
    networks: [backend]

  api:
    build:
      context: .
      dockerfile: Dockerfile
      args:
        VERSION: ${VERSION:-dev}
    image: ghcr.io/example/ordersvc:${VERSION:-dev}
    environment:
      ADDR: ":8080"
      APP_ENV: ${APP_ENV:-dev}
      REDIS_ADDR: redis:6379
      # The application reads its database URL from this file
      # (DATABASE_URL_FILE support, Session 10).
      DATABASE_URL_FILE: /run/secrets/db_url
    secrets:
      - db_url
    ports:
      - "8080:8080"
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_healthy
      migrate:
        condition: service_completed_successfully
    networks: [backend, frontend]

networks:
  backend:
  frontend:

volumes:
  db-data:
  redis-data:

secrets:
  db_password:
    file: ./secrets/db_password.txt
  db_url:
    file: ./secrets/db_url.txt
```

### compose.override.yaml (Session 8)

```yaml
# Development overrides — applied automatically by `docker compose up`.
# Never used in production: production runs the base file alone.
services:
  db:
    ports:
      - "5432:5432" # reach the database from host tools while developing

  api:
    develop:
      watch:
        - action: rebuild
          path: .
          ignore:
            - secrets/
            - tmp/

  # `docker compose --profile test run --rm test` — the stack plus the
  # full test suite, from a clean checkout, with one command.
  test:
    image: golang:1.27.3-bookworm
    profiles: ["test"]
    working_dir: /src
    volumes:
      - .:/src
    command: ["go", "test", "./..."]
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks: [backend]
```

### Migrations (Sessions 7, 12)

```sql
CREATE TABLE orders (
    id          bigserial PRIMARY KEY,
    customer    text        NOT NULL,
    item        text        NOT NULL,
    qty         int         NOT NULL CHECK (qty > 0),
    total_cents int         NOT NULL CHECK (total_cents >= 0),
    created_at  timestamptz NOT NULL DEFAULT now()
);
DROP TABLE IF EXISTS orders;

-- Development seed data only — never run against production.
INSERT INTO orders (customer, item, qty, total_cents) VALUES
    ('Aisha', 'USB-C cable', 2, 2598),
    ('Ben',   'notebook',    1,  499),
    ('Chen',  'desk lamp',   1, 3499);
DELETE FROM orders WHERE customer IN ('Aisha', 'Ben', 'Chen');
```

### GitHub Actions — ci.yaml (Sessions 13–14)

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  quality:
    name: Format, vet, lint, test
    runs-on: ubuntu-latest
    steps:
      - name: Check out the repository
        uses: actions/checkout@v4

      - name: Set up Go (version read from go.mod — one pin, one place)
        uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true

      - name: Check formatting (gofmt)
        run: |
          unformatted=$(gofmt -l .)
          if [ -n "$unformatted" ]; then
            echo "These files are not gofmt-clean:"
            echo "$unformatted"
            exit 1
          fi

      - name: Vet
        run: go vet ./...

      - name: "Lint (project config: .golangci.yaml)"
        uses: golangci/golangci-lint-action@v7
        with:
          version: v2.1

      - name: Test
        run: go test ./...

      - name: Test with the race detector
        run: go test -race ./...

      - name: Coverage summary
        run: |
          go test -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out | tail -n 1
```

### GitHub Actions — release.yaml (Session 15)

```yaml
name: Release image

# Branch merges produce sha-<short> tags; version tags (v1.4.2) produce
# release tags. `latest` is never published — a mutable tag cannot be
# rolled back to, pinned, or audited.
on:
  push:
    branches: [main]
    tags: ["v*"]

permissions:
  contents: read
  packages: write # the workflow's own token may publish to GHCR

jobs:
  image:
    name: Build and publish the image
    runs-on: ubuntu-latest
    steps:
      - name: Check out the repository
        uses: actions/checkout@v4

      - name: Set up Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to GHCR
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Compute the version tag
        id: tags
        run: |
          if [ "$GITHUB_REF_TYPE" = "tag" ]; then
            VERSION="$GITHUB_REF_NAME"
          else
            VERSION="sha-$(git rev-parse --short HEAD)"
          fi
          echo "version=$VERSION" >> "$GITHUB_OUTPUT"
          echo "tags=ghcr.io/${{ github.repository }}:$VERSION" >> "$GITHUB_OUTPUT"

      - name: Build and push
        uses: docker/build-push-action@v6
        with:
          context: .
          push: true
          tags: ${{ steps.tags.outputs.tags }}
          build-args: |
            VERSION=${{ steps.tags.outputs.version }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

### .golangci.yaml (Session 14)

```yaml
# The project's lint contract (from GO104), enforced in CI (Session 14).
version: "2"
linters:
  enable:
    - errcheck
    - govet
    - ineffassign
    - staticcheck
    - unused
    - gosec
    - bodyclose
  settings:
    errcheck:
      check-type-assertions: true
formatters:
  enable:
    - gofmt
    - goimports
```

### Makefile (Session 18)

```make
# The project's operational interface (Session 18).
# VERSION is the git description: a tag when HEAD is tagged, otherwise
# the commit — an image can always be traced back to its source.
APP     := ordersvc
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
IMAGE   := ghcr.io/example/ordersvc:$(VERSION)

.PHONY: build test race lint image deploy rollback smoke
build:
	CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X main.buildVersion=$(VERSION)" \
		-o bin/$(APP) .

test:
	go test ./...

race:
	go test -race ./...

lint:
	golangci-lint run

image:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

deploy:
	scripts/deploy.sh $(VERSION)

rollback:
	scripts/rollback.sh

smoke:
	scripts/smoke.sh https://orders.example.com
```

### systemd unit (Session 16)

```ini
[Unit]
Description=Capstone order API (ordersvc)
Documentation=https://example.com/ordersvc-runbook
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=ordersvc
Group=ordersvc
WorkingDirectory=/opt/ordersvc/current
ExecStart=/opt/ordersvc/current/ordersvc
EnvironmentFile=/etc/ordersvc/ordersvc.env
Restart=on-failure
RestartSec=2s
# Hardening: the service needs its binary, its env file, and the
# network — nothing else.
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/ordersvc

[Install]
WantedBy=multi-user.target
```

### systemd env file (Session 16)

```sh
# /etc/ordersvc/ordersvc.env — owned by root, mode 0600.
# Non-secret configuration may live here; the database URL arrives as a
# file (Session 10) so the credential itself is never in this file.
ADDR=:8080
APP_ENV=prod
REDIS_ADDR=127.0.0.1:6379
DATABASE_URL_FILE=/etc/ordersvc/db_url
```

### Caddyfile (Session 17)

```text
# /etc/caddy/Caddyfile — Caddy obtains and renews the TLS certificate
# automatically via ACME. Nothing certificate-related appears here.
orders.example.com {
	reverse_proxy 127.0.0.1:8080

	encode gzip

	log {
		output file /var/log/caddy/ordersvc.log
		format json
	}
}
```

### nginx configuration (Session 17)

```nginx
# The nginx equivalent of the Caddyfile, for comparison (Session 17).
# Certificates come from Certbot: /etc/letsencrypt/live/<domain>/.
# Renewal is a separate cron/systemd timer you must not forget.
server {
    listen 80;
    server_name orders.example.com;
    location / {
        return 301 https://$host$request_uri;
    }
}

server {
    listen 443 ssl;
    server_name orders.example.com;

    ssl_certificate     /etc/letsencrypt/live/orders.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/orders.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### scripts/deploy.sh (Session 18)

```sh
#!/usr/bin/env bash
# deploy.sh <version> — health-gated release switch (Session 18).
#
# Server layout (created by the Session 16 provisioning steps):
#   /opt/ordersvc/releases/<version>/ordersvc   one directory per release
#   /opt/ordersvc/current                       symlink to the live release
#   /etc/ordersvc/ordersvc.env                  environment + secret files
#
# The new release must pass its own health check before deploy returns
# success. If the gate fails, the symlink goes back and the old release
# keeps serving. RESTART_CMD exists so the same script can be tested
# against a local simulation of this layout; production uses systemd.
set -euo pipefail

VERSION="${1:?usage: deploy.sh <version>}"
APP_ROOT="${APP_ROOT:-/opt/ordersvc}"
TARGET="$APP_ROOT/releases/$VERSION"
RESTART_CMD="${RESTART_CMD:-systemctl restart ordersvc}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8080/healthz}"

[ -x "$TARGET/ordersvc" ] || {
    echo "deploy: $TARGET/ordersvc is missing or not executable" >&2
    exit 1
}

PREVIOUS=""
if [ -L "$APP_ROOT/current" ]; then
    PREVIOUS="$(basename "$(readlink "$APP_ROOT/current")")"
fi

echo "deploy: $PREVIOUS -> $VERSION"
ln -sfn "$TARGET" "$APP_ROOT/current"
# Remember where we came from: rollback.sh reads exactly this.
printf '%s\n' "$PREVIOUS" > "$APP_ROOT/.previous-release"

echo "deploy: restarting service"
$RESTART_CMD

echo "deploy: health gate $HEALTH_URL"
for _ in $(seq 1 15); do
    if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
        echo "deploy: healthy — release $VERSION is live"
        exit 0
    fi
    sleep 1
done

echo "deploy: HEALTH GATE FAILED for $VERSION" >&2
if [ -n "$PREVIOUS" ]; then
    echo "deploy: restoring previous release $PREVIOUS" >&2
    ln -sfn "$APP_ROOT/releases/$PREVIOUS" "$APP_ROOT/current"
    printf '%s\n' "$VERSION" > "$APP_ROOT/.previous-release"
    $RESTART_CMD || true
fi
exit 1
```

### scripts/rollback.sh (Session 18)

```sh
#!/usr/bin/env bash
# rollback.sh — re-point `current` at the previous release (Session 18).
# Not a redeploy: the previous artefact was built and verified earlier;
# we only move the symlink and restart. Running rollback twice rolls
# forward again — the two releases toggle.
set -euo pipefail

APP_ROOT="${APP_ROOT:-/opt/ordersvc}"
RESTART_CMD="${RESTART_CMD:-systemctl restart ordersvc}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8080/healthz}"
STATE="$APP_ROOT/.previous-release"

[ -s "$STATE" ] || { echo "rollback: no previous release recorded" >&2; exit 1; }
TARGET_VERSION="$(cat "$STATE")"
[ -x "$APP_ROOT/releases/$TARGET_VERSION/ordersvc" ] || {
    echo "rollback: release $TARGET_VERSION no longer exists on disk" >&2
    exit 1
}

CURRENT_VERSION="$(basename "$(readlink "$APP_ROOT/current")")"
echo "rollback: $CURRENT_VERSION -> $TARGET_VERSION"
ln -sfn "$APP_ROOT/releases/$TARGET_VERSION" "$APP_ROOT/current"
printf '%s\n' "$CURRENT_VERSION" > "$STATE"

echo "rollback: restarting service"
$RESTART_CMD

for _ in $(seq 1 15); do
    if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
        echo "rollback: healthy — release $TARGET_VERSION is live"
        exit 0
    fi
    sleep 1
done
echo "rollback: release $TARGET_VERSION did not become healthy" >&2
exit 1
```

### scripts/smoke.sh (Session 23)

```sh
#!/usr/bin/env bash
# smoke.sh <base-url> — post-deploy smoke tests (Session 23).
# Goes beyond /healthz: it proves a real order can be placed and read
# back through the public path.
set -euo pipefail

BASE="${1:?usage: smoke.sh <base-url>}"
fail() { echo "SMOKE FAIL: $*" >&2; exit 1; }

curl -fsS "$BASE/healthz" | grep -q '"ok"' || fail "health check at $BASE/healthz"

ORDER="$(curl -fsS -X POST "$BASE/orders" \
    -H 'Content-Type: application/json' \
    -d '{"customer":"Smoke Test","item":"smoke-widget","qty":1,"unit_price_cents":100}')" \
    || fail "create order"
ID="$(printf '%s' "$ORDER" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')"
[ -n "$ID" ] || fail "no order id in create response: $ORDER"

curl -fsS "$BASE/orders/$ID" | grep -q '"smoke-widget"' \
    || fail "fetch order $ID"

echo "SMOKE OK: order $ID created and fetched via $BASE"
```

### scripts/backup.sh (Session 12)

```sh
#!/usr/bin/env bash
# backup.sh [output-file] — PostgreSQL backup as a release operation
# (Session 12). Custom format: compressed, restorable with pg_restore,
# and selective (single tables if ever needed).
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the database connection string}"
STAMP="$(date +%Y%m%d-%H%M%S)"
OUT="${1:-backups/orders-$STAMP.dump}"
mkdir -p "$(dirname "$OUT")"

pg_dump --format=custom --no-owner --file="$OUT" "$DATABASE_URL"
echo "backup written: $OUT ($(du -h "$OUT" | cut -f1))"
```

### scripts/restore.sh (Session 12)

```sh
#!/usr/bin/env bash
# restore.sh <dump-file> — restore a backup.sh dump (Session 12).
# --clean drops existing objects first: this REPLACES the database's
# contents. On production this is a deliberate, announced operation.
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the database connection string}"
DUMP="${1:?usage: restore.sh <dump-file>}"
[ -f "$DUMP" ] || { echo "restore: no such file: $DUMP" >&2; exit 1; }

pg_restore --clean --if-exists --no-owner --dbname="$DATABASE_URL" "$DUMP"
echo "restored from: $DUMP"
```

### scripts/rotate-secret.sh (Sessions 10, 24)

```sh
#!/usr/bin/env bash
# rotate-secret.sh <secret-file> — the Session 10/24 rotation drill for
# file-delivered secrets, in the order that never takes the service down:
#   1. create the new credential in the database (both now work);
#   2. write the new secret file (atomic move into place);
#   3. restart the service so it picks the file up;
#   4. verify health;
#   5. only then revoke the old credential.
# Steps 1 and 5 happen in the database console and are echoed as
# reminders — this script performs 2-4 and refuses to continue if the
# health check fails (in which case the old credential still works and
# nothing is lost).
set -euo pipefail

SECRET_FILE="${1:?usage: rotate-secret.sh <secret-file>}"
RESTART_CMD="${RESTART_CMD:-systemctl restart ordersvc}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8080/healthz}"
umask 077

echo "step 1: create the NEW credential in the database first (manual)"
echo "        both old and new credentials must work before continuing"
read -r -p "        done? [y/N] " ok
[ "$ok" = "y" ] || { echo "aborted — nothing changed"; exit 1; }

echo "step 2: paste the new secret value (input hidden), end with Ctrl-D:"
NEW_VALUE="$(cat)"
[ -n "$NEW_VALUE" ] || { echo "empty secret — aborting" >&2; exit 1; }
TMP_FILE="${SECRET_FILE}.new"
printf '%s\n' "$NEW_VALUE" > "$TMP_FILE"
chmod 600 "$TMP_FILE"
mv "$TMP_FILE" "$SECRET_FILE" # atomic rename: no half-written secret

echo "step 3: restarting service"
$RESTART_CMD

echo "step 4: health check"
for _ in $(seq 1 15); do
    if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
        echo "step 5: service healthy on the new credential —"
        echo "        NOW revoke the old credential in the database."
        exit 0
    fi
    sleep 1
done
echo "service NOT healthy — do NOT revoke the old credential;" >&2
echo "restore the previous secret file and restart." >&2
exit 1
```

### Kubernetes — deployment.yaml (Session 20)

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ordersvc
  labels:
    app: ordersvc
spec:
  replicas: 2
  selector:
    matchLabels:
      app: ordersvc
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
      maxSurge: 1
  template:
    metadata:
      labels:
        app: ordersvc
    spec:
      containers:
        - name: ordersvc
          image: ghcr.io/example/ordersvc:v1.4.2 # digest pin in real use
          ports:
            - containerPort: 8080
          env:
            - name: ADDR
              value: ":8080"
          envFrom:
            - configMapRef:
                name: ordersvc-config
            - secretRef:
                name: ordersvc-secrets
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "256Mi"
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 2
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 10
```

### Kubernetes — service.yaml (Session 21)

```yaml
apiVersion: v1
kind: Service
metadata:
  name: ordersvc
spec:
  type: ClusterIP
  selector:
    app: ordersvc
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

### Kubernetes — configmap.yaml (Session 21)

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: ordersvc-config
data:
  APP_ENV: "prod"
  REDIS_ADDR: "redis:6379"
```

### Kubernetes — secret.yaml (Session 21, placeholder only)

```yaml
# Kubernetes Secrets are base64-encoded, NOT encrypted (Session 21).
# This file carries a placeholder only — real values are created with
# kubectl create secret or a secrets operator, never committed.
apiVersion: v1
kind: Secret
metadata:
  name: ordersvc-secrets
type: Opaque
stringData:
  DATABASE_URL: "REPLACE-ME-not-a-real-credential"
```

### Kubernetes — hpa.yaml (Session 20, stretch)

```yaml
# Stretch exercise 6 — manifest only, no tuning.
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: ordersvc
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: ordersvc
  minReplicas: 2
  maxReplicas: 5
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```


## Delivery Casebook — Four Incident Studies

Four incidents, one per week of the course, each built from the failure catalogue the sessions teach. Read each case, answer its questions in writing, then compare with the analysis. These are the exam's world, rehearsed at reading pace.

### Case 1 (Week 1) — The Certificate That Wasn't There

A two-person team ships a Go API that enriches orders from a third-party shipping service over HTTPS. For months it runs in a single-stage image. A new hire, following a blog post, rebuilds it onto `scratch` over a Friday afternoon: binary, nothing else. Size falls from 812 MB to 14 MB. The deploy is manual — the image is copied to the server and the container recreated — and the smoke check (the API's own `/healthz`, which does not call the shipping service) passes. The team leaves.

On Saturday, the enrichment path starts failing on every order: the logs show `x509: certificate signed by unknown authority` on the outbound call. The on-call developer, who did not write the change, spends forty minutes suspecting the shipping provider's certificate, then the server's clock, before checking what changed on Friday.

**Questions.** (1) State the root cause in one sentence. (2) Why did the health check not catch it? (3) Which three course mechanisms would each, independently, have prevented the Saturday page or shortened it to minutes?

#### Analysis

(1) The scratch image contains no CA certificate bundle, so the binary has no roots against which to verify the provider's (perfectly valid) certificate. (2) `/healthz` verified only internal dependencies; the failing dependency was an **outbound** integration exercised only by real traffic — Session 5's warning that a health signal proves only what it checks, and Session 23's reason for smoke tests that traverse real behaviour. (3) Any of: Session 3's discipline (the three failures of empty images are a checklist — CA certs are copied in or distroless is chosen, so the failure never ships); Session 5's image standard (a changed base image is a release event with a scan-and-review trail, not a Friday copy); Session 18's scripted deploy with a health gate plus a behaviour-level smoke test (the bad release is refused or caught in minutes, with the previous release restored automatically). Note also the diagnostic order the on-call eventually used — provider, clock, **then the change log** — inverted from the professional one: in delivery incidents, "what changed most recently?" is asked first, and Session 11's release records exist to answer it. The team's real defect was not the missing file; it was a deploy path where an unrecorded change could reach production unaccompanied by evidence.

### Case 2 (Week 2) — The Credential in the Museum

A startup's order API is compromised — not through the API, but through its database: an attacker connects directly to PostgreSQL from the internet using the production password and exfiltrates the orders table. The subsequent review finds a chain of quiet facts. The password was strong and unique. It had, however, been committed to the repository fourteen months earlier inside a `.env` file, in a commit titled "add env config", and deleted two days later in "remove env file". The repository had been public for its first year (it is the founder's portfolio piece) before going private. Separately, the production database's port was published on the VPS "temporarily" during a debugging session in March and never unpublished — the Compose override that opened it had been promoted into the base file during a cleanup. The team lead's first instinct, minuted in the incident channel, is: "We deleted that file ages ago, and the repo is private now — the password must have leaked some other way. Let's just change it and move on."

**Questions.** (1) Correct the team lead's reasoning, point by point. (2) Write the remediation sequence in the only acceptable order. (3) Name every control from Sessions 7–10 that failed or was absent, mapped to the fact it would have changed.

#### Analysis

(1) Deletion removed the file from the working tree, not from history — `git log --all -p` still serves it, and the pack's own demonstration counts its mentions. "Private now" is irrelevant: during its public year the repository was cloneable by anyone, and clones do not recall themselves when a repo's visibility changes. The password did not need another leak path; it had a documented one with a year's exposure window. (2) Rotate first: create a new database credential, deploy it (file-delivered), verify health, revoke the old — the Session 10 order, because until revocation the published value **works**. Then: unpublish the database port and audit the firewall; sweep history/layers/logs for any other copies (the audit checklist, Appendix A Session 10); review database logs for the exposure window's access; treat the exfiltrated **data** as its own incident (notification duties are beyond this course's scope, but naming them is not). Deleting or rewriting history comes last, as hygiene. (3) Session 7: the base Compose file must not publish the database — the override is where that delta belongs, and promoting it into the base is precisely the drift Session 8's merge discipline exists to prevent. Session 9/10: `.env` excluded by `.gitignore` **before** the first commit, and credentials delivered as files so there is nothing to commit. Session 10: the audit — a quarterly history sweep finds a fourteen-month-old leak in an afternoon, while it is still only an embarrassment. And Session 6's port discipline: a published port is attack surface with a command-line flag; "temporarily" is how March becomes the incident date.

### Case 3 (Week 3) — The Rollback That Rolled Forward Into a Wall

A team with a good pipeline — gates, digests, scripted deploys, a rehearsed rollback — ships release v2.3.0 on a Tuesday. It pairs a reporting feature with a migration that renames `orders.total_cents` to `orders.total_minor` and drops nothing else. The deploy's health gate fails: an unrelated configuration value is missing in production, and the new binary refuses to boot (fail-fast, working as designed). The deploy script restores v2.2.0 automatically. v2.2.0 starts — and crashes, repeatedly: `column "total_cents" does not exist`. The previous release cannot run against the migrated schema. Service is down for ninety minutes while the team hand-writes a reverse migration under pressure, applies it, and restarts v2.2.0. The postmortem's first line is: "Our rollback worked perfectly and did not help."

**Questions.** (1) Reconstruct the exact chain: which components behaved **correctly**, and where is the actual defect located? (2) Rewrite the migration as the sequence this course mandates, showing each step's deploy state. (3) The health gate caught a missing config value — why is that detail the case's one piece of good luck, and what would the timeline look like without it?

#### Analysis

(1) The pipeline published an immutable artefact; the gate refused a bad boot; the script restored the previous binary; the previous binary behaved exactly as v2.2.0 always had. Every mechanism did its job. The defect is in the **release's data half**: a rename is a breaking schema change for any code written against the old name, and it was shipped in the same release as new code — making "previous code + current data" an unrunnable combination and voiding the rollback the rest of the system had so carefully made cheap. The rollback did not fail; it was **disarmed in advance**. (2) Expand-and-contract: release A adds `total_minor` as a new nullable column and backfills it from `total_cents` (both columns now exist; old code unaffected). Release B (the feature release) writes both columns and reads the new one; rollback to A-era code remains legal because `total_cents` is still maintained. Release C, shipped only after B is stable **and** rollback to pre-B code is no longer required, stops writing the old column; release D drops it. Four boring steps, each independently rollback-safe. (3) The missing config value is luck because it failed the release **at the gate, before traffic**, converting a latent data trap into an immediate, visible incident during working hours with the team watching. Without it, v2.3.0 would have gone live healthy — and the trap would have waited for the **next** incident, weeks later, when a rollback was attempted under pressure by people who had forgotten the migration entirely. The case's generalisable sentence: a rollback is a property of the **release pair** (code + data), and it must be verified — by drill, against the migrated schema — not inferred from the script's past successes. Session 24's final drill includes exactly this check for the Capstone.

### Case 4 (Week 4) — The Cluster That Proved Nothing

A consultancy migrates a client's order API to a managed Kubernetes cluster and demos the result proudly: pods at 2/2, rollout history clean, a deleted pod replaced live in the meeting. The client goes live. Within a week, three facts surface. First, orders intermittently fail with database connection errors under load, although the pods never drop below 2/2 Ready: the readiness probe checks a static `/healthz` that returns ok without touching the database, and the connection pool — sized on the old single-instance deployment — exhausts at two replicas' combined demand. Second, a configuration change to fix the pool size "doesn't take": the team edits the ConfigMap, watches nothing restart, and concludes the platform ignored them, until someone restarts the pods by hand three days later (the change had been live in the object the whole time). Third, the monthly bill for the "small" cluster is eleven times the VPS it replaced — three nodes running at 4% utilisation, a load balancer, and egress — while the platform's promised benefit, surviving a machine failure, remains untested because no one has ever failed a node.

**Questions.** (1) For each fact, name the session that predicted it, and the mechanism in one sentence. (2) The demo's pod-deletion moment: state exactly what it proved and the two things it did not. (3) Draft the ADR paragraph this engagement needed **before** migration: decision framing, the honest cost line, and two revisit triggers that would have served the client better than the migration did.

#### Analysis

(1) Fact one is Session 5/20's probe discipline — a health signal proves only what it checks — compounded by a scaling truth Week 4 states plainly: replicas multiply demand on shared dependencies, and the data tier is part of the platform decision. Fact two is Session 21's named pitfall: env-injected ConfigMap values are fixed at pod start; configuration changes are rollouts. Fact three is Session 22's TCO table with numbers filled in: the platform tax is real, standing, and indifferent to utilisation. (2) The deletion proved the reconciliation loop maintains a replica count against **pod** loss on healthy nodes — genuinely valuable. It did not prove node-loss survival (untested to this day in the story) and it did not prove the **service** works — readiness was a static endpoint, so "2/2 Ready" was a statement about a process answering HTTP, not about orders succeeding. A demo that deletes a **node** and places an order would have tested the actual claims. (3) Model framing: the client's constraints were one product, steady traffic, no platform team; the decision the evidence supported was to keep the VPS delivery (already gated, drilled, and cheap) and hold the maintained manifests as the migration path — with triggers such as "a second service needs independent scaling" or "host-failure RTO becomes contractually binding". The migration was not wrong in the abstract; it was **undecided** — adopted as a default (misconception 10) — and each of the week's three surprises is the sound of a skipped session collecting its fee.

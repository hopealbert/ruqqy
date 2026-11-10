## Weekly Checkpoint Quizzes

Four quizzes, one per week, each taken at the week's milestone checkpoint. Ten questions per quiz; each has exactly one best answer. Answer keys with explanations follow each quiz — attempt the whole quiz before reading them. Quizzes are 15% of the course grade in total.

### Quiz 1 — Week 1: Images, Layers, and Static Linking

+ A container is best described as:
  (a) a lightweight virtual machine with its own kernel
  (b) a process isolated by namespaces and limited by cgroups, sharing the host kernel
  (c) a filesystem snapshot that the hypervisor boots
  (d) a package format for shipping virtual machines
+ In the Session 1 namespace experiment, the same binary reported PID 1 inside the namespace and a five-digit PID outside. Which mechanism explains this?
  (a) cgroups renumber processes
  (b) the binary was recompiled by `unshare`
  (c) the PID namespace gives the process a private process tree in which it is first
  (d) the container runtime intercepts `getpid()` calls
+ Each Dockerfile instruction primarily produces:
  (a) a container (b) a layer — a filesystem diff stacked into the image
  (c) a volume (d) a registry entry
+ You copy a dynamically linked Go binary alone into a scratch image. It fails with `no such file or directory`. The missing file is:
  (a) the binary itself (b) `/bin/sh` (c) the dynamic interpreter, `/lib64/ld-linux-x86-64.so.2` (d) the CA bundle
+ `CGO_ENABLED=0` changes deployment behaviour because:
  (a) it removes the need for a DNS resolver entirely
  (b) the binary becomes statically linked and needs no libc or interpreter on the target
  (c) it disables TLS (d) it embeds the Docker runtime
+ A scratch image whose service fails every outbound HTTPS call with `x509: certificate signed by unknown authority` is missing:
  (a) tzdata (b) a shell (c) the CA certificate bundle (d) an `/etc/passwd` entry
+ `COPY go.mod go.sum ./` is placed **before** `COPY . .` in a multi-stage Dockerfile in order to:
  (a) satisfy the linter (b) keep the module-download layer cached when only source files change
  (c) reduce the final image size (d) allow `go mod download` to run as root
+ In a multi-stage build, source code reaches the final image when:
  (a) always — stages share a filesystem (b) never, under any circumstances
  (c) only if a `COPY --from` line carries it there (d) when the final stage is `scratch`
+ A Trivy report shows a CRITICAL vulnerability in a package present only in your **build** stage. The correct first response is:
  (a) panic and rebuild everything (b) verify whether the component ships in the runtime image you actually scanned and deploy; build-stage-only findings do not ship
  (c) ignore all scanner output (d) switch the base image to `latest`
+ Your production image has no shell. The `HEALTHCHECK` works because:
  (a) Docker provides a hidden shell (b) the image carries a tiny purpose-built probe program whose exit code reports health
  (c) `HEALTHCHECK` is disabled on distroless (d) the orchestrator injects `curl`

#### Quiz 1 — Answers and explanations

+ **b.** Namespaces govern visibility, cgroups govern usage; the kernel is shared. (a) is the course's misconception 1.
+ **c.** A PID namespace numbers processes privately; the same process keeps its host PID outside. cgroups (a) limit resources, not numbering.
+ **b.** Images are stacks of per-instruction layers — the model behind all caching behaviour.
+ **c.** The binary exists; its interpreter does not. `file` and `ldd` on the build machine expose this instantly (Session 3).
+ **b.** Static linking bundles the resolver and user lookups into the binary — the property scratch and distroless exploit.
+ **c.** No root CAs, nothing to verify against. The fix is one copied file (or distroless, which carries it).
+ **b.** Layer invalidation flows downhill: stable inputs early, volatile inputs late.
+ **c.** Only explicit `COPY --from` transfers anything between stages (misconception 5).
+ **b.** Scan the artefact you ship; then remediate or record an explicit acceptance for what actually ships (Session 5).
+ **b.** The healthprobe pattern: an in-image program, exit code as the contract.

### Quiz 2 — Week 2: Compose, Configuration, and Secrets

+ `depends_on` without a condition guarantees that:
  (a) the database is accepting connections before the API starts
  (b) the database container has **started** before the API container starts — nothing about readiness
  (c) migrations have completed (d) the database volume exists
+ The API must wait for migrations to finish. The correct `depends_on` condition is:
  (a) `service_started` (b) `service_healthy` (c) `service_completed_successfully` (d) `service_ready`
+ In the course's configuration model, values are supplied with this precedence (highest first):
  (a) coded default, environment, file (b) file, environment variable, coded default
  (c) environment, coded default, file (d) the order does not matter
+ The application refuses to boot because `DATABASE_URL` is unset, exiting non-zero with a named error. This behaviour is:
  (a) a bug — it should start and retry forever (b) fail-fast validation working as designed
  (c) a Compose problem (d) a sign the variable should be baked into the image
+ A secret is committed to git, then deleted in the next commit. The repository is now safe because:
  (a) deletion removes it from history (b) it is **not** safe — history retains it; the remediation is rotation of the credential
  (c) `.gitignore` purges history (d) force-push is the standard remediation
+ `DATABASE_URL_FILE` is preferred over `DATABASE_URL` for the credential because:
  (a) files are encrypted by Docker (b) the value stays out of the process environment and its exposure paths; readers are governed by file permissions
  (c) environment variables cannot hold URLs (d) it makes the app faster
+ Promotion from staging to production, done correctly, consists of:
  (a) rebuilding with the production tag (b) re-pointing the environment at the same image digest with its own supplied configuration
  (c) copying the staging container (d) re-running the test suite against a fresh build
+ `latest` is never published in this course because:
  (a) registries charge for it (b) a mutable tag cannot serve as a pin, an audit answer, or a rollback target
  (c) it is deprecated by Docker (d) it breaks layer caching
+ Migrations run as a one-shot release step rather than at application boot primarily because:
  (a) migrate is faster as a container (b) boot-time migration races between replicas, hides failures in crash loops, and makes rollback semantics ambiguous
  (c) Go cannot run migrations (d) Compose requires it
+ A backup is considered real when:
  (a) `pg_dump` exits 0 (b) the dump file is large (c) a restore has been performed and the data verified by content
  (d) it is stored on the database server

#### Quiz 2 — Answers and explanations

+ **b.** Start order is not readiness (misconception 6); healthchecks plus `service_healthy` close the gap.
+ **c.** One-shot jobs complete; the condition names exactly that event.
+ **b.** File delivery (secrets) outranks the environment; coded defaults are the floor, applied before validation.
+ **b.** Session 9's contract: refuse loudly at boot rather than fail at first request.
+ **b.** History is append-only in effect; deletion is hygiene, rotation is remediation (Session 10's worked example counts the mentions to prove it).
+ **b.** Files do not propagate to child processes or appear in `/proc/<pid>/environ`; permissions govern readers. (a) is false — nothing encrypts them.
+ **b.** Artefact identity by digest; only configuration differs per environment.
+ **b.** Session 11's convention — identity must be immutable to be auditable or reversible.
+ **b.** The operational rule of Session 12; expand-and-contract keeps old code runnable against new schema.
+ **c.** The restore test, with content verification, is the backup (Session 12's round trip).

### Quiz 3 — Week 3: Actions, Deployment, TLS, and Rollback

+ The Go version in CI is pinned by `go-version-file: go.mod` so that:
  (a) CI runs faster (b) the compiler version has exactly one source of truth, shared by CI, the Dockerfile, and local builds
  (c) GitHub requires it (d) setup-go can skip caching
+ The gofmt step in CI **fails the build** on unformatted files rather than formatting them because:
  (a) gofmt is slow (b) code rewritten by CI is untested code wearing the commit's identity; gates check, humans fix
  (c) formatting in CI is impossible (d) it saves runner minutes
+ The race-enabled test step earns its doubled cost because:
  (a) it also runs the linter (b) data races pass ordinary tests and review but detonate under production load; the detector is the only practical net
  (c) it produces coverage (d) GitHub requires it for branch protection
+ The release workflow's permissions add exactly one scope beyond the CI workflow's. It is:
  (a) `contents: write` (b) `packages: write` — publishing to GHCR with the workflow's own short-lived token
  (c) `actions: write` (d) `admin: repo`
+ A pull request from a fork must never cause an image publish because:
  (a) forks are slow (b) publishing credentials must never ride on unmerged code
  (c) GHCR blocks forks (d) tags cannot be computed on PRs
+ `ExecStart` in the systemd unit points through the `current` symlink in order to make:
  (a) the unit file shorter (b) deploys and rollbacks single atomic re-pointings, with no unit edits per release
  (c) journald happier (d) the binary executable
+ Caddy obtains certificates without any certificate configuration in the Caddyfile because:
  (a) it ships a wildcard certificate (b) the hostname in the config triggers automatic ACME issuance and renewal
  (c) it disables TLS verification (d) it reuses the app's certificate
+ The application may trust `X-Forwarded-For` in this course's deployment because:
  (a) headers cannot be forged (b) the app binds to loopback and is reachable only through the proxy, so the headers can only have been set by it
  (c) Caddy signs headers (d) Go validates them automatically
+ The deploy script's health gate fails for a new release. The script:
  (a) leaves the release live and reports success (b) restores the previous symlink, restarts, and exits non-zero
  (c) retries the deploy indefinitely (d) pages the operator and waits
+ A rollback is unsafe even with perfect scripts when:
  (a) the previous release was built by CI (b) a migration has made a data change the previous code cannot tolerate — the case expand-and-contract exists to prevent
  (c) the symlink is relative (d) the release used a version tag

#### Quiz 3 — Answers and explanations

+ **b.** One pin, in `go.mod`, read by every builder (Session 13).
+ **b.** The tested artefact and the reviewed artefact must be the same artefact.
+ **b.** Session 14's centrepiece: an invisible bug class made visible, with line numbers.
+ **b.** Least privilege by diff: read-only CI; the factory gets exactly one write.
+ **b.** Trigger asymmetry as a security boundary (Session 15).
+ **b.** The symlink is the release mechanism; Session 18 builds on it.
+ **b.** ACME automation is Caddy's defining operational property (Session 17).
+ **b.** Trust in forwarded headers is a property of the network path, not the header (Sessions 16–17).
+ **b.** The gate is the deploy's verdict; automatic restoration is the design (Session 18's executed simulation).
+ **b.** Code reverts instantly; data does not (misconception 9, completed).

### Quiz 4 — Week 4: Kubernetes Fundamentals and Platform Judgment

+ Kubernetes' core mechanism is:
  (a) imperative scripts executed in order (b) declared desired state, reconciled continuously by controllers
  (c) a faster Docker runtime (d) configuration management over SSH
+ A Pod is:
  (a) a small virtual machine (b) one or more containers sharing a network namespace and lifecycle, the cluster's atomic unit of work
  (c) a node (d) a persistent volume
+ When you delete a pod belonging to a Deployment with `replicas: 2`, the system:
  (a) leaves one pod until you act (b) replaces the pod with a new one — new name, new IP — to restore the desired count
  (c) restarts the same pod in place (d) scales the Deployment to 1
+ A rolling update with `maxUnavailable: 0` and a bad image tag results in:
  (a) downtime (b) a stalled rollout with the old replicas still serving, because working pods are never traded for unready ones
  (c) an automatic rollback to the previous image (d) the Service draining all endpoints
+ A Service routes traffic by:
  (a) pod names (b) a label selector matched against **ready** pods
  (c) node addresses (d) the order pods were created
+ A Kubernetes Secret, by default, is:
  (a) encrypted with the cluster's key (b) base64-encoded — safe only under access control and etcd protections you configure; it is plumbing, not a vault
  (c) stored outside the cluster (d) visible only to its owner
+ Editing a ConfigMap's value takes effect on running pods' environment variables:
  (a) immediately (b) never automatically — env values are fixed at pod start; a configuration change is a rollout
  (c) after 30 seconds (d) only on Tuesdays
+ The strongest argument **against** adopting Kubernetes for a solo SaaS with steady traffic is:
  (a) it cannot run Go (b) total cost of ownership: a standing platform tax in operator attention, paid to insure against risks the business does not yet have
  (c) it is not open source (d) it requires Windows nodes
+ An Architecture Decision Record earns its keep mainly through:
  (a) its length (b) measurable revisit triggers that make the decision reopenable by evidence rather than by incident
  (c) legal force (d) vendor approval
+ The Week 4 milestone assesses the Kubernetes work as:
  (a) a production migration (b) fundamentals — manifests, observed self-healing and rollout behaviour, plus a written platform judgment (the ADR)
  (c) a cluster you must keep running forever (d) a Helm chart

#### Quiz 4 — Answers and explanations

+ **b.** Desired state plus reconciliation is the idea every object serves (Session 19).
+ **b.** Pods are containers with shared networking/storage — Session 1's processes, scheduled. (a) repeats misconception 1 at a new altitude.
+ **b.** Replacement, not resurrection — the reason Services abstract pod identity away.
+ **b.** Session 20's observed stall: the strategy's arithmetic protecting availability. Note (c) is false — undo is an operator's act (or a controller you add), not a default.
+ **b.** Labels select; readiness gates. An empty endpoints list is the signature of selector drift.
+ **b.** Misconception 11, verbatim. RBAC and etcd encryption are separate, deliberate layers.
+ **b.** Session 21's pitfall: configuration changes roll out like code changes.
+ **b.** Session 22's TCO argument — the calculation, run with the team's real constraints.
+ **b.** Triggers named in numbers, with owners.
+ **b.** Fundamentals per the programme's scope decision — judgment included, production cluster operations deliberately not.


## Checkpoint Challenge Questions — Short Answer

Six per week, answered in two to five sentences each. These rehearse the exam's theory paper: mechanisms, not commands. Model answers follow each week.

### Week 1

+ Why does a container **not** protect you from a kernel exploit, and what design fact makes that true?
+ Two images share three of five layers. State precisely what is stored and transferred once, and what identifies the shared content.
+ A binary prints times in UTC on scratch despite `TZ=Europe/London` being set. Two distinct root causes are possible — name both and the check that separates them.
+ Why does reordering `COPY` lines in a Dockerfile change build **correctness** never, but build **time** dramatically?
+ `HEALTHCHECK` exists in the image, but the container never reports unhealthy although the process inside has wedged. Give two mechanisms.
+ Your image is 13 MB and fully scanned-clean. A reviewer still rejects it in the Week 1 checkpoint. Name three findings outside the scanner's remit that could justify the rejection.

#### Week 1 — Model answers

+ Containers share the host kernel by design (namespaces/cgroups are kernel features, not a second kernel); a kernel-level compromise is therefore below the isolation boundary. Only a VM interposes a separate kernel.
+ The layer tar archives, identified by their content digests; manifests reference them by digest, so registry and disk store one copy regardless of how many images stack them.
+ (a) No tzdata present at all (the `TZ` name cannot be resolved to rules); (b) tzdata present but the **application** never consults it — it formats in UTC explicitly or the process reads a different variable. Check: does another tool/process in the same image honour `TZ`, and does `time.LoadLocation` succeed (probe) — separates data absence from application behaviour.
+ Layer contents are identical either way (the same files land in the image), but a changed layer invalidates all its successors; ordering stable inputs before volatile ones keeps expensive layers cached. Correctness lives in the final stack; time lives in the order.
+ (a) The probe checks something that still passes (e.g. TCP connect to a wedged process, or an endpoint that does not exercise the wedged path). (b) The probe itself is failing to **run** in a way Docker records as "starting"/retries rather than unhealthy — e.g. the probe binary missing or the healthcheck interval/start-period masking the state. Either: the signal chain (probe truthfulness, probe execution) is the audit.
+ Examples: runs as root; a secret baked into a layer or build arg; unpinned (`latest` or floating) base; version not stamped; health endpoint that checks nothing. The standard is wider than the scanner.

### Week 2

+ Your API, database, and cache start in the wrong order exactly once in twenty cold starts and crash-loop briefly. Which single change removes the race **deterministically**, and why is an application-level retry loop the weaker fix?
+ A developer proposes storing staging's configuration in the image as `config.staging.yaml`, selected by an env var. Refute or defend in terms of artefact identity.
+ A secret appears in a CI log despite being registered as a GitHub secret. How, mechanically?
+ "We promoted the image" — a teammate retagged a fresh build. What evidence would expose the difference, and why does it matter to the test record?
+ An expand-phase migration is deployed; the release is rolled back; a week later the contract phase ships. What must be true before the contract is safe, and what breaks if it ships early?
+ Redis holds the only copy of a job queue's contents after a redesign. What changes in Session 12's table, and what duties follow?

#### Week 2 — Model answers

+ Gate the API on the dependencies' healthchecks (`service_healthy`, and `service_completed_successfully` for migrations) — readiness becomes a precondition, not a race outcome. Retry loops distribute the fix into every consumer, mask genuine outages as slow starts, and still leave ordering to probability during the retry window.
+ Refute: the artefact now differs per environment in content (or carries all environments' configs, including production's), so staging's evidence no longer describes production's binary, and config review leaves the supplied-config channel where it is auditable. Session 9's rule: variance is supplied, never baked.
+ Masking matches the literal value; printing a transformation (base64, reversed, split across lines, or inside a URL the masker does not recognise) emits it in the clear. Also: a secret printed by a tool that logs before masking, or echoed from a **different** context (a fork's step summary). The defence is never printing secrets in any form.
+ Digests: the promoted artefact's digest differs from the tested build's digest. Tests certify an artefact by identity; a rebuild — even from the same commit — is a different artefact, so the evidence chain breaks exactly where audits and rollbacks need it.
+ Every running instance must be on code that does not read the old shape (the expand-era code retired everywhere, including rollback targets within the supported window); shipping contract while an old binary can still start (a rollback!) reintroduces the Session 18 crash. Contract is safe only when rollback no longer reaches pre-expand code.
+ Redis moves to the not-disposable rows: it inherits backup duties (persistence configuration, dump/restore procedure, restore tests) and its loss becomes data loss in the classification the runbook publishes.

### Week 3

+ A workflow is green, yet the merge produced no image. The triggers look right. Name the class of cause and the first place you look.
+ Why must the version string be **computed** in the release workflow rather than written in the workflow file?
+ The systemd unit restarts the service after `kill`, but after a **reboot** the service is down. Which single line is missing, and what does it control?
+ A site behind Caddy shows the proxy's IP in the application logs for every request, breaking rate limiting. Diagnose the layer at fault and state the invariant that makes the fix safe.
+ The health gate passed, smoke passed, and users still got errors for two minutes after the deploy. Construct the most likely mechanism consistent with all three facts.
+ A rollback restores the old binary, which immediately fails on a missing environment variable the **new** release introduced and the operator then removed. Whose failure is this, in the course's model?

#### Week 3 — Model answers

+ Event/condition mismatch: the run that is green is the **CI** workflow; the release workflow's trigger (branch/tag conditions, or a paths filter) did not match, or it is queued/failed under a different name. Look at the repository's Actions list filtered to the release workflow and at the exact ref that was pushed (a `sha-` publish happens on `main` pushes; a version publish needs the `v*` tag push).
+ Anything written in the file can diverge from the git ref that triggered the run; computing from `GITHUB_REF`/HEAD makes tag, stamp, and source one value by construction. A typed version is a second source of truth, and second sources of truth are where release records go to lie.
+ `WantedBy=multi-user.target` in `[Install]` (with `systemctl enable` performed): `Restart=` governs a running system's supervision; the `[Install]` wiring is what makes the unit part of the boot transaction at all.
+ The application is reading the connection peer instead of the forwarded header — the proxy is doing its job; the app's client-IP logic is at fault. The fix (trust `X-Forwarded-For`) is safe only under the invariant that the app is reachable exclusively through the proxy (loopback binding + firewall); state that invariant whenever the fix is proposed.
+ Consistent mechanism: the new release is healthy and correct, but a **stale** path still served traffic briefly — e.g. clients/proxies on the old connection pool, DNS or the proxy holding keep-alive connections to the previous process, or the smoke test exercising a warm path while a cold one (a specific route/dependency) failed. The lesson the course draws: gates prove the release; only traffic-shaped checks prove the **transition**.
+ The release process's: configuration changes are part of the release (Session 11) and the release record; removing a variable the rollback target needs is an unrecorded configuration rollback performed by hand. The model fix: configuration is versioned and restored with the release, or variables are retired only after the rollback window closes.

### Week 4

+ A Deployment is at 2/2 replicas and green, yet users see errors. Give three distinct layers where the truth can differ from the rollout's verdict.
+ Why does `kubectl rollout undo` not violate "rollback never rebuilds", and what object makes that possible?
+ An engineer base64-encodes a password "so it is safe to commit in the Secret manifest". Write the two-sentence correction.
+ In the ADR, a team writes "we will move to Kubernetes when we outgrow the VPS". Convert this into a passing trigger set.
+ A ConfigMap change is applied; nothing restarts; the team files a bug against Kubernetes. Grade the bug report.
+ Your cluster has one node. What, precisely, did the self-healing demonstration of Session 19 prove — and what did it not prove?

#### Week 4 — Model answers

+ (a) The probe is shallower than the failure (pods Ready, application logic broken). (b) The Service's endpoints include pods that are ready-but-wrong (bad config from a ConfigMap the rollout did not change). (c) The failure is outside the Deployment entirely (Ingress, DNS, the data tier). Rollout status proves the **template's pods became ready by the probe's definition** — no more.
+ Undo re-applies a retained template; the ReplicaSet/revision history is the retained artefact set. No build occurs — the controller shifts replicas between existing ReplicaSets, the exact analogue of the symlink re-point.
+ Base64 is an encoding, not encryption: anyone who can read the object recovers the password with a decoder, so committing it publishes the credential under a fig leaf. Secrets are delivered to the cluster out-of-band (created imperatively or by an operator); git holds placeholders only.
+ Any two measurable conditions with owners, e.g.: "p95 traffic exceeds 40% of measured single-host capacity for five consecutive days", "a second service needs independent scaling", "host-failure RTO breaches a customer commitment" — events detectable before they become incidents.
+ Invalid as filed: env-delivered configuration is fixed at pod start by design; the platform behaved as documented. The team's **process** lacks the rollout step (template annotation change) — the correct filing is against their own runbook, and Session 21's pitfall list is the citation.
+ It proved the reconciliation loop maintains a replica count against pod loss on a healthy node. It did not prove survival of node loss, storage loss, or control-plane loss — with one node, those remain fatal, which is precisely the honesty Session 22's costing depends on.

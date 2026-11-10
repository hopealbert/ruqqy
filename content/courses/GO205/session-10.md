## Session 10 — Secrets Management: Out of Git, Out of Images, Out of Logs

**Session 10 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can find every way a secret leaks in a typical Go project, close each one, and operate file-based and CI secrets correctly — including the only honest remediation for a leak that has already happened: rotation.

### Theory: the leak vectors

A secret leaks at rest in more places than developers expect. Enumerate them, because the audit in the lab is this list with checkboxes:

+ **Git history.** A committed `.env`, a password in a config file, a token in a test fixture. Deleting the file in a later commit does nothing: history is an append-only public record of everything ever committed, and clones, forks, and CI caches multiply it. (Worked example below: proven, not asserted.)
+ **Image layers.** A `COPY` that swept a `.env` into a layer, an `ARG` used at build time (build args are recorded in the image's metadata), a credential written by a `RUN` step. Layers are likewise immutable and distributable — anyone who can pull the image can unpack its entire past.
+ **Logs and error messages.** The boot summary that prints the full URL. The connection error that echoes the DSN. The CI step that prints the environment "to debug". Session 9 built redaction into the loader for exactly this reason.
+ **CI systems.** Secrets interpolate into workflow logs when echoed; a fork's pull request must never receive them; a compromised action can exfiltrate them. GitHub masks registered secrets in logs — masking is a safety net, not a delivery mechanism, and it does nothing for a secret that was never registered as one.
+ **The process environment itself.** Environment variables are visible to child processes, to `/proc/<pid>/environ` readers, and to crash dumps. They are the common delivery mechanism, not a safe one — which is why this course prefers files for the highest-value credentials.

#### The remediation law

**For a secret that has reached git history or a published image, deletion is not remediation. Rotation is.** The old value must stop working: change the password, revoke the token, re-issue the key. Only then does the (still visible, forever) old value become worthless trivia. Every incident procedure in this course — including the exam practical — grades rotation as the fix and deletion as the cover-up. The leak-hunt below demonstrates why in four commands.

#### Worked example: the secret that would not die

During pack production a small demonstration repository was seeded exactly as thousands of real ones are: a working file `app.env` containing a database URL (a fake credential, invented for the demo) was committed, then — in a second commit — deleted and `.gitignore`d, precisely as a developer who "fixed it" would. The audit:

```text
$ ls -a
.git  .gitignore                 # no app.env anywhere in the working tree

$ grep -r "Tr0pic" . --exclude-dir=.git || echo "NOT in working tree"
NOT in working tree

$ git grep -l "Tr0pic" HEAD || echo "NOT in HEAD"
NOT in HEAD

$ git log --all -p | grep -c "Tr0pic"
2
```

Two mentions, in the full history — the added file and the surrounding diff context — retrievable by anyone with the repository, forever, with `git log --all -p`, `git show <sha>`, or any history browser. The working tree is clean. HEAD is clean. The credential is **published**. This is why the audit's conclusion is never "remove the file" but always "rotate the credential, then remove the file to stop making it worse". The demo repository is in the pack's materials for you to re-run; do so until the four commands feel like one reflex.

#### Delivery done right: files, the `_FILE` convention, and scoped CI secrets

The course's delivery standard, already wired through the stack:

- **File-based secrets.** The secret's **value** lives in a file with strict permissions (0600, owned by the service user or root) outside git and outside the image. The application is told the **path**: the `_FILE` convention — `DATABASE_URL_FILE`, `POSTGRES_PASSWORD_FILE` — read at startup. Docker and Compose secrets formalise this: the platform mounts the file at `/run/secrets/<name>` and the application never handles the value in its environment at all. Ordersvc implements the read (its loader takes `readFile` alongside `getenv`, and the file wins when both are set); Session 7's stack delivers both database credentials this way; Session 16's VPS layout does the same under systemd.
- **Why files beat environment variables here:** not magic — exposure shape. A file's readers are governed by its permissions and it does not propagate to child processes or appear in `/proc` environment dumps. The environment variable remains acceptable for low-sensitivity values and remains the mechanism on platforms without file delivery; the course's line is: **database credentials and signing keys as files; the rest by judgment, documented.**
- **CI secrets.** GitHub Actions secrets are encrypted at rest, masked in logs, withheld from fork PRs, and scoped per repository/environment. The release workflow (Session 15) needs exactly one credential class — and gets it from the workflow's own `GITHUB_TOKEN`, scoped `packages: write`, minted per run and dead after it. That is least privilege as a default rather than a favour.
- **Rotation as a procedure, not an event.** Create the new credential; deploy it (both work simultaneously); verify health; **then** revoke the old. The order guarantees no outage, and Session 24 drills it on the live deployment with a script (Session 18's sibling) that refuses to proceed past a failed health check — because revoking the old credential while the service is down on the new one converts a drill into an incident.

### Deepening: the audit checklist

The lab's hunt, as a reusable form — pin this in the project wiki and run it quarterly, not only after incidents:

+ **History:** `git log --all -p` swept for the project's secret patterns and for high-entropy strings generally; `git grep` across all revisions for variable names (`DATABASE_URL`, `TOKEN`, `KEY`) with values attached.
+ **Tree:** the working tree and every `.env*` variant against `.gitignore`; test fixtures and seed files read by eye (a "test" password that is also the staging password is a finding, and a common one).
+ **Images:** `docker history` and layer inspection on every published image; the scanner's secret mode (`trivy image --scanners secret`); build-arg review of every Dockerfile and workflow.
+ **Logs:** boot paths and error paths read for echo-the-DSN patterns; CI logs sampled for unmasked values; the redaction check performed by booting with a **canary** credential and grepping the output for it.
+ **Delivery inventory:** every live credential listed with its mechanism, its file permissions or platform scope, its environment, and its last rotation date. A credential that cannot be listed cannot be rotated — the inventory is the rotation programme.

Two of the list's items deserve emphasis because auditors skip them. The **canary** technique converts "we believe logs are redacted" into an observation: set a unique nonsense password, boot, search every output the system produces. And the **delivery inventory** is the session's quiet deliverable — rotation (Session 24's drill) is a calendar driven by this list, and incident response starts by reading it.

### Guided lab: the planted-leak audit

(Learner-machine + repository work; core lab 10. The audit itself is tool-driven and fully specified here.)

+ You are given (or you seed, following the worked example's pattern) a repository and image containing three planted leaks: one in git history, one in an image layer (a `COPY`ed `.env` or a build arg), one in a log line (an unredacted boot print).
+ Hunt with the audit toolkit: `git log --all -p | grep`, `git grep` across revisions, `docker history` plus layer inspection (and Trivy's secret scanner, `trivy image --scanners secret`), and log review. Record each finding with its vector from the theory list.
+ Remediate in the lawful order: **rotate each credential first**; then re-wire delivery (Compose secrets for the stack, `_FILE` paths in configuration, redaction in the boot path); then rebuild and re-audit to zero findings. The deleted-file commit comes last and is labelled in your report as hygiene, not remediation.
+ Rewrite the project's `.gitignore` and `.dockerignore` so the leak classes cannot recur casually, and add the guardrail: a pre-commit or CI grep for the project's secret patterns.


> ***Guided lab.***
>
> 
> a secrets audit report, before and after — three findings, three rotations, delivery re-wired to files, re-audit at zero. If any remediation step reads "deleted the file", the report fails its own lesson: where is the rotation?
> 


### Practice exercises

+ **(Core)** Core lab 10's audit report and the Capstone stack running on file-based secrets with nothing sensitive in git or the image.
+ **(Core)** Explain to a sceptical teammate, in one paragraph, why "we force-pushed a rewritten history" is not an acceptable remediation for a pushed secret — name at least two places the old history survives that the team does not control.
+ **(Core)** Audit your **own** Capstone repository with the full toolkit before the lab's seeded one: report whatever you find, including a clean result if it is clean. (A clean result, evidenced by the commands run, is full marks; an unexamined repository is not.)
+ **(Stretch)** Implement the guardrail as a CI step: a job that fails the build if the diff introduces a high-entropy string or a known pattern (your choice of tool — `gitleaks` is the standard candidate). Demonstrate it catching the worked example's credential on a test branch.

### Common errors and pitfalls

- **Secrets in build args.** `docker build --build-arg DB_PASS=...` writes the value into image metadata readable by anyone with the image. Build-time secrets use BuildKit secret mounts (`--mount=type=secret`) or are not needed at build time at all — nearly always the latter.
- **Registering a secret, then echoing a transformation of it.** Masking matches the literal value; a base64'd or reversed secret prints in clear. Never print secrets in any encoding.
- **Permissions as an afterthought.** A secret file at 0644 in a shared directory is a published secret with extra steps. 0600, correct owner, checked in the drill.
- **One shared credential across environments.** Dev's database password must not be production's — rotation and blast radius both depend on per-environment credentials, which file delivery makes cheap.

### Session summary


> ***Key points.***
>
> 
> Secrets leak through history, layers, logs, and CI — and history and layers cannot be unpublished, only outlived: rotation is the remediation, deletion is hygiene. Delivery is files where it matters (`_FILE`, Compose secrets, 0600, per-environment values), scoped short-lived tokens in CI, redaction in every log path. Session 11 turns to the artefact those secrets serve: one build, promoted untouched through every environment.
> 


### Recommended videos

- **Complete Trivy Tutorial — End-to-End DevSecOps Security Scanning Guide** — Shubham Gour, about 1 h 40 min. The secret-scanning segment at 36:40 is this session's scanner, demonstrated. https://www.youtube.com/watch?v=gaUJfn54UPA
- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. Secrets and environment handling at 7:32 — the Actions side of this session, ahead of Sessions 13–15. https://www.youtube.com/watch?v=K4FKwdNMDyI

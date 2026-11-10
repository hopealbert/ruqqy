// GO102 front matter: cover, contents, how to use this pack, syllabus.


    Go Backend Engineering Curriculum
    GO102
    Backend Engineering Foundations
    The shell · Git and GitHub · Networking · TLS · HTTP · JSON
    
    Semester 1 · Block 1 · 24 sessions · 48 contact hours\
    Runs in parallel with GO101 (slot B of each study day)
  
    
    Toolchain for this pack: Go 1.27.3 (supplied experiment programs only),\
    Git 2.43, curl 8.5, OpenSSL 3.0, jq 1.7, BIND tools (dig) 9.18 — or newer equivalents.
  


## Contents

## How to use this pack

This pack is the complete, self-contained course text for GO102. You do not need any other book, course or documentation set to complete it; the only external material is the optional video at the end of each chapter, and every chapter stands on its own without it.

**Who this course is for.** You can already program in at least one language. You may never have used a Linux shell, Git, or a network tool seriously. All three are taught here from first principles, in the order you will actually need them: the shell first, then source control, then the network your programs will live on, then HTTP and JSON — the two formats your backend career will be conducted in.

**How each chapter works.** Every chapter follows the same rhythm, matching one two-hour session (about 40 minutes of theory and 80 minutes of hands-on work):

+ **Theory** — the concepts, with the mechanism explained, not just the commands.
+ **Worked examples** — complete, runnable listings with their real output, captured from an actual machine. Nothing in this pack shows output that was not produced by running the listing.
+ **Guided lab** — numbered steps with checkpoints. Do not skip the checkpoints: each one states the result you should see before moving on.
+ **Practice exercises** — tagged **core** (required) or **stretch** (optional depth). Statements only; full solutions are in the appendices at the back of the pack.
+ **Common errors and pitfalls** — the mistakes everyone makes, with the actual error messages and the fix for each.
+ **Summary and key takeaways**, then one or two **recommended videos**, each verified by hand (title, creator, duration and what to watch for).

**The fixtures.** Several chapters use files that ship with this pack: a 2,000-line server access log (`access.log`), a sample API response (`api-response.json`), a deck of twelve deliberately broken JSON documents, and a small Go HTTP server — the **field kit server** — whose endpoints exist purely so you can poke HTTP with a stick and watch what it does. Where a chapter says "the supplied server", it means that program; its source is printed in full in Chapter 19, and you run it with one command:

```sh
go run . -addr 127.0.0.1:18080
```

You are not expected to write or even fully read Go yet — GO101 owns the language. Here the server is a lab instrument, like a signal generator on an electronics bench.

**A note on outputs.** Every command output in this pack was captured on a Linux machine. Where a command's output depends on the open internet in ways that differ between networks (public DNS answers, certificate chains of public sites, ping timings), the chapter shows the **shape** of the expected result and tells you exactly which parts will differ on your machine. Where a result was measured locally (timings, byte counts, status tallies), the numbers are real and reproducible with the supplied fixtures; your rerun should agree exactly for the file-based exercises and closely for the timing ones.

**Conventions.** Commands you type are shown in `sh` blocks; `$` at the start of a line is the shell prompt, not part of the command. Program output follows the command in the same block unless it is shown separately. British English spelling is used throughout.

**Assessment.** Session exercises 20%, four weekly quizzes 15%, the course project (The Backend Field Kit) 35%, final exam 30%. Pass mark 70%. The quizzes, the project specification with its rubric, the final exam with its marking scheme, and the "what to review if you are stuck" map are all at the back of this pack.

## Learning outcomes and exit-outcome mapping

On completing GO102, you can:

+ **LO1 — Operate** a Linux shell fluently: navigate the filesystem, inspect files and processes, and compose multi-stage text pipelines from core utilities. **(EO8, supporting)**
+ **LO2 — Automate** repetitive development and diagnostic tasks by writing correct, robust shell scripts with variables, conditionals, loops, functions and exit-code handling. **(EO8, supporting)**
+ **LO3 — Manage** source code with Git: commit, branch, merge, resolve conflicts, and recover from mistakes with history-inspection and undo tools. **(EO8, supporting)**
+ **LO4 — Configure** a team-grade GitHub workflow for a long-lived project: remotes, SSH-key authentication, pull requests, review, protected branches, ignores, templates and tagging. **(EO8, supporting)**
+ **LO5 — Trace** the complete end-to-end path of a web request — client, DNS resolution, TCP connection, TLS negotiation, HTTP exchange, server handling, response — and identify which layer owns any given behaviour. **(EO3, supporting)**
+ **LO6 — Diagnose** common network faults (name-resolution failure, refused connection, unreachable host, TLS verification errors, timeouts) using a systematic method and standard tools (`dig`, `ss`, `ping`, `curl`, `openssl`). **(EO3 and EO8, supporting)**
+ **LO7 — Analyse** HTTP exchanges at the wire level: request and response structure, method semantics (safety, idempotency), status-code classes, header families, and cookie-based state. **(EO3, supporting)**
+ **LO8 — Evaluate** HTTP caching behaviour and version differences (HTTP/1.1 vs HTTP/2 vs HTTP/3), predicting the effect of cache headers and protocol choice on an API's behaviour. **(EO3, supporting)**
+ **LO9 — Validate, transform and compare** JSON documents — syntax strictness, type system, number precision, absence vs `null` — and select an appropriate data format (JSON, YAML, form encoding, XML, binary formats) for a given backend task. **(EO3, supporting)**
+ **LO10 — Explain** how TLS establishes a secure connection — symmetric vs asymmetric cryptography, the handshake, certificate chains and verification — and **verify** a real service's certificate chain from the command line. **(EO5, supporting)**

How these outcomes map onto the programme's exit outcomes (EOs):


| **Exit outcome** | **Served by** | **Role of this course** |
| --- | --- | --- |
| EO3 | LO5, LO6, LO7, LO8, LO9 | Supporting — GO102 builds the protocol foundations; GO106 and GO202 are the primary courses for EO3. |
| EO5 | LO10 | Supporting — TLS and verification literacy here; GO202 is the primary course for EO5. |
| EO8 | LO1, LO2, LO3, LO4, LO6 | Supporting — shell, scripting and source-control fluency here; GO205 is the primary course for EO8. |


All of GO102's mappings are supporting: this course builds the operational and protocol foundations the primary courses later build on, per the Master Plan coverage matrix.

## Course syllabus (condensed)

### Week 1 — The Linux command line

- **Session 1 — The terminal and the shell.** Terminal vs shell vs kernel; command anatomy; paths; getting help from `man` and `--help`; quoting; exit status. Deliverable: course directory tree and `session01-notes.md`.
- **Session 2 — Filesystem fluency and permissions.** One tree; absolute and relative paths; the rwx permission model and octal notation; hard and symbolic links; standard directories. Deliverable: permissions worksheet (predict-then-verify).
- **Session 3 — Pipes, redirection and text processing.** Standard streams; the pipe philosophy; `grep`, `sort`, `uniq`, `cut`, `tr`, `wc`, `sed`, `awk`; working regular expressions. Deliverable: `pipelines.sh`, six log-analysis one-liners.
- **Session 4 — Processes, environment and shell configuration.** PIDs, parents, states; signals; job control; environment vs shell variables; `PATH`; startup files; exit codes. Deliverable: documented personal startup file; `processes.md`.
- **Session 5 — Working with remote machines and files.** SSH concepts and keys; `scp`/`sftp`; `tar`/`gzip`; `sha256sum` integrity checks. Deliverable: `remote-workflow.md`.
- **Session 6 — Shell scripting for developers.** Shebang, quoting discipline, conditionals, loops, functions; `set -euo pipefail`; exit codes as a contract. Deliverable: `env-check.sh`, the environment-check script reused all year.

**Week 1 milestone:** timed shell proficiency check plus Quiz 1.

### Week 2 — Git and GitHub

- **Session 7 — The Git mental model.** Blobs, trees, commits; the three areas; `HEAD`; `git cat-file`. Deliverable: hand-drawn object graph, `git-model.md`.
- **Session 8 — Branching and merging.** Branches as pointers; fast-forward vs three-way merges; conflict anatomy. Deliverable: merge-shape circuit with prediction notes.
- **Session 9 — History: inspecting, undoing and recovering.** Restore, amend, reset, revert; the reflog; `blame`, `log -S`; `bisect`. Deliverable: `recovery-playbook.md`.
- **Session 10 — GitHub and the remote workflow.** Remotes and remote-tracking branches; clone/fetch/pull/push; SSH authentication; `.gitignore`. Deliverable: coursework repo live on GitHub over SSH.
- **Session 11 — Collaboration: pull requests, reviews and releases.** The PR as a review unit; protected branches; commit-message conventions; semantic versioning and tags. Deliverable: merged PR with a real review thread; `workflow-rules.md`.
- **Session 12 — The running-project repository.** Repository structure that ages well; branch strategy; templates; branch protection. Deliverable: the Semester 1 running-project repository (task manager with a link-shortener module), live and protected, first PR merged.

**Week 2 milestone:** repository workflow check plus Quiz 2. This is GO102's contribution to the Block 1 milestone: GO101 supplies the CLI skeleton code; GO102 supplies the repository, workflow and tooling.

### Week 3 — Networking fundamentals

- **Session 13 — How the web works, end to end.** The journey map: URL, DNS, TCP, TLS, HTTP, response. `curl -v` and `curl -w` timing autopsy. Deliverable: `request-journey.md`.
- **Session 14 — IP addressing and the layered model.** Four layers and encapsulation; IPv4, masks, CIDR; private ranges and NAT; loopback; ports; IPv6 awareness. Deliverable: CIDR worksheet and own-network map.
- **Session 15 — TCP and UDP.** Handshake and teardown; sequence numbers, retransmission, ordering; flow vs congestion control; head-of-line blocking; UDP's minimalism. Live `ss` watching and `nc` experiments. Deliverable: `tcp-vs-udp.md` written from observations.
- **Session 16 — DNS in depth.** Hierarchy and delegation; record types; recursive vs iterative; TTL and caching; `/etc/hosts`; failure shapes. The `dig` drill set including `+trace`. Deliverable: `dns-drills.md`.
- **Session 17 — TLS and HTTPS.** Symmetric vs asymmetric cryptography; the TLS 1.3 handshake; certificates and the chain of trust; SNI; what TLS does not protect. `openssl s_client`; provoked failures. Deliverable: `tls-inspection.md`.
- **Session 18 — Network debugging clinic.** A fixed diagnostic method: layer by layer, one tool per question. Six seeded fault scenarios. Deliverable: personal network debugging runbook.

**Week 3 milestone:** network diagnosis check plus Quiz 3.

### Week 4 — HTTP deep dive and data formats

- **Session 19 — HTTP anatomy.** Request/response structure; methods and their contracts (safety, idempotency); the working status-code set. Raw HTTP over `nc`; the status-code tribunal. Deliverable: `http-anatomy.md`.
- **Session 20 — Headers, cookies and content negotiation.** Header families; cookie mechanics and attributes; CORS at the header level; preflight. Cookie jars and the negotiation matrix. Deliverable: `headers-field-guide.md`.
- **Session 21 — Caching and conditional requests.** `Cache-Control`; `ETag`/`If-None-Match`; `Last-Modified`/`If-Modified-Since`; the 304 exchange; danger cases. Deliverable: five-regime caching experiment log.
- **Session 22 — HTTP versions: 1.1, 2 and 3.** Serialisation vs multiplexing; HPACK; QUIC and connection migration; ALPN. Measured comparison. Deliverable: `http-versions.md`.
- **Session 23 — JSON in depth, and choosing data formats.** The grammar precisely; the 2^53 precision cliff; `null` vs absent; `jq` as a power tool; YAML, XML, form encoding and binary formats compared. Deliverable: `json-field-guide.md`.
- **Session 24 — Synthesis: one request, fully explained.** Project workshop: full traces of the local service and one public API; the course project assembled and reviewed. Deliverable: The Backend Field Kit submitted; operations handbook v1.

**Week 4 milestone:** HTTP investigation check plus Quiz 4.

### The course project — The Backend Field Kit

- **Part A (10%) — the working repository:** the running-project repository stood up in Session 12, with `tools/env-check.sh` maintained as its environment gate.
- **Part B (10%) — the operations handbook:** pipelines library, Git recovery playbook, network debugging runbook, DNS drill record, TLS inspection record — written symptom-first, for a future self under pressure.
- **Part C (15%) — the request investigation report:** one HTTP request's complete life, evidenced with captured tool output at every layer, for both the field kit server and one public API.

Full specification, acceptance criteria and rubric: see "Course project" near the back of this pack.

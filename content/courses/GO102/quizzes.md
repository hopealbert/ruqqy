// GO102 — Weekly checkpoint quizzes, with answers and explanations.
// Administered at the Week 1–4 milestones; answers are for self-marking
// or instructor use after the attempt.

## Weekly checkpoint quizzes

Attempt each quiz closed-book at the week's milestone, then mark against the answers that follow it. Each question names the session it examines; below-standard results route to the "what to review if you are stuck" map in the appendices.

### Quiz 1 — Shell and filesystem (Week 1 · Sessions 1–6)

+ (S1) A command prints `bash: frobnicate: command not found` and `echo $?` shows 127. Name two distinct causes and the check for each.
+ (S2) Translate to rwx strings: 750, 640, 664. A file is `-rwxr-x---`: give its octal mode.
+ (S2) A web server (user `www-data`) cannot read files in a directory owned by you, mode 750, files 640. Which single permission bit is missing for the server, and why does file-level read not save it?
+ (S3) In `access.log` analysis, `uniq -c` produced hundreds of runs of the same status instead of five totals. What step was skipped, and why does it matter to `uniq` specifically?
+ (S3) Write the pipeline stage that prints only field 9 of each line, and the `sort` flags needed to order `5940, 900, 100` numerically descending.
+ (S4) A process shows STAT `Z`. What is it, what resources does it consume, and whose behaviour must change to remove it?
+ (S4) You set `NAME=ada` and run a child script; inside, `$NAME` is empty. Explain in one sentence and name the fix.
+ (S5) After copying files to a new laptop, SSH says a **server you use daily** has a changed host key. State the benign and hostile explanations and your exact next action.
+ (S5) `sha256sum -c` prints `FAILED` and exits 1 for a downloaded archive. Two conclusions you may draw, and one you may not.
+ (S6) A script uses `set -e` but a failing first stage of a pipeline goes unnoticed. Name the missing setting and explain the default rule it changes.

#### Quiz 1 — answers

+ Exit 127 = command not found. Causes: (a) the name is misspelled / the program is not installed — check with `command -v frobnicate`; (b) the program exists but is not on `PATH` (or `PATH` is broken) — check `echo $PATH` and the program's absolute path. (Session 1/4.)
+ 750 = `rwxr-x---`; 640 = `rw-r-----`; 664 = `rw-rw-r--`. `-rwxr-x---` = 750. (Session 2.)
+ The **directory's** execute bit for other/group: traversal is required before any file inside can be reached, regardless of the files' own read bits. (Session 2.)
+ `sort` before `uniq` was skipped. `uniq` collapses only **adjacent** duplicates, so an unsorted stream fragments the counts. (Session 3.)
+ `awk '{print $9}'`; numeric descending is `sort -rn` (with `-k` if a field other than the whole line is meant). (Session 3.)
+ A zombie: a finished process whose parent has not collected its exit status. It consumes no CPU/memory beyond a process-table entry. Its **parent** must reap it (or be restarted); killing the zombie is impossible. (Session 4.)
+ The variable was never **exported**, so it exists only in the current shell; children receive only environment variables. Fix: `export NAME`. (Session 4.)
+ Benign: the server was rebuilt or its keys rotated. Hostile: a man-in-the-middle is impersonating it. Next action: verify the new fingerprint through an independent channel (console/provider/colleague) before removing the old entry with `ssh-keygen -R` — never silence the warning blindly. (Session 5.)
+ May draw: the file's bytes differ from the reference checksum; the file must not be trusted/used. May **not** draw: **what** changed or that the change was malicious — corruption, truncation and tampering are indistinguishable to a hash. (Session 5.)
+ `set -o pipefail` is missing. By default a pipeline's status is its **last** stage's status; `pipefail` makes it the last **failing** stage's. (Session 6.)

### Quiz 2 — Git and the remote workflow (Week 2 · Sessions 7–12)

+ (S7) A commit object contains four kinds of content. Name them. Which of them does a branch name **not** appear in — and where do branch names live instead?
+ (S7) With one line staged and another unstaged in the same file, what does `git diff` show, what does `git diff --cached` show, and which areas does each compare?
+ (S8) State the graph condition under which a merge fast-forwards, and the condition that forces a three-way merge. What object does only the second create?
+ (S8) In a conflicted file, what do the regions between `<<<<<<< HEAD` / `=======` and `=======` / `>>>>>>> feature` contain?
+ (S9) You ran `git reset --hard HEAD~2` and lost a needed commit. Give the exact recovery sequence and the name of the mechanism that makes it possible.
+ (S9) A mistake was pushed to a shared branch yesterday. Amend, reset or revert — choose, and justify in one sentence using the shared-history rule.
+ (S10) A push is rejected as non-fast-forward. Explain what the remote is protecting, then give the four-step professional sequence that ends in an accepted push (no force).
+ (S10) `origin/main` shows yesterday's state though a teammate pushed an hour ago. Why, and what single command refreshes it?
+ (S11) A PR of 900 lines is approved in four minutes with no comments. Using the chapter's model, explain what most likely happened and the author-side change that prevents it.
+ (S11) Order these releases: only bug fixes since v1.2.3; a new backward-compatible endpoint since v1.2.3; a breaking response-format change since v1.2.3. Give the next version for each case.

#### Quiz 2 — answers

+ Tree hash, parent hash(es), author/committer with timestamps, message. The branch name appears nowhere in the commit; branches are refs — small files under `.git/refs/heads/` containing a commit hash. (Session 7.)
+ `git diff`: working tree → index — shows the unstaged line only. `git diff --cached`: index → HEAD — shows the staged line only. (Session 7.)
+ Fast-forward when your current commit is a direct ancestor of the branch being merged. Three-way when both sides have diverged from a common ancestor. Only the three-way merge creates a **merge commit** (two parents). (Session 8.)
+ Your current branch's version of the lines, then the incoming branch's version — two labelled proposals to be edited into the correct final content. (Session 8.)
+ `git reflog` to find the lost commit's hash; `git branch rescued <hash>` to pin it. Mechanism: the reflog — Git's record of pointer movements; the objects were never deleted, only unreferenced. (Session 9.)
+ `git revert`. Shared history is concrete: rewriting it (amend/reset + force) breaks every clone, while revert adds a new inverse commit that clones fast-forward onto. (Session 9.)
+ The remote protects the other line of work: accepting your tip would discard commits your branch does not contain. Sequence: `git fetch`; inspect the divergence (`git log --graph`, status ahead/behind); integrate deliberately (`git merge origin/main` or rebase); `git push`. (Session 10.)
+ `origin/main` is a **cached** remote-tracking label, updated only when you communicate with the remote. `git fetch` refreshes it (and changes nothing of yours). (Session 10.)
+ Rubber-stamping caused by size: a 900-line diff gets skimmed, not read. The author prevents it by splitting work into small, single-purpose PRs. (Session 11.)
+ Fixes only → v1.2.4 (PATCH). Backward-compatible addition → v1.3.0 (MINOR). Breaking change → v2.0.0 (MAJOR). (Session 11.)

### Quiz 3 — Networking and TLS (Week 3 · Sessions 13–18)

+ (S13) A timing capture reads: namelookup 0.002, connect 0.090, appconnect 0.260, starttransfer 0.910, total 0.940 (seconds). Compute the server-processing phase and name the stage a faster server CPU would improve.
+ (S14) For 172.16.35.128/26: give the network address, broadcast address and number of usable hosts.
+ (S14) A laptop shows addresses 192.168.1.20/24 and 169.254.8.4/16 on the same interface. Which one is a symptom, of what?
+ (S15) In one sentence each: what does flow control protect, and what does congestion control protect?
+ (S15) A client sends `abc` then `def` over one TCP connection; the server's first read returns `abcdef`. Explain in terms of what TCP promises, and state what UDP would have delivered differently.
+ (S16) After a DNS change, some users see the new site and some the old, six hours later. Explain without using the word "propagation", and name the control that should have been adjusted beforehand.
+ (S16) `dig` and a browser give different addresses for the same name. Give two legitimate reasons, naming the two lookup systems involved.
+ (S17) A client reports exit 60 with "no alternative certificate subject name matches target host name". Chain, name or dates — which check failed, and what are the two likely configuration causes?
+ (S17) What does TLS **not** hide from a network observer? Name three observable facts.
+ (S18) Two reports: (a) `Connection refused` instantly; (b) `Connection timed out` after 30 s. For each: what has been proven about the path and the host, and which cause family you investigate first.

#### Quiz 3 — answers

+ Server processing ≈ starttransfer − appconnect = 0.910 − 0.260 = 0.650 s. A faster server CPU improves exactly that phase (TTFB after connection setup); it does nothing for the 0.088 s connect or 0.170 s TLS phases. (Session 13.)
+ Mask /26 = 255.255.255.192; network 172.16.35.128; broadcast 172.16.35.191; usable 2^6 − 2 = 62. (Session 14.)
+ The 169.254 address is link-local self-assignment — a symptom that DHCP address assignment failed on that interface. (Session 14.)
+ Flow control protects the **receiver** (advertised window vs its buffers). Congestion control protects the **network** (sender pacing vs shared queues). (Session 15.)
+ TCP promises an ordered byte stream, not messages: the two sends are one stream region, and reads need not respect send boundaries. UDP would deliver two discrete datagrams, boundaries preserved (or drop one — no guarantee). (Session 15.)
+ Caches at several layers hold the old answer and serve it until its TTL expires; different users sit behind different caches with different remaining lifetimes. The record's TTL should have been lowered a day before the change. (Session 16.)
+ (a) `/etc/hosts` (or NSS) overrides DNS for the **system** path the browser uses, while `dig` speaks DNS only; (b) the browser's own cache or DNS-over-HTTPS resolver differs from the system resolver `dig` queried. (Session 16.)
+ The **name** check failed (chain may be perfectly valid). Likely causes: the certificate's SANs do not cover the requested host (e.g. covers `example.com`, not `www.example.com`), or the server presented the wrong certificate for that SNI name. (Session 17.)
+ The endpoints' IP addresses; the timing and sizes of the exchange; and classically the server name (SNI) — TLS hides content, not existence. (Session 17.)
+ (a) Refused is an **answer** (an RST returned): the path works, the host is up, but nothing listens on that port at that address — investigate service/port/bind. (b) Timeout is **silence**: packets are dropped or unrouted — investigate filtering, routes and path, not the application's port first. (Session 18.)

### Quiz 4 — HTTP and JSON (Week 4 · Sessions 19–24)

+ (S19) Define **safe** and **idempotent** in one sentence each, then classify: GET, POST, PUT, DELETE (both properties per method).
+ (S19) Assign codes: (a) login attempted with a wrong password; (b) an authenticated user requests another user's private document; (c) a well-formed JSON body whose fields fail validation; (d) the request was fine but the database is down.
+ (S19) Why is `200` with body `{"error":"not found"}` a contract violation? Name two kinds of machinery it betrays.
+ (S20) A session cookie lacks `HttpOnly` and lacks `Secure`. Name the concrete risk each omission creates.
+ (S20) "The API works in curl and Postman but the browser reports a CORS error." Explain in two sentences, naming who enforces what.
+ (S21) A response carries `Cache-Control: no-cache` and an ETag. On a second request, what **must** the cache do, what **may** it do, and what does it hope to receive?
+ (S21) Which directive actually forbids storing a response, and which directive limits storage to the end user's own cache (never a shared one)?
+ (S22) A sequential benchmark shows HTTP/2 and HTTP/1.1 tied; a parallel benchmark shows HTTP/2 clearly ahead. Explain both results from the transport models, in at most three sentences.
+ (S23) A JSON payload contains `{"id": 9007199254740993}`. After passing through a generic decoder it reads 9007199254740992. Explain the mechanism and give the standard industry defence.
+ (S23) In `{"due": null}` vs `{}` (no `due` key), the field read returns the same thing in most tools. Name the operator/question that distinguishes them, and one API-design situation where the distinction is load-bearing.

#### Quiz 4 — answers

+ Safe: read-only — no state change is requested or chargeable to the client. Idempotent: repeating the request has the same **effect** as doing it once. GET: safe, idempotent. POST: neither. PUT: not safe, idempotent. DELETE: not safe, idempotent (effect converges; a repeat may answer 404). (Session 19.)
+ (a) 401 (authentication failed). (b) 403 (identity known, permission denied — 404 is also defensible if the API deliberately hides existence; either accepted with the reasoning stated). (c) 422 (well-formed, semantically invalid; 400 acceptable where the API's documented contract uses it for all request faults). (d) 500 (or 503 if the service deliberately reports unavailability; the request itself was not at fault — never a 4xx). (Session 19.)
+ The status line is the contract that caches, monitors, alerting and retry logic read. A 200 stores an error as content in caches and reports success to monitoring — two betrayals (any two of: caches, monitors/alerts, retry logic, typed clients). (Session 19.)
+ Without `HttpOnly`, any JavaScript running on the page (including injected XSS) can read and exfiltrate the session token. Without `Secure`, the cookie will also travel over plain HTTP, exposing the bearer token to any on-path observer. (Session 20.)
+ The browser enforces the same-origin policy: the server answered, but without `Access-Control-Allow-Origin` permitting the page's origin, the browser withholds the response from the script. curl and Postman are not browsers and enforce nothing — their success was never evidence about the browser path. (Session 20.)
+ It **may** have stored the response, but **must** revalidate before reusing it — send a conditional request (`If-None-Match`). It hopes to receive `304 Not Modified`, reusing the stored body at header-only cost. (Session 21.)
+ `no-store` forbids storage. `private` restricts storage to the end user's private cache, excluding shared caches. (Session 21.)
+ Sequential requests cannot multiplex, so both versions pay the same per-request costs and server time dominates — a tie. In parallel, HTTP/2 interleaves many streams over one connection while HTTP/1.1 pays multiple connection setups and serialises per connection — the multiplexing advantage appears exactly under concurrency. (Session 22.)
+ JSON numbers are typically decoded as IEEE-754 doubles with 53 bits of integer precision; 9007199254740993 exceeds 2^53 and rounds to the nearest representable double, …992. Defence: transmit IDs as strings (and/or decode with explicit big-number handling such as Go's `UseNumber`). (Session 23.)
+ The `has`/presence question (`has("due")` in jq; key-existence checks elsewhere). Load-bearing in PATCH semantics: `null` can mean "clear this field" while absence means "leave it unchanged" — collapsing them makes one of the two operations inexpressible. (Session 23.)

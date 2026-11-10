// GO102 — Appendices: exercise solutions, glossary, cheat sheet,
// command reference, troubleshooting guide, stuck map.

## Appendix A — Exercise solutions

Solutions are deliberately compact: the working and the key idea, not a second copy of the chapter. Shell and Git solutions were verified against the pack's fixtures and practice repositories; where a result depends on your machine or network, the expected shape is stated.

### Chapter 1

+ **Exit-status hunt.** Any failing command works; a status beyond 1/2 to look for: `grep` returns 1 for "no match" and 2 for an error (e.g. a missing file) — `grep x /missing; echo $?` gives 2, and `man grep` documents both.
+ **Space in a name.** Unquoted, the shell splits `my notes` into two arguments, so `cd`/`cat` receive two paths and fail (or act on the wrong one). Quoted, the whole string is one argument. The shell does word-splitting **before** the program runs — the program never sees the quotes.
+ *`ls -d`.* `-d` lists the directory **itself** rather than its contents; `ls -d */` therefore lists directory names matching the glob instead of descending into each — the standard "just the subdirectories" idiom.
+ **Builtins (stretch).** Candidates: `cd`, `echo`, `export`, `history`, `pwd`. `cd` must be a builtin because a child process cannot change its parent's working directory; an external `cd` would change its own directory and exit, achieving nothing.
+ *`man printf` (stretch).* The manual has numbered sections; section 1 is commands, section 3 is library functions. `printf` exists in both (and as a shell builtin). Ask for the command's page with `man 1 printf`.

### Chapter 2

+ **The 403.** The server user falls into "other" (or a group it is not in); the directory's mode 750 gives other **nothing**, and without execute (traverse) on the directory the files' 640 read bits are unreachable. Minimal fix: grant traversal only — `chmod o+x site/` (711 effect on that directory) while files stay 640, or put the server user in the owning group. Opening files to 644 for everyone is the non-minimal answer.
+ **Links after deletion.** Hard link: still works — it **is** the file (same inode, link count drops to 1). Symlink: breaks (dangling) — it stores only the deleted name/path. Verify with `ls -li` before and after.
+ **Recent logs.** One route: `find /var/log -name '*.log' -mtime -7 -print0 | xargs -0 ls -lt | head`. (`-mtime -7` = modified within 7×24 h.)
+ **111/333 (stretch).** Mode `111` (execute only): you can `cat dir/known.txt` but `ls dir` is refused (no read). Mode `333` (write+execute, no read): you can create files and traverse to known names but still cannot list (listing needs read). Both prove read ≠ traverse.
+ **setgid (stretch).** `chmod g+s` on a directory makes new files inherit the directory's **group** (you saw `drwxrws---` in the chapter). Exactly right for a shared project directory where a team group must own everything created inside, regardless of creator.

### Chapter 3

+ **Bytes for 200s.** `awk '$9==200 {s+=$10} END {print s}' access.log`. Reconcile: the same accumulation over all statuses must equal the unfiltered total.
+ **Top talkers.** `awk '{print $1}' access.log | sort | uniq -c | sort -rn | head -1` for all requests; restrict with `awk '$9>=400 {print $1}'` for failures. (The fixture's two answers differ — by design; verify yours against those pipelines.)
+ **Per day.** The date sits in field 4 as `[09/Nov/2026:…`: `awk '{d=$4; sub(/^[/,"",d); split(d,a,":"); print a[1]}' access.log | sort | uniq -c` — five days in the fixture: 499 requests on 09 Nov, 500 each on 10, 11 and 12 Nov, and a single request on 13 Nov.
+ **cut/tr projection.** `cut -d' ' -f9 access.log | sort | uniq -c | sort -rn`. It is **less** robust: `cut` counts delimiters literally, so irregular spacing (double spaces, tabs, added fields with spaces) shifts fields; `awk` splits on whitespace runs and tolerates the variation. (Either breaks if the field **order** changes — the real fix is a parser that knows the format.)
+ **sed round (stretch).** `sed -n '990,1010p' access.log`; copy: `sed 's|/api/tasks/|/api/items/|g' access.log > access-items.log` (alternate delimiter `|` because the pattern contains `/`). Verify: `wc -l` equal; the original's checksum unchanged.
+ **Median (stretch).** Extract field 11 numerically sorted (`awk '{print $11}' | sort -n`), take the middle line (line 1000 of 2000 — average lines 1000/1001 for a strict median). Percentiles beat averages because latency distributions are skewed: 1% of requests above 1 s barely moves the mean but dominates user pain; p50/p95/p99 describe the **shape**.

### Chapter 4

+ **"Server is slow".** One process consuming CPU: high `%CPU` and `TIME` concentrated in one row, STAT `R`. Many waiting on disk: many rows in STAT `D` (uninterruptible sleep), low individual %CPU. The discriminator is the STAT column plus where TIME accumulates.
+ **kill semantics.** `kill` defaults to TERM: the process may catch it, clean up, take time, or refuse. `kill -9` (KILL) cannot be caught, blocked or ignored — the kernel terminates the process immediately with no cleanup. Difference in kind: TERM is a **request the process adjudicates**; KILL is an **order it never hears**.
+ **EDITOR not honoured.** Two explanations: (1) the startup file was never read by the shell that launched the script (non-interactive shells skip `.bashrc`); test by echoing `$EDITOR` in the launching context. (2) EDITOR was set but not exported, so the child never received it; test with `export`/`env | grep EDITOR` and `bash -c 'echo $EDITOR'`.
+ **pgrep vs grep (stretch).** The `ps aux | grep sleep` pipeline lists a row for the `grep sleep` process itself — a phantom. `pkill` built on such matching can kill the searcher or innocent bystanders; `pgrep -a` lists only real matches with their command lines.
+ *`$$`/`$!` (stretch).* `$$` = current shell's PID; `$!` = most recent background job's PID. Sequence: `sleep 20 & echo "started $!"; wait $!; echo "exit: $?"` — the sleep exits 0 after 20 s; interrupt it and `wait` reports 130-style statuses for signal deaths (128+signal).

### Chapter 5

+ **Teammate's private key.** Identity: authentication would be **as them** — actions, audit trails and blame attach to their identity, and you cannot prove who acted. Revocation: if either of you must revoke, the key dies for both; access cannot be withdrawn from one holder. Correct setup: **your** public key added as its own line in their servers' `authorized_keys` (or a shared role account with per-person keys).
+ **Host key changed.** Benign: rebuild/reinstall, key rotation, the IP reassigned to a new machine. Hostile: MITM impersonation. Verification: compare the presented fingerprint with one obtained independently (provider console, out-of-band message to the admin) **before** `ssh-keygen -R` and re-accepting.
+ **scp -r vs tarball.** Recursive copy: many round trips, per-file overhead, preserves nothing special but simple; tarballs: one stream, preserves permissions/links exactly, faster over latent links, atomic-ish delivery. Rule of thumb: few files, `scp`; trees or anything where permissions matter, tar.
+ **Port forward (stretch).** `ssh -L 8080:localhost:80 host` — a connection to **your** 8080 is carried through the SSH channel and emerges at the host, addressed to the host's localhost:80. You reach a service as if local that the network only exposes to the host.
+ **ssh_config (stretch).** Entries like `Host course` / `HostName …` / `User …` / `IdentityFile ~/.ssh/id_ed25519` make `ssh course` complete. Conceptually it is per-host **configuration defaults** — closest to the startup-file/environment family of Chapter 4: declarative context the tool consults before acting.

### Chapter 6

+ **Two more checks.** Disk: `df -P "$HOME" | awk 'NR==2 {print $4}'` gives available KiB; pass if ≥ 2,097,152. Key: `[ -f ~/.ssh/id_ed25519.pub ]` plus a permission test on the private key (`stat -c %a` = 600). Both increment the same failure counter and print in the same PASS/FAIL style — the chapter's structure absorbs them unchanged.
+ **backup-notes.sh (model shape).** Shebang + `set -u`; argument check `[ $# -ne 1 ]` → usage to stderr, exit 2; `mkdir -p "$HOME/backups"`; `stamp=$(date +%Y%m%d-%H%M%S)`; `tar czf "$HOME/backups/notes-$stamp.tar.gz" -C "$(dirname "$1")" "$(basename "$1")"`; `sha256sum` of the result printed; exit 0. `bash -n` clean; every expansion quoted.
+ *Four failure modes in `cd $1; rm -rf *.tmp`.* (1) Unquoted `$1` — a path with spaces splits and `cd` fails or lands elsewhere. (2) No check that `cd` succeeded — `rm` then runs **in the original directory**. (3) If `$1` is empty, behaviour depends on shell flags — with no `set -u`, `cd` goes home and deletes there. (4) `*.tmp` unquoted glob can expand to an unexpected set (or stay literal and error confusingly). Defensive rewrite: `set -euo pipefail`, quoted `"$1"`, `cd -- "$1" || exit 1`, print the directory before deleting, and consider `find . -maxdepth 1 -name '*.tmp' -print` before `-delete`.
+ **--quiet (stretch).** Parse `case "$1"` before checks set a flag; `pass()` returns early when quiet. The exit contract must not change: quiet changes **reporting**, not **verdicts** — callers (CI, humans scripting the gate) depend on exit status precisely so output preferences cannot break them.
+ **shellcheck (stretch).** `bash -n` catches syntax only. Shellcheck additionally flags practice: unquoted expansions (SC2086), unused variables, unsafe `cd` without error handling — the difference between "parses" and "is correct under adversity".

### Chapter 7

+ **cat-file census.** Method: `git cat-file -p 'HEAD^{tree}'` recursively (or `git ls-tree -r HEAD`). Files with identical content share one blob hash — spot them by sorting `git ls-tree -r HEAD` output on the hash column. The root commit's commit object has no `parent` line — that absence is the proof.
+ **Amend changes the hash.** The commit object **contains** the message text; hash = fingerprint of the whole object, so a new message means a new object and hash. Descendants name their parent by hash, so each descendant must also be rewritten to point at the replacement — the cascade that makes shared-history rewriting disruptive.
+ **Status annotation.** "Changes to be committed" = HEAD vs index; "Changes not staged" = index vs working tree; "Untracked" = present in the working tree, absent from the index. Annotate each line with its pair.
+ **Growth (stretch).** `count-objects` grows by small deltas: unchanged files are the **same blobs** (stored once); each commit adds one new blob for the changed file, one or a few trees, one commit. Snapshots are logical; storage is deduplicated by content addressing.
+ **Plumbing (stretch).** `git hash-object -w file` prints and stores a blob hash; `git update-index --cacheinfo 100644,<hash>,name` stages it without a working-tree file; `git write-tree` seals a tree. Everything porcelain does is compositions of these writes plus ref updates.

### Chapter 8

+ **Why --no-ff.** A merge commit records that a body of work was developed on a branch and integrated at a point in time: the feature's commits stay grouped, the integration is revertible as one unit (Session 9's `revert -m 1`), and `main`'s first-parent history reads as a list of integrations. Teams requiring it are buying archaeology and clean reverts.
+ **Same text, both sides.** If both branches changed the same line to the **same** content, the three-way merge takes it silently — the changes are identical, so there is nothing to decide. (Most beginners predict a conflict; Git compares against the ancestor and sees one effective change.)
+ **Wrong merge recovery.** Before committing anything: `git merge --abort`. Proof: `git status` clean, and `git log --graph` identical to the pre-merge graph (compare hashes).
+ **Octopus (stretch).** `git merge b1 b2` creates a commit with three parents when all merge cleanly. Git refuses octopus with conflicts because conflict resolution semantics are defined pairwise (two proposals, one ancestor); a three-way **content** dispute has no canonical shape.
+ **Binary conflicts (stretch).** Git marks the file conflicted but cannot show markers; you choose per file: `git checkout --ours path` / `--theirs path`, then `git add`. Hence the rule: generated binaries are build **outputs** (Session 12), never source — they cannot be merged, diffed or reviewed.

### Chapter 9

+ **Reflog timeline.** Read `git reflog` top-down (newest first) and reverse it into a chronology; each entry names the action (`commit`, `reset: moving to …`, `merge`, `checkout: moving from … to …`). Recoveries begin at the entry immediately **after** the last good state (for a reset: the entry the reset moved **from**).
+ **Force-push answer.** Your own unshared branch: force merely moves your label; no one else's graph references the old tip, and the reflog covers accidents. On `main`: collaborators' clones hold the old history as their baseline; your rewrite makes their next pull a divergence between two "mains", and any work they based on the discarded commits is orphaned. Private = clay, shared = concrete (revert).
+ **log -S.** E.g. `git log --all -S 'Pro' -- README.md` (add `-p` to see each diff). Interpret by reading the commits it returns in date order: introduction, any modification, removal — the word's biography in the file.
+ **Stash playbook (stretch).** Entry: "Dirty tree, must switch": `git stash push -u -m "wip: <what>"` (includes untracked), switch, work, return, `git stash pop`. `--keep-index` variant when the staged part should stay. `git stash branch <name> <stash>` when the base has moved and pop conflicts — the stash becomes a branch at its original base.
+ **Expiry experiment (stretch).** Create a commit, reset it away, note its hash; `git fsck --unreachable` lists it as unreachable-but-present. Reflog entries default to 90 days (`gc.reflogExpire`), unreachable objects are pruned by `git gc` after a further grace period (`gc.pruneExpire`, default two weeks from the reflog expiry in practice). Implication: rescues are prompt, and "deleted last quarter" is genuinely gone.

### Chapter 10

+ **remotes.md diagrams.** Three graphs: before fetch (clone B's `main` and `origin/main` agree; the **remote's** main has advanced, invisibly to B), after fetch (B's `origin/main` moves to the remote's tip; B's `main` unmoved; divergence visible), after merge (B's `main` = merge commit with both parents; push fast-forwards the remote). Arrows: fetch moves only `origin/*`; merge moves only the local branch; push moves only the remote's ref.
+ **Different fetch/push URLs.** Fetch from a read-only mirror (fast, close) but push to the canonical host; or fetch anonymously over HTTPS while pushing over SSH. A second remote earns its place in the fork workflow: `upstream` = the original project (fetch improvements), `origin` = your fork (push).
+ **The --force answer (model).** Paragraph 1: force instructs the remote to move its branch to your tip **discarding** commits it holds that you lack — on a shared branch that deletes teammates' work from the branch's history and breaks every clone's baseline. Paragraph 2: instead — `git fetch`; inspect (`git log --graph --all`, `git status` ahead/behind); integrate (`git merge origin/main`, or rebase your commits onto it); resolve any conflict as Session 8; `git push`. Accepted, with all work preserved.
+ **--prune (stretch).** `origin/<branch>` labels are your cache of the remote's branches; plain fetch adds/updates but does not remove labels for deleted remote branches (conservatism: absence of evidence). `--prune` deletes labels whose remote branch is gone, keeping your cache honest.
+ **Upstream (stretch).** A branch without upstream: `git push` refuses with "The destination you provided is not a full refspec" / "no upstream branch" guidance, because push does not guess which remote branch your local branch feeds. `git branch -vv` shows `[origin/main: ahead 1]` style annotations when set. `push.default=simple` (the modern default) pushes the current branch to its same-named upstream.

### Chapter 11

+ **Message rewrites.** Original failures to hunt: past-tense summaries ("added feature"), subject lines that name the **what file** instead of the **why**, missing bodies on non-obvious changes. Model shapes: "Add link expiry check\n\nShort links previously lived forever; expired links now return 410 so crawlers stop indexing dead campaigns. Closes #12."
+ **The 1,400-line review comment (model).** "Thanks — there's good work here, but I can't review this as one change: it mixes three separable things, and a defect in any one would force reverting all. Please split into: (1) the storage refactor alone, no behaviour change; (2) the new endpoint on top of it; (3) the bug fix, which looks independent and should land first. Happy to fast-track each at that size." — constructive, specific, names the three PRs.
+ **Semver calls.** (a) v1.2.4 — PATCH: fixes only, interface unchanged. (b) v1.3.0 — MINOR: new capability, existing clients unaffected. (c) v2.0.0 — MAJOR: existing clients' expectations break; the version number is the warning label.
+ **CODEOWNERS (stretch).** A file mapping paths to reviewers: `/docs/ @you`, `/tools/ @you` (solo: still documents ownership intent), `/.github/ @you`, `* @you` as the default. For `tools/env-check.sh` the owner is whoever maintains the environment gate — the point is that a change there **requires** that review under branch protection.
+ **Landing strategies (stretch).** Merge commit: preserves branch structure and true chronology; revert of a feature = revert the merge (`-m 1`); archaeology richest. Squash: one clean commit per PR on `main`; branch detail lost (it lives in the PR); revert trivially single-commit. Rebase-merge: linear history of the branch's own commits; hashes rewritten at landing; bisect-friendly. Solo-but-disciplined recommendation: squash or merge commit — either defensible; squash keeps `main` to one commit per reviewed unit, which suits a single-author history read by assessors.

### Chapter 12

+ **README setup.** Graded by execution: the sequence must include clone, `./tools/env-check.sh`, and the skeleton's run command exactly as GO101 specifies, with no step requiring knowledge the text does not provide. Test in a fresh directory, as written.
+ **Binary policy (model).** "We don't commit build outputs: Git stores every version forever (Chapter 7's object model), so binaries bloat every clone and can be neither diffed nor merged. Releases are distributed as annotated tags with built artefacts attached (Session 11's mechanism), which is the channel designed for it."
+ **Labels (stretch).** A restrained model set: type: `bug`, `feature`, `chore`, `docs`; status: `ready`, `in-progress`, `blocked`; size: `S`, `M`, `L` (10 total). The guide paragraph should state that a label is a **queryable claim** — if nobody filters by it, it does not earn existence.
+ **Feature template (stretch).** Sections: Problem (who hurts, how), Proposal, Acceptance criteria (checklist — the contract GO103 will implement against), Out of scope. The criteria section is the load-bearing one: it converts a wish into testable work.

### Chapter 13

+ **Phase attribution.** Handshake = connect − namelookup; TLS = appconnect − connect; server = TTFB − appconnect; transfer = total − TTFB. Faster server CPU → the server phase only. A **closer** server → every network round trip shrinks (handshake, TLS, TTFB's trip, transfer). A cache → can eliminate the request entirely (fresh) or reduce it to a revalidation (Session 21).
+ **09:00 TTFB spikes, flat connects.** Consistent hypotheses: scheduled job/cron on the server consuming CPU at 09:00; a traffic surge queueing requests (server saturated, network fine); a downstream dependency (database backup window) slowing responses. Separating observations: server CPU/load graphs at 09:00 (job vs surge: surge shows request-rate spike first); dependency latency metrics; whether **all** endpoints spike or only data-heavy ones.
+ **71 requests.** After the first response (the HTML) names the sub-resources, the browser fetches them over **already-open** connections (keep-alive / multiplexing) — stages 4–5 are paid once per connection, not per request. The first request pays: DNS (cold), TCP handshake, TLS handshake, and the discovery of what else is needed.
+ **Double-run (stretch).** Run 2 typically shows: namelookup ~0 (DNS cache), appconnect ~0 if the connection is reused within one process invocation it is not — separate curl processes cannot share connections, so the honest delta is DNS and (for browsers) connection/TLS reuse. If your run 2 connect also drops, your "two runs" shared something (a proxy with keep-alive) — name it.
+ **RTT budget (stretch).** New HTTPS: 1 RTT TCP + 1 RTT TLS 1.3 + 1 RTT request/first byte ≈ 3 × 80 ms = 240 ms floor for TTFB (plus DNS). Session 22 removes: QUIC integrates transport+crypto (saves one), 0-RTT resumption can save another for repeat visits.

### Chapter 14

+ **Bind postures.** 127.0.0.1: only processes on this machine. 192.168.1.20: machines that can route to that interface (the LAN, in practice). 0.0.0.0: **all** interfaces — LAN and public alike. As a bind address 0.0.0.0 means "every local address", a wildcard claim, not a destination anyone sends to.
+ **Same-network calls.** Laptop ↔ phone: same /24 (192.168.0.0/24) — direct. Neighbour at 192.168.1.15/24 is on a **different** network (third octet is inside the /24 host range boundary — 192.168.0.x vs 192.168.1.x are different networks at /24) — traffic must route via a gateway, if one connects them at all. "We're all 192.168" confuses a **range family** with a **network**: the prefix decides, not the first two octets.
+ **Firewall verdict.** Refuse: 172.16.5.4 is private (172.16.0.0/12) but it is **not inside** 10.0.0.0/8 — "private" is three ranges, not one rule. A single prefix covering all of RFC 1918 does not exist as one CIDR (the ranges are non-contiguous); the /0-style "cover everything private-ish" shortcut would also swallow public space — which is why rules enumerate the three ranges explicitly.
+ **\/31 (stretch).** RFC 3021 repeals the assumption that network and broadcast addresses must be reserved: on a point-to-point link there are exactly two endpoints and no broadcast domain to protect, so both addresses are assignable. The formula becomes 2^(32−N) for /31 (and /32 is a single host route) — the "−2" is a convention of broadcast networks, not a law of addressing.
+ **169.254 narrative (stretch).** Link layer up; the DHCP request went unanswered (server down, VLAN wrong, or the network requires authentication first), so the host self-assigned link-local. Fix order: cable/link state, DHCP service reachability (another client on the same segment), then the host's own client configuration — in layer order, per Session 18.

### Chapter 15

+ **TIME_WAIT on the client.** The client closed first (it initiates and finishes short requests), so the client's side holds the wait state — by design, finite (about a minute), and normally harmless. It becomes a fault only at ephemeral-port exhaustion rates. Design changes: client-side, reuse connections (keep-alive pools) instead of a connection per request; protocol-level, HTTP/2's single multiplexed connection (or HTTP/3) collapses hundreds of short connections into one.
+ **SYN-SENT for 30 s.** A RST would mean "host answered, port closed" instantly; retransmitted SYNs with silence mean the packets (or replies) are being **dropped**: a firewall DROP rule, a wrong route/black hole, or a host so down it cannot even refuse. Layers still suspect: link/internet and filtering — **not** the application, which was never reached.
+ **Voice vs update.** Voice: UDP at the media layer — a late packet is worthless, loss sounds better than delay; the application adds jitter buffering and concealment, and signalling can still use reliable channels. Update download: TCP — a missing byte corrupts the artefact, order matters, retransmission is exactly the requirement. (Or UDP plus an application reliability layer — the QUIC lesson — but the burden of proof is on the builder.)
+ **CLOSE_WAIT growth (stretch).** Their side closed; **your** side never did — CLOSE_WAIT is closed by the local application calling close. Growing rows = the server application leaks connections (missed close on some path — typically error paths). Grep first for the handler's response-body/connection handling asymmetry: opens without a matching deferred close.
+ **RTT floor (stretch).** TCP 1 RTT + TLS 1.3 1 RTT + request/response 1 RTT = 3 RTT ≈ 240 ms at 80 ms. HTTP/2 does not remove an RTT here (same TCP+TLS shape); QUIC removes one by integrating the handshakes (2 RTT), and 0-RTT resumption can remove another for repeat connections (1 RTT) — at the replay-safety price of Session 22's exercise.

### Chapter 16

+ **Migration runbook, rewritten.** "Lower the record's TTL to 300 at least one old-TTL period (e.g. 24 h for a former 86400) before the change. At change time, update the authoritative record. Users will see the new address as their caches' copies expire — within at most the **old** TTL from the moment each copy was cached, typically much sooner. There is no propagation step to wait for; there are only caches to expire."
+ **SERVFAIL but the site loads for you.** SERVFAIL is the **resolver's** failure to obtain/validate an answer (broken delegation, DNSSEC validation, upstream fault) — it describes one resolver's attempt, now. Your browser still loads because its answer came from a **cache** (browser/OS/resolver) populated before the failure: four caches, independent fates.
+ **CNAME at the apex.** The apex must hold SOA and NS records by definition, and a CNAME may not coexist with **any** other record at the same name (it asserts "this name is entirely that other name"). Hence providers refuse; the workarounds are ALIAS/ANAME-style flattening offered by some providers, or hosting the service at `www` and redirecting.
+ **Oversized answers (stretch).** The response sets the TC (truncated) bit when it exceeds the UDP size the client advertised (historically 512 bytes, extended by EDNS); the client retries over TCP. Another Session 15 sighting: DNS is UDP-first with a TCP fallback, not UDP-only.
+ **Authoritative mismatch after expiry (stretch).** Remaining explanations: (1) you are querying **different** authorities than you think (delegation changed; check NS at the parent); (2) deliberate filtering/synthesis by one resolver (compare `dig @1.1.1.1` with querying the authoritative server directly); (3) split-horizon DNS — the same zone intentionally answers differently by querier network. Distinguish by querying the listed NS servers directly with `dig @ns` from two networks.

### Chapter 17

+ **www vs apex split.** Configurations: (1) the certificate's SANs list `example.com` but not `www.example.com` (issued for the apex only); (2) two different virtual hosts/certificates are served by SNI, and the `www` vhost still presents an old/wrong certificate. Fix class: reissue with both names in SANs, or correct the SNI-to-certificate mapping. Diagnose with `openssl s_client -servername <each name>` and compare presented certificates.
+ **Expired test certs.** Every click-through teaches a team that certificate warnings are noise to dismiss — the exact reflex real attacks (and real production expiries at 2 a.m.) then exploit. Test environments are where the reflex is **trained**; keep them valid, and let failures stay alarming.
+ **Reading s_client.** Signature: `sigalg: RSA-SHA256` on the chain entry; key: `a:PKEY: rsaEncryption, 2048 (bit)` (and "Server public key is 2048 bit"). Forward secrecy: yes — `Server Temp Key: X25519` shows an **ephemeral** exchange, so session keys are not recoverable from the server's long-term key.
+ **Revocation (stretch).** CRLs are downloadable lists (scale and staleness problems); OCSP asks the CA per certificate (latency, privacy, and the CA becomes a runtime dependency); stapling has the server attach a recent OCSP proof. Browsers soft-fail because hard-failing on an unreachable responder would break the web for CA outages — accepting "unknown" revocation. Implication: in practice the **expiry date** is the only revocation that reliably fires — short lifetimes are the real mitigation (hence 90-day certificates and automation).
+ **SNI vs Host (stretch).** HTTP names the site in a **header of the request itself** — but by then the connection exists, so one IP can demultiplex by reading `Host`. HTTPS must choose a certificate **before** any HTTP exists, during the handshake — the chicken-and-egg that SNI (the name, in the ClientHello) solves. Joint statement: at both layers the name travels with the client; TLS merely needs it one round earlier.

### Chapter 18 (practice + clinic model solutions)

Clinic model solutions (the six seeded faults; your ports/hosts will have differed):

+ **Station 1 — forgotten override.** `getent` resolves the name to 127.0.0.1 while `dig` returns the real address → the **system** path is overridden: `/etc/hosts` contains a leftover entry (Session 16's lab, un-removed). Fix: remove the entry; verify both witnesses agree. Lesson: two name systems, two truths.
+ **Station 2 — wrong interface.** Client via LAN address refused/timeouts; `ss -tln` shows the service on `127.0.0.1:<port>` only. Cause: bind address. Fix: bind the intended interface (or 0.0.0.0, deliberately). Verify from the LAN address.
+ **Station 3 — wrong port.** Instant refusal; `ss` shows the service healthy on a neighbouring port. Cause: client configuration. Fix the URL/config, not the server.
+ **Station 4 — expired certificate.** Exit 60 naming expiry; `openssl s_client`/x509 dates show `notAfter` in the past. Fix: reissue/renew the certificate (and add the expiry to a calendar). `curl -k` success confirms channel-vs-identity but is not the fix.
+ **Station 5 — IPv6 only.** `ss` shows `[::1]:<port>`; IPv4 attempts refused, IPv6 succeed. Fix: listen dual-stack or on the intended family.
+ **Station 6 — the drop.** Client **times out** (contrast Station 3's refusal); the service answers locally (`curl` on the host succeeds; `ss` healthy). A DROP firewall rule on the path discards silently. Fix: amend the rule (or document the filter as the location of the fault, with the local-success evidence attached).

Practice exercises:

+ **Office-only failures, ping fine.** Ping exonerates link/internet reachability for ICMP only. Remaining suspects: TCP filtering by egress rules (office firewall treats the API's port/IP differently), DNS (office resolver answers differently — split-horizon or stale), TLS interception by the office proxy. First probe, **from the office**: the Chapter 13 timing trace (`curl -w`) — its phases localise which stage differs before any theorizing.
+ **Some clients, "expired", cert valid.** Hypotheses: (1) the failing clients' **clocks** are wrong (fast), so a valid cert reads as expired — check `date` on a failing client; (2) those clients are being served a **different** certificate (another node/SNI entry with an actually-expired cert) — compare presented chains with `s_client -servername` from both populations.
+ **Port collision "fix".** Runbook form: Symptom — refused connection to service A. Root cause as fixed: client pointed at wrong port. New faults: (1) two services now claim one port **on the same machine eventually** — the second bind will fail with address-in-use when they coincide; (2) service A's real clients (correctly configured) now reach the **wrong service**. Lesson recorded: fix the side that is wrong, evidenced, not the side that is convenient.
+ **Fault design (stretch).** Graded on: a symptom card that does not leak the layer; a cause reproducible by seeding; a model log whose every step follows the method.
+ **netcheck sketch (stretch).** Automatable: resolution (getent), TCP connect (curl exit code / bash /dev/tcp), TLS verdict (curl without -k), HTTP status — each a stage gate reporting the first failure. Human-required: interpreting **which** of several causes a stage failure means (server-side evidence, intent, history) and all remediation judgement. Automation localises; it does not diagnose.

### Chapter 19 (tribunal key + exercises)

The status-code tribunal — model answers (defensible alternatives earn marks with their argument):

+ Login, wrong password → **401** (authentication failed).
+ Another user's document, valid token → **403** (identity known, permission denied; **404** accepted if defended as deliberate existence-hiding).
+ Missing title in an otherwise valid creation → **422** (well-formed, semantically invalid; **400** accepted under a documented API-wide convention).
+ ID already exists on create → **409** (state conflict).
+ DELETE, second time → **404** (the resource is gone; the **effect** remains idempotent — or **204** if the API defines deletion as an always-success state operation; either, defended).
+ Body that is not JSON at all → **400** (malformed in form, before semantics).
+ Rate limit exceeded → **429**, with `Retry-After`.
+ Database down, request well-formed → **500** (or **503** if framed as temporary unavailability with retry guidance; never a 4xx — the client is not at fault).
+ Permanently moved endpoint → **301** (or **308** where the method must be preserved — the stronger modern answer for APIs).
+ Search that found nothing → **200** with an empty result set (an empty collection is a successful answer; **404** would claim the **endpoint** is missing).
+ Disallowed upload type → **415** Unsupported Media Type is the precise code (accept **400**\/**422** with argument; the tribunal's teaching point is that the working set extends where semantics demand).
+ Deploying, retry in 30 s → **503** with `Retry-After: 30`.

Exercises:

+ **Status policy rewrite.** Table: not found → 404 (error body optional, machine fields welcome — under the right status), invalid input → 400/422 per the documented split, wrong password → 401. The PR paragraph must name: caches storing error bodies as content under 200; monitoring/alerting keyed on 5xx rates seeing nothing; retry logic that retries only transient 5xx never firing.
+ **DELETE idempotency.** Both consistent. Idempotency constrains **effect on state**: after the first DELETE, the resource is absent; a second DELETE leaves it absent — identical effect. Responses (200/204 first, 404 second) are not part of the definition.
+ **Create-or-replace with client ID.** PUT: the operation converges — a retry after a mid-transfer failure (Chapter 15) simply re-sends the same intended final state, safely. POST would create-or-duplicate depending on whether the first attempt landed — unknowable after a timeout — which is precisely the ambiguity idempotency exists to remove.
+ **HEAD vs GET (stretch).** HEAD = identical status and headers, no body. `Content-Length` in a HEAD response states the size the GET **would** return — a claim about a body that is not present, which is the point (cheap existence/size probes).
+ **418 (stretch).** `/status/418` answers `418 I'm a teapot` (an April-fools RFC relic that implementations kept). Culture preserved the joke **because** the number is the contract: phrases and bodies evolve, codepoints are forever — clients branching on 418 behave the same across decades.

### Chapter 20

+ **Missing attributes.** No `HttpOnly`: page JavaScript (including an XSS payload) can read the cookie and exfiltrate the session token — session theft without touching the network. No `Secure`: the browser will attach the cookie to any plain-HTTP request to the host, exposing the bearer token to on-path observers (and to whoever answers a spoofed HTTP request). No `SameSite`: cross-site forms/requests carry the cookie, enabling classic CSRF — the forged request arrives fully authenticated.
+ **text/html JSON errors.** Misleads: content-negotiating clients (which select parsers by `Content-Type`), and any intermediary/tool that renders or sanitises by type — plus contract-testing that asserts JSON. Fix: the error path sets `Content-Type: application/json` (and ideally a problem-details body) explicitly; test the error path, not just success.
+ **The CORS paragraph (model).** "Your fetch **reached** the API and the API answered 200 — the server logs are truthful. The browser then applied the same-origin policy: because the response carried no `Access-Control-Allow-Origin` for our origin, it refused to hand the response to the page's script and reported a CORS error instead. curl/Postman have no such policy, so they showed the raw success all along. The fix is response headers on the API."
+ **Vary (stretch).** Without `Vary: Accept`, a shared cache keys the response by URL alone: the first representation stored (say JSON) is served to later clients whose `Accept` asked for text — confidently wrong content, correctly cached. `Vary` instructs the cache to include the named request headers in its key.
+ **Cookie prefixes (stretch).** `__Secure-` requires the `Secure` attribute to be set at all; `__Host-` additionally requires `Secure`, `Path=/` and **no** `Domain` (host-only, not overridable by subdomains). They convert review-checklist items into parser-enforced facts: a mis-set cookie is rejected by the browser rather than discovered in an audit — impossibility beats documentation because it cannot be forgotten under deadline pressure.

### Chapter 21

+ **Three policies.** Articles: `public, max-age=3600` + ETag — shared caches help; within the hour the content is contractually static. Front page: `public, max-age=60` (or `s-maxage` tuning) + ETag — a minute of trust, then cheap revalidation. Account endpoint: `private, no-cache` at most — and `no-store` where the payload is sensitive; never shared, always revalidated. Each defended by change cadence and sensitivity.
+ **"no-cache, so safe."** Wrong twice: `no-cache` **permits storage** — copies exist in caches, merely requiring revalidation before reuse; and traffic still occurs (conditional requests) though bodies are saved. The author believed they had written `no-store`. Privacy posture comes from the storage rule, not the revalidation rule.
+ **Stale prices at 98% hits.** The freshness window outlives the data's real change cadence. Change: shorten `max-age` (or move price-bearing responses to `no-cache` + strong ETags), so hits become revalidations — mostly 304s. Predicted origin effect: request count rises sharply (every reuse asks), body bandwidth stays low, load increase is the cheap kind (comparisons, not generations) — and correctness returns.
+ **stale-while-revalidate (stretch).** It permits a cache to serve a stale response **while** fetching a fresh one in the background, converting the revalidation latency (and, paired with `stale-if-error`, origin outages) from user-visible stalls into background refresh. Right when content is eventually-consistent by nature and a slightly-old copy is harmless — news fronts, catalogues; wrong for prices-at-checkout or permissions.
+ **Weak ETags (stretch).** `W/"…"` asserts semantic equivalence, not byte identity — legitimate when representations differ in bytes but not meaning (a gzip variant, a re-serialised JSON with reordered keys). Weak tags are disqualified from range requests and any byte-exact conditional operation, which require strong comparison.

### Chapter 22

+ **Rounds arithmetic.** 40 assets, 6 connections, one request at a time per connection: ⌈40/6⌉ = 7 sequential rounds (plus the initial page). Under HTTP/2: all 40 streams in flight together — effectively one round, bounded by the slowest asset and the server's concurrency. Formula: rounds = ⌈assets / connections⌉ for 1.1; ≈1 for /2.
+ **Lossy-link reversal.** HTTP/2's single TCP connection: one lost packet stalls delivery of **every** stream (TCP's ordered stream — the transport layer's head-of-line). Six 1.1 connections localise a loss to one connection's stream. HTTP/3 removes it by making streams independent **at the transport** (QUIC): loss stalls only the affected stream.
+ **Dropping 1.1 (model response).** Points: 70% of current clients would break or fall back to nothing — the proposal removes the floor of the version system; HTTP/1.1 is also the lingua franca of health checks, scripts and origin hops; the **complexity** it supposedly removes lives in libraries, not in our code. Recommendation: keep 1.1 enabled indefinitely; invest in /2+/3 at the edge where measurements justify.
+ **0-RTT replay (stretch).** 0-RTT data is sent before any server reply, hence before the server can contribute freshness — a captured request can be **replayed** verbatim by an attacker. For a safe read, replay is harmless. For `POST /charge`, the replay **is a second charge**: non-idempotent effects must never ride 0-RTT.
+ **CRIME/HPACK (stretch).** gzip-style compression of headers that mix secrets (cookies) with attacker-influenced values lets an attacker guess the secret byte-by-byte from compressed lengths (CRIME, against TLS-level compression). HPACK was designed with this in its threat model: a static/dynamic dictionary with Huffman coding, and **never-indexed** marking for sensitive fields — compression that does not create the oracle.

### Chapter 23

+ **Format choices (model).** (a) JSON — strict, universal, debuggable; the public contract. (b) YAML — comments and readability for hand-edited config, with quoting discipline for scalars. (c) Protobuf/binary — schema-first compactness at measured volume; humans rarely read the wire. (d) multipart/form-data — the browser's native binary-safe upload. (e) JSON (or XML with schema) — ten-year readability argues the most boring, best-documented, tool-independent format; JSON's strictness and ubiquity win over YAML's drift risk.
+ **The …992 incident.** The ID crossed a double-typed representation somewhere: producer serialised a 64-bit integer into JSON (the JSON itself may hold the exact digits), a generic decoder (JavaScript client, Go `any` decode, jq arithmetic, an intermediate analytics hop) materialised it as float64 and rounded. Producer fix: emit the ID as a JSON string. Consumer fix: decode with exact-number handling (`UseNumber`/`Int64`, a big-int JSON library) — and audit every hop, since one float anywhere on the path loses the digit permanently.
+ **PATCH design.** Clear: `{"due": null}` (the field is set to null = no due date). Leave unchanged: `{}` — or a body simply omitting `due` while changing other fields. The vocabulary: presence-with-value = set; presence-with-null = clear (API must document this); absence = untouched. All three states expressible, none overloaded.
+ **YAML surprises (stretch).** `no` → false (and `y`, `on`, `off` in 1.1 lore), `1:20` → a sexagesimal number (75 in YAML 1.1), unquoted `2026-11-12` → a parsed **date**, not a string. Defence: quote anything meant as a string, especially in CI files where a `on:` key famously becomes boolean `true` in YAML 1.1 parsers ("the `on:` bug") — CI configuration is where hand-edited YAML meets automation that cannot ask questions.
+ **Schema sketch (stretch).** `{"type":"object","required":["id","title","done"],"properties":{"id":{"type":"string","pattern":"^[0-9]+$"},"title":{"type":"string","minLength":1},"done":{"type":"boolean"},"due":{"type":["string","null"],"format":"date"}}}`. It catches **shape** wrongness — missing fields, wrong types, malformed dates — that a parser (which only proves "is JSON") cannot.

### Chapter 24

+ **Trace comparison.** Assessed individually: the delta must be attributed to a layer (a phase changed; name the phase's owner) rather than merely reported.
+ **Misconception post-mortem.** Assessed individually against the pattern: belief stated honestly, the killing experiment cited (chapter/lab), the replacement rule stated as an instruction to a future self.

## Appendix B — Glossary (the course's working vocabulary)


| **ALPN** | Application-Layer Protocol Negotiation: the TLS extension that selects the HTTP version during the handshake. |
| --- | --- |
| **Authoritative server** | The DNS server that holds a zone's actual records; all other answers are caches or referrals. |
| **Blob / tree / commit** | Git's object types: file contents; a directory listing; a snapshot (tree + parents + message). |
| **Cache-Control** | The header carrying caching instructions: freshness, storage and revalidation rules. |
| **CIDR** | Classless Inter-Domain Routing notation: `address/prefix-length`, the split point between network and host bits. |
| **CORS** | Cross-Origin Resource Sharing: the header protocol by which a server permits browsers to expose its responses to other origins' scripts. |
| **ETag** | An opaque version tag for a response's exact content; the strong validator. |
| **Fast-forward** | A merge (or push) where the target pointer simply advances to a descendant commit; no new commit is created. |
| **Head-of-line blocking** | A slow or lost item stalling everything queued behind it — at the HTTP layer (1.1) or the transport layer (TCP). |
| **Idempotent** | A method whose repetition has the same effect as a single performance. |
| **Index (staging area)** | Git's proposed-next-commit snapshot; where partial, reviewable commits are assembled. |
| **known_hosts** | The SSH client's record of previously accepted host keys; the basis of changed-key warnings. |
| **NAT** | Network address translation: rewriting source addresses/ports so many private hosts share one public address. |
| **Origin** | (Git) the conventional name of the remote you cloned from. (HTTP/CORS) the scheme + host + port triple identifying a web origin. Context decides; both are "where it came from". |
| **Preflight** | The automatic `OPTIONS` request a browser sends before a non-simple cross-origin request, asking CORS permission. |
| **Reflog** | Git's local diary of ref movements; the mechanism behind most recoveries. |
| **Remote-tracking branch** | `origin/main` and kin: your cached record of a remote's branch position, refreshed by fetch/push. |
| **SNI** | Server Name Indication: the target host name sent in the TLS ClientHello, enabling per-name certificates on one address. |
| **Socket** | An endpoint of a connection: an IP address plus a port; a connection is two sockets (four values). |
| **TTL** | Time to live: how long a DNS answer (or cached response, by analogy) may be kept before re-asking. |
| **Validator** | Data attached to a stored response (ETag or Last-Modified) that lets a cache ask "still current?" cheaply. |


## Appendix C — One-page cheat sheet

```
SHELL        $? last exit status (0 ok) · 127 not found · 126 not executable
             cmd > f 2>&1  both streams to f (order matters) · a | b  pipe
             sort before uniq · sort -n for numbers · quote patterns
PERMISSIONS  r=4 w=2 x=1 per triplet · 640 rw-r----- · 750 rwxr-x---
             directory x = traverse · never 777 · private keys 600
GIT          diff = worktree→index · diff --cached = index→HEAD
             fetch moves origin/* only · pull = fetch + integrate
             shared history → revert · private history → reset/amend
             reflog → hash → git branch rescued <hash>
NETWORK      layers: link / internet / transport / application
             refused = answered, port closed · timeout = silence
             dig = DNS only · getent = the system's answer
             ss -tln (listening) · ss -tan (all states)
TLS          verify: chain to trusted root · name in SANs · in dates
             openssl s_client shows chain + verdict · curl exit 60 = TLS
HTTP         safe: GET HEAD OPTIONS · idempotent: + PUT DELETE · POST neither
             401 who-are-you · 403 known-but-no · 404 absent (or hidden)
             no-cache = revalidate · no-store = never store
             ETag/If-None-Match → 304 (no body) · IDs in JSON: strings
```

## Appendix D — Command reference (by task)


| **Find processes / kill** | `ps aux`, `ps -o pid,ppid,stat,cmd -p <pid>`, `pgrep -a <name>`, `kill -TERM <pid>` then `-KILL` |
| --- | --- |
| **Watch connections** | `ss -tln` listeners · `ss -tan` all TCP · `watch -n 0.5 'ss -tan'` |
| **Inspect addresses/routes** | `ip -brief addr`, `ip route`, `ip route get <ip>` |
| **Interrogate DNS** | `dig <name> <TYPE>`, `dig +trace`, `dig @<server>`, `dig +short`, `getent hosts <name>` |
| **Inspect TLS** | `openssl s_client -connect h:p -servername <name>`, `openssl x509 -in c.pem -noout -subject -issuer -dates -ext subjectAltName` |
| **HTTP by hand** | `curl -v`, `curl -i`, `curl -s -o /dev/null -w '%{time_namelookup} %{time_connect} %{time_appconnect} %{time_starttransfer} %{time_total}'`, `curl --resolve name:port:ip`, `nc host port` |
| **Cookies** | `curl -c jar` (store), `curl -b jar` (send), explicit `-H 'Cookie: n=v'` |
| **Conditional requests** | `curl -H 'If-None-Match: "<etag>"'`, `curl -H 'If-Modified-Since: <date>'` |
| **JSON** | `jq .` validate+print · `jq -r` raw strings · `jq -e` exit-status validation · `jq 'has("k")'` presence |
| **Files & integrity** | `find <dir> -type f -name '*.log' -mtime -7`, `sha256sum -c file.sha256`, `tar czf a.tgz dir/`, `tar tzf a.tgz` |
| **Git rescue** | `git reflog`, `git branch rescued <hash>`, `git revert <c>`, `git revert -m 1 <merge>`, `git merge --abort`, `git bisect start/run` |


## Appendix E — Troubleshooting guide (symptom → first move)


| `command not found` (127) | Check spelling, then `command -v`, then `echo $PATH`. A script that works interactively but not from cron: the startup file was not read (Session 4). |
| --- | --- |
| `Permission denied` running a script | Missing execute bit (`chmod +x`) or a too-open private key being refused by SSH (needs 600). Distinguish by **which** tool is complaining. |
| `Permission denied (publickey)` | `ssh -v`: which keys were offered? Then: is the `.pub` in the server's `authorized_keys`? Server-side `.ssh` 700 / `authorized_keys` 600? (Session 5.) |
| Push rejected, non-fast-forward | Someone's graph moved. Fetch, draw, integrate, push. Never force a shared branch. (Session 10.) |
| "Git lost my commit" | It did not. `git reflog`, find the hash, pin a branch. Works for ~90 days, on the machine where it happened. (Session 9.) |
| `Could not resolve host` | Name layer: typo → `getent` vs `dig` split → `/etc/hosts` override → resolver health. No packet was sent; do not debug the network. (Sessions 16/18.) |
| `Connection refused` | Host answered; port closed **there**. `ss -tln` on the server: is it listening, on which address and family? Wrong port and wrong bind are the usual pair. (Session 18.) |
| `Connection timed out` | Silence: filtering that drops, or a broken path. Compare a control connection to a known-open port on the same host. (Session 18.) |
| TLS error, exit 60 | Read the sentence: it names the failed check (chain / name / dates). Inspect with `s_client`; check the client clock for date failures. `-k` is a diagnostic, never the fix. (Session 17.) |
| Works in curl, fails in browser | CORS until proven otherwise: read the browser's console message, then the response's `Access-Control-Allow-*` headers. (Session 20.) |
| Stale content after a deploy | Which cache, which header? Check `Cache-Control`, the TTL arithmetic, and whether the response was ever revalidated. Browsers, proxies and DNS caches expire on their own clocks. (Sessions 16/21.) |
| Numbers changed in transit (…993 → …992) | A float64 hop: find every decoder on the path. IDs travel as strings. (Session 23.) |


## Appendix F — What to review if you are stuck (remediation map)


| **Quiz 1 / Week 1 milestone weak** | Sessions 1–6, in order; redo L1 (permissions worksheet) and L5 (env-check) before re-sitting. |
| --- | --- |
| **Quiz 2 / repository check weak** | Sessions 7–10 for model and remotes; Session 11–12 for workflow. Redo the L7 merge circuit and the L10 divergence before re-sitting. |
| **Quiz 3 / diagnosis check weak** | Session 13's journey map first, then the specific weak layer's session (14 addressing, 15 transport, 16 names, 17 TLS), then Session 18's circuit with fresh seeds. |
| **Quiz 4 / HTTP check weak** | Session 19 (contracts and codes) and 21 (caching predictions) are the highest-yield re-reads; then 20 (headers/cookies/CORS), 22, 23 as the questions indicate. |
| **Project Part A below standard** | Chapter 12's audit, item by item; Sessions 10–11 for the workflow evidence (PR descriptions, review threads). |
| **Project Part B below standard** | The source sessions of the weak document: pipelines → 3; playbook → 9; runbook → 18; DNS → 16; TLS → 17. Rewrite symptom-first; re-run the spot-check yourself. |
| **Project Part C below standard** | Session 24's per-layer evidence list; Sessions 13 (timings), 17 (TLS), 19–21 (HTTP/caching) and 23 (body analysis) supply the techniques per section. |
| **Exam theory weak** | Map each lost mark to its session (the exam paper names them); re-read that chapter's theory and keybox, then re-attempt the matching quiz questions. |
| **Exam practical weak** | The station's home lab, redone on fresh material: shell → L2/L3; Git → L8; diagnosis → L18; HTTP → L20/L22 drills. The practical re-sit uses new seeds. |

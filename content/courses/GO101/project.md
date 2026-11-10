## Project Specification — taskman: Task Manager CLI + Link Shortener

The Semester 1 running project, assessed at 35% of the GO101 course mark. Build it across Sessions 13–21 in the layout Session 19 fixes; bring it to the quality standard of Session 23. This specification is the contract: acceptance criteria are testable statements, and the reference implementation (built and verified during this pack's production) satisfies every one of them.

### Brief

One program, module `taskman`, providing a personal task manager and a link shortener in a single command-line tool, persisting both to one plain-text file selected by a `-file` flag (default `taskman.txt`).

Commands: `add <title...>`, `list [status]`, `done <id>`, `rename <id> <title...>`, `remove <id>`, `shorten <url>`, `resolve <code>`, `stats <code>`.

### Functional requirements

1. **Packages (≥3):** `model` (domain types and behaviour only), `store` (task collection + task persistence), `shorten` (link collection, code scheme, link persistence), and a thin `main` (flags, load/save orchestration, dispatch, printing). Dependencies point at `model` only.
2. **Tasks:** integer IDs, a title (may contain spaces), a status from the `Status` enum (pending/active/done). `add` joins its arguments into the title. `list` shows all tasks as `#<id> [<status>] <title>`, or only those of the named status when one is given; an unknown status name is an error.
3. **IDs are monotonic:** allocated from a counter, never reused after deletion, and restored correctly on load (after loading, the counter is ahead of every loaded ID).
4. **Links:** `shorten` mints codes deterministically — a counter encoded in base 62 over `0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ`, so the first codes are 1, 2, 3, 4, 5, then up to 9, a, b, and so on. Shortening an already-known URL returns its existing code. `resolve` prints the URL and increments its visit count. `stats` prints `<code> -> <url> (visits: <n>)` without incrementing.
5. **Persistence:** one record per line, tab-separated, kind first: `task\t<id>\t<status-number>\t<title>` and `link\t<code>\t<visits>\t<url>`. Status is stored as its enum number. Files are written deterministically (tasks in ID order, links in counter order — never by ranging a map). A missing file means an empty store, not an error.
6. **Counter restoration for links:** decoding a link raises the counter past that link's code value, so the first code minted after a restart never collides with a restored code.
7. **Interface discipline:** flags before the command; command handlers return errors; `main` prints errors to stderr prefixed `taskman:` and exits 1 for a failed command, 2 for a malformed invocation (no command / unknown command), 0 otherwise. Read-only commands (`list`, `stats`) never write the file; mutating commands save after the operation succeeds. `resolve` is a mutation (it counts a visit) and saves.

### Acceptance criteria (all must hold on the submitted build)

1. Fresh file: `add write report`, `add deploy service`, `add review PRs`, then `list` shows exactly `#1 [pending] write report`, `#2 [pending] deploy service`, `#3 [pending] review PRs`.
2. `done 1` prints `done #1: write report`; `rename 3 review the PRs` prints `renamed #3: review the PRs`; `list pending` then shows tasks 2 and 3 only.
3. `remove 2` prints `removed #2`; a following `list` shows tasks 1 (done) and 3; the data file contains exactly the lines `task\t1\t2\twrite report` and `task\t3\t0\treview the PRs`.
4. `done 99` writes `taskman: no task #99` to stderr and exits 1; the data file is unchanged.
5. On a fresh file, shortening five distinct URLs yields codes `1`, `2`, `3`, `4`, `5` in that order (matching the hand-trace of Session 21); shortening the first URL again yields `1`.
6. `resolve 1` twice, then `stats 1` prints `1 -> <first-url> (visits: 2)`. `resolve 9` errors to stderr and exits 1.
7. Restart safety: after the state of criterion 6 exists, a new process shortening a new URL mints code `6`. The links section of the file lists codes in counter order with visits intact.
8. ID integrity: add three tasks, remove the third, add a fourth — its ID is 4.
9. Quality gates: `gofmt -l .` prints nothing; `go vet ./...` prints nothing; `go doc` shows a package comment and a doc comment on every exported name in `model`, `store` and `shorten`; a README documents build, every command, and the file format including the counter rule.
10. A malformed data line (bad kind, wrong field count, non-numeric ID) produces a load error naming the file — never a panic, never silent acceptance.

### Rubric (100 marks)

- **Correctness against acceptance criteria (40):** 4 marks per criterion, all-or-nothing per criterion except criteria 1 and 5 (2 + 2 split across their halves).
- **Package design (20):** boundaries respected (8); dependency direction (4); thin main (4); names and exported surface minimal and deliberate (4).
- **Idiomatic Go (15):** receiver choices consistent (5); error handling at boundaries with context (5); deterministic output everywhere (5).
- **Persistence integrity (15):** round-trip exactness (5); counter restoration for tasks and links (5); malformed-input behaviour (5).
- **Documentation and gates (10):** doc comments as contracts (4); README literal-follow test (3); gate transcripts clean (3).

### Reference solution outline

The reference build is 470 lines across four files: `model/model.go` (59) — `Status` + `Describe`/`ParseStatus`, `Task` + `MarkDone`, `Link`; `store/store.go` (83) — slice-backed store (Add/Find/All/Remove), `Encode`/`DecodeTask`; `shorten/shorten.go` (117) — `Encode`/`Decode` base-62 pair, map-backed `Shortener` storing `*model.Link`, deduplication by URL scan, counter-raising `DecodeLink`, counter-ordered `Encode`; `main.go` (211) — `load`/`save`, `parseID`, eight handlers, the command table, exit-code policy. Sessions 19–21 reproduce this architecture step by step; your submission need not match its text, only its contract — the criteria above are behavioural, and any implementation satisfying them with a defensible design earns the marks.

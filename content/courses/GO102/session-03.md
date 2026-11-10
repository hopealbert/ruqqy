## Chapter 3 — Pipes, redirection and text processing

### Objectives and time budget

**Session 3 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature labs L2, L3, L4.**

By the end of this session you can:

- explain the three standard streams and redirect each of them independently (`>`, `>>`, `2>`, `2>&1`), and state what a pipe actually connects;
- compose multi-stage pipelines from `grep`, `sort`, `uniq`, `cut`, `tr`, `wc`, `head` and `tail` to answer questions about real text;
- use working-level regular expressions with `grep -E`: character classes, anchors, quantifiers, alternation;
- use `sed` for stream edits and `awk` for field-based extraction and aggregation (sum, count, average);
- analyse a real server log — status counts, slowest requests, unique clients, error windows — with one-liners you can reconstruct from principles.

**Deliverable:** `pipelines.sh` — six working one-liners, each preceded by a comment stating the question it answers.

### Theory

#### Standard streams: every program has three doors

Every process starts with three open streams:


| **Stream** | **FD** | **Default** |
| --- | --- | --- |
| stdin | 0 | your keyboard — or a file, or another program's output |
| stdout | 1 | your terminal — where results go |
| stderr | 2 | your terminal — where errors and diagnostics go |


stdout and stderr both land on your screen by default, which hides the fact that they are separate channels. Redirection separates them:

```sh
grep ERROR app.log > errors.txt      # stdout to a file (truncate)
grep ERROR app.log >> errors.txt     # stdout to a file (append)
grep ERROR app.log 2> /dev/null      # errors discarded, results on screen
grep ERROR app.log > out.txt 2>&1    # both channels into out.txt
```

Order matters in `2>&1`: it means "send stderr wherever stdout is going **right now**", so `cmd > out.txt 2>&1` merges both into the file, while `cmd 2>&1 > out.txt` sends stderr to your old stdout (the terminal) and stdout to the file. You will use this weekly, because a failing command in a pipeline otherwise hides its own error message.

A **pipe** (`|`) connects one program's stdout to the next program's stdin. Nothing is written to disk; the programs run simultaneously, and the data flows through a kernel buffer. The Unix philosophy in one line: **programs that do one thing well, composed by pipes, beat one program that does everything badly.** A backend developer lives inside this philosophy — logs, JSON (Session 23's `jq` is designed for pipelines), metrics and build output are all text streams waiting to be composed.

#### The toolkit


| `grep` | Select lines matching a pattern. `-E` extended regex, `-c` count, `-v` invert, `-i` ignore case, `-n` line numbers. |
| --- | --- |
| `sort` | Order lines. `-n` numeric, `-r` reverse, `-k` by field, `-u` unique. |
| `uniq` | Collapse **adjacent** duplicate lines; `-c` counts. (Adjacent is why `sort` almost always comes first.) |
| `cut` | Extract fields (`-d` delimiter, `-f` fields) or character ranges. |
| `tr` | Translate or delete characters: `tr a-z A-Z`, `tr -d '\r'` (removes Windows line endings). |
| `wc` | Count lines (`-l`), words, bytes. The natural end of a counting pipeline. |
| `head` / `tail` | First / last lines. `tail -f` follows a growing file — your first log-watching tool. |
| `sed` | Stream editor: `sed 's/old/new/g'` substitution, `-n '5,10p'` print a range, `/pattern/d` delete matching lines. |
| `awk` | A small field-processing language: `pattern { action }` per line, fields as `$1`, `$2`, …, `NR` (line number), `NF` (field count). The aggregation tool. |


#### Regular expressions at working level

A regular expression is a pattern language for text. With `grep -E` you get the extended dialect:


| **Syntax** | **Meaning** | **Example match** |
| --- | --- | --- |
| `.` | any single character | `a.c` matches `abc`, `a/c` |
| `[0-9]`, `[abc]` | one character from the set | `[0-9]` matches one digit |
| `^` / `$` | start / end of line anchors | `^ERROR` matches lines **starting** with ERROR |
| `*`, `+`, `?` | zero-or-more, one-or-more, optional — of the preceding element | `ab+c` matches `abc`, `abbc`, not `ac` |
| `{n,m}` | between n and m repetitions | `[0-9]{3}` matches exactly three digits |
| `\|` | alternation (with `-E`) | `ERROR\|WARN` matches either |
| `( )` | grouping | `(GET\|POST)` matches GET or POST |
| `` | escape: make the next character literal | `\.` matches a real dot |


Two disciplines save hours. First, **quote the pattern** (`grep -E 'a|b' file`) so the shell does not interpret `|`, `*` or `$` before `grep` sees them. Second, anchor aggressively: an unanchored pattern matches anywhere in the line, which is usually more than you meant.

#### The shape of every log analysis

Almost every pipeline in this chapter follows one recipe: **select** the lines that matter (`grep`, `awk`), **project** the field you care about (`awk '{print $9}'`, `cut`), **aggregate** (`sort | uniq -c`, or an `awk` accumulator), **order and limit** (`sort -rn | head`). Learn the recipe and the tools become interchangeable parts.

### Worked examples

All examples run against the pack's supplied `access.log`: 2,000 requests to a small API, in combined-log-like format with an extra final field — the response time in milliseconds. The first lines:

```sh
$ head -3 access.log
10.0.7.13 - - [09/Nov/2026:00:01:07 +0000] "GET /api/tasks/42 HTTP/1.1" 500 217 31
10.0.14.24 - - [09/Nov/2026:00:02:14 +0000] "GET /static/app.css HTTP/1.1" 301 254 60
10.0.21.5 - - [09/Nov/2026:00:03:21 +0000] "POST /health HTTP/1.1" 401 291 89
```

Field map (whitespace-separated): `$1` client IP, `$6` method (with a leading quote), `$7` path, `$9` status, `$10` bytes, `$11` response time in ms. Verify the map against the lines above before trusting any result below — that verification habit **is** the lesson.

#### Worked example 3.1 — How many requests per status code?

```sh
$ awk '{print $9}' access.log | sort | uniq -c | sort -rn
   1600 200
    100 500
    100 404
    100 401
    100 301
```

Stage by stage: `awk` projects field 9; `sort` groups identical values adjacently (without it, `uniq` sees a stream of alternating values and counts nothing useful); `uniq -c` collapses runs into counts; `sort -rn` orders numerically, largest first. Sanity check, always: 1600 + 100 + 100 + 100 + 100 = 2,000 — the whole file is accounted for. A pipeline whose totals do not reconcile is a wrong pipeline, however plausible its output looks.

#### Worked example 3.2 — Busiest paths, unique clients, the error count

```sh
$ awk '{print $7}' access.log | sort | uniq -c | sort -rn | head -5
    200 /static/logo.png
    200 /static/app.css
    200 /index.html
    200 /health
    200 /api/tasks/7

$ awk '{print $1}' access.log | sort -u | wc -l
120

$ awk '$9 == 500' access.log | wc -l
100
$ awk '$9 >= 400' access.log | head -3
10.0.7.15 - - [09/Nov/2026:00:01:07 +0000] "GET /api/tasks/42 HTTP/1.1" 500 217 31
10.0.21.41 - - [09/Nov/2026:00:03:21 +0000] "POST /health HTTP/1.1" 401 291 89
10.0.20.12 - - [09/Nov/2026:00:20:20 +0000] "GET / HTTP/1.1" 404 920 582
```

Note the shift from pipelines to `awk` conditions: when the question involves a **comparison** ("status equals 500", "status at least 400"), a single `awk` with a pattern is clearer than `grep` guesswork. `sort -u` deduplicates; `wc -l` counts what survives: 120 distinct client IPs.

#### Worked example 3.3 — The five slowest requests, and the average

```sh
$ sort -k11 -rn access.log | head -5
10.0.20.12 - - [12/Nov/2026:08:20:20 +0000] "GET / HTTP/1.1" 404 4760 5940
10.0.13.25 - - [12/Nov/2026:06:43:01 +0000] "POST /health HTTP/1.1" 401 1171 5843
10.0.6.8 - - [12/Nov/2026:05:06:42 +0000] "GET /api/tasks/7 HTTP/1.1" 200 2382 5746
10.0.23.21 - - [12/Nov/2026:03:29:23 +0000] "DELETE /static/logo.png HTTP/1.1" 200 3593 5649
10.0.16.4 - - [12/Nov/2026:01:52:04 +0000] "GET /static/app.css HTTP/1.1" 200 4804 5552

$ awk '$11 > 1000' access.log | wc -l
20

$ awk '{s += $11} END {printf "requests=%d avg_ms=%.1f\n", NR, s/NR}' access.log
requests=2000 avg_ms=497.4
```

`sort -k11 -rn` sorts numerically on field 11 — without `-n`, sort compares text, and "5940" would rank below "900". The `awk` one-liner shows the full aggregation pattern: accumulate per line (`s += $11`), report in the `END` block using `NR` (number of records). Twenty requests — 1% — took over a second while the average is 497 ms: the average alone would have hidden them. Report both, in logs and in life.

#### Worked example 3.4 — A regex with intent

```sh
$ grep -cE '"(POST|DELETE) ' access.log      # writes and deletes only
$ grep -E ' 5[0-9][0-9] ' access.log | wc -l # any 5xx status
100
```

The second pattern anchors on the spaces around the status field: ` 5[0-9][0-9] ` matches " 500 " but not a 500 appearing inside a byte count or an IP address. The first shows grouping and alternation — and note the pattern is anchored to the request line's method position by including the opening quote. Unanchored patterns are the leading cause of "grep found too much".

### Guided lab

+ **Rebuild the recipe.** Reproduce every result in Worked examples 3.1–3.3 from scratch, without looking, then compare. Any mismatch: reconcile totals before proceeding.
  

> ***Guided lab.***
>
> Status counts sum to 2,000; unique IPs 120; five slowest all above 5,500 ms; average 497.4 ms.


+ **The error window (L2).** Find all requests with status 500 between 00:00 and 01:00 on 12 Nov. (The timestamp is field 4: `[12/Nov/2026:00:…`. A `grep` for the literal hour prefix, combined with an `awk` status filter, is one honest route.) Count them; then list the distinct paths they hit.

+ **Regex ladder (L3).** Against `access.log`, write patterns that match: (a) all `DELETE` requests; (b) requests for paths under `/api/`; (c) lines where the byte count has exactly four digits; (d) requests from IPs in `10.0.7.x`; (e) any line whose status is 4xx. Check each count for plausibility before moving on.

+ **One awk aggregation (L4, stretch-tagged in the outline but attempted by all).** Total bytes served per status class (2xx, 3xx, 4xx, 5xx). Hint: the class is `int($9/100)`; accumulate into an array indexed by it and print in `END`.

+ *Write `pipelines.sh`.* A shell script (Session 6 will formalise scripts; today, a text file of commands with a `#!/bin/sh`-free simple structure is fine — actually use `#!/usr/bin/env bash` and `chmod +x` from Session 2) containing six one-liners, each with a `#` comment above stating its question. It must include: status counts, slowest five, unique-IP count, a 5xx filter, an average, and one pipeline of your own invention that answers a question **you** chose.


> ***Guided lab.***
>
> Running `./pipelines.sh` reproduces every number in this chapter exactly. If one differs, your field map is wrong for that question — recheck the log format, not the arithmetic.


### Practice exercises

+ **(core)** How many bytes in total did the server send for successful (200) responses? One pipeline or one `awk`; reconcile against the sum over all statuses.
+ **(core)** Which single client IP made the most requests, and how many? Then: which IP made the most **failed** (4xx/5xx) requests? (The two answers differ.)
+ **(core)** Requests per day, from the timestamps in field 4. Your pipeline must extract the date portion cleanly — note the leading `[` and the `:` separators.
+ **(core)** Rewrite Worked example 3.1 using `cut` and `tr` instead of `awk` for the projection stage. Which version is more robust if the log gains a field, and why?
+ **(stretch)** `sed` round: print only lines 990–1,010 of the log; then produce a copy of the log with every occurrence of `/api/tasks/` replaced by `/api/items/`, without modifying the original. Verify the original is untouched (`sha256sum` — Session 5 formalises this, `wc -l` suffices today).
+ **(stretch)** The mean response time is 497.4 ms, but 1% of requests exceed 1 s. Using sort and arithmetic only, find the **median** response time. Why do operators prefer percentiles to averages for latency?

### Common errors and pitfalls

- *`uniq` without `sort`.* `uniq` only collapses **adjacent** duplicates. An unsorted stream of 200, 404, 200 counts as three runs. If a count looks absurdly fragmented, this is why.
- **Lexical sorting of numbers.** Plain `sort` puts `100` before `99` before `9` (character order). Any numeric ordering needs `sort -n`; ordering by a field needs `-k` **and** usually `-n`.
- **Unquoted patterns.** `grep 5* access.log` lets the shell expand `5*` into filenames starting with 5 before `grep` runs. Quote every pattern: `grep '5.*' access.log`.
- **Losing stderr in a pipeline.** `cmd | head` shows stdout only; if `cmd` fails, its message may scroll past or vanish depending on the setup. When debugging, run the first stage alone, or redirect deliberately: `cmd 2>err.txt | …`.
- **Assuming field numbers.** Log formats differ between servers and versions. Before any analysis, print a few lines and count fields with `awk '{print NF}'` and by eye. Five minutes of verification beats an afternoon of confident nonsense.
- *`grep -c` vs `grep | wc -l`.* They agree — until a pattern matches binary content or the file lacks a trailing newline. Prefer `-c` for counts of matching **lines**; know that `wc -l` counts newline characters, which is one less if the last line is unterminated.

### Session summary

Text streams are the universal interface: three standard streams per process, redirection to aim them, pipes to chain them. The working recipe — select, project, aggregate, order — answers nearly every operational question you will ask of a log. Regular expressions give the selection precision, provided they are quoted and anchored. `awk` is the escalation path when a question needs comparisons or accumulation.


> ***Key points.***
>
> 
> - stdin 0, stdout 1, stderr 2. `>` truncates, `>>` appends, `2>` redirects errors, `2>&1` merges — in that order.
> - `sort` before `uniq`; `-n` for numbers; quote every regex.
> - `awk`: pattern `{ action }`, fields `$1…$NF`, accumulate then report in `END`.
> - Reconcile your totals. A pipeline that does not account for all 2,000 lines is wrong, even when its output looks right.
> 


### Recommended videos

- **Linux Command Line: Pipes, Redirection, Quoting, grep, sed And awk** — GraphL (≈12 min). https://www.youtube.com/watch?v=eFHBDtkYocA — Watch the pipeline sections: each stage's output becoming the next stage's input is exactly the composition model of this chapter.

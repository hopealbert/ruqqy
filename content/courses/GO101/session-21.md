## Chapter 21 — Building the CLI II: the link-shortener module

**Objectives.** Complete the project: base-62 codes from a deterministic counter, deduplication, visit counting, and the counter-restoration rule that makes restarts safe. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Codes from a counter, encoded in base 62

A short code is just a number wearing a denser alphabet. The counter runs 1, 2, 3, …; `Encode` renders it in base 62 over the digit set `0-9a-zA-Z` (62 symbols: ten digits, twenty-six lowercase, twenty-six uppercase). So the sequence reads 1, 2, …, 9, a, b, …, z, A, …, Z, 10, 11, … — one character covers 62 links, two cover 3,844. Deterministic means **testable**: the project's acceptance criteria hand-trace the first five codes, and so will you, before running anything. (Production shorteners debate random versus sequential codes for enumeration-resistance; this project's spec chooses deterministic for reproducibility — a scoping decision to state, not a pattern to copy blindly into a public service.)

`Encode` is repeated division: the least significant digit is `n % 62`, prepend, divide, repeat. `Decode` is its inverse: fold left, `n = n*62 + digit`. The pair must round-trip **exactly**, for every value the counter can reach — Exercise 21.2 proves 1..1000 mechanically, which is how inverse functions earn trust.

#### Deduplication: same URL, same code

Shortening a URL that already has a code returns the existing code — otherwise one destination collects many codes and stats fragment. Two implementations, both seen in this course: a linear scan over the stored links comparing URLs (the reference build's choice — simplest correct thing at CLI scale), or a reverse index `map[URL]code` (Session 12's pattern — O(1), more state to keep consistent, and one more thing persistence must rebuild). Choose per scale and **say** which you chose; both are correct, and the trade-off discussion is the professional content.

#### Visits, and the counter rule

`Resolve` does double duty: look up **and** increment visits — which is why Session 20 classified it as a mutation that saves. `Stats` is a pure read of the same record.

The counter rule is this session's load-bearing detail: **when links load from disk, the counter must resume ahead of every restored code.** Load links 1..5, restart, shorten something new with a counter reset to 0 and you mint code `1` again — overwriting or colliding with the restored link. The reference `DecodeLink` enforces the rule at the only place it can be enforced: every decoded code raises the counter to at least its own value. Acceptance criteria test exactly this (restart, shorten, expect the next integer).

### Worked examples

#### Example 21.1 — Encode/Decode, hand-traced then verified

```go
const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode converts a counter value to its base-62 code.
func Encode(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{digits[n%62]}, out...)
		n /= 62
	}
	return string(out)
}

// Decode converts a base-62 code back to its counter value,
// or returns -1 when the code contains a foreign character.
func Decode(code string) int {
	n := 0
	for i := 0; i < len(code); i++ {
		d := strings.IndexByte(digits, code[i])
		if d < 0 {
			return -1
		}
		n = n*62 + d
	}
	return n
}
```

Hand-trace before running (the lab makes you): 61 → `Z` (index 61 in the digit string); 62 → `10` (62 = 1×62 + 0); 63 → `11`; 3844 = 62² → `100`. The verified drill program prints exactly `1 -> "1"`, `10 -> "a"`, `61 -> "Z"`, `62 -> "10"`, `3844 -> "100"`, and the round-trip check `Decode(Encode(n)) == n` holds for all of 1..1000.

#### Example 21.2 — The shortener session, live

```text
$ taskman -file links.txt shorten https://go.dev
code: 1
$ taskman -file links.txt shorten https://pkg.go.dev
code: 2
$ taskman -file links.txt shorten https://example.com
code: 3
$ taskman -file links.txt shorten https://go.dev/blog
code: 4
$ taskman -file links.txt shorten https://go.dev/doc
code: 5
$ taskman -file links.txt shorten https://go.dev
code: 1                        (deduplicated: same URL, same code)
$ taskman -file links.txt resolve 1
https://go.dev
$ taskman -file links.txt resolve 1
https://go.dev
$ taskman -file links.txt stats 1
1 -> https://go.dev (visits: 2)
$ taskman -file links.txt resolve 9
taskman: no link with code "9"   (stderr; exit code 1)
```

— and after a restart (a new process, same file):

```text
$ taskman -file links.txt shorten https://go.dev/tour
code: 6                        (the counter rule: 6, not 1)
```

The resulting file, tabs as `\t`:

```text
link\t1\t2\thttps://go.dev
link\t2\t0\thttps://pkg.go.dev
link\t3\t0\thttps://example.com
link\t4\t0\thttps://go.dev/blog
link\t5\t0\thttps://go.dev/doc
link\t6\t0\thttps://go.dev/tour
```

Visits persisted (`1` has 2), order is by counter (the store's `Encode` iterates counter values upward rather than ranging the map — Session 12's determinism rule applied to files), and code 6 proves restoration worked.

### Guided lab

1. Hand-trace first: predict `Encode` for 9, 10, 35, 36, 61, 62, 63 on paper; then run the drill and reconcile. 

> ***Guided lab.***
>
> Expected: paper and program agree; 35 → `z`, 36 → `A` is the boundary most people miss.


2. Assemble the shortener into the CLI (handlers from Session 20's pattern) and replay Example 21.2 verbatim against a fresh file. 

> ***Guided lab.***
>
> Expected: codes 1–5 in order; the duplicate returns 1; stats shows visits 2; post-restart shorten mints 6; the file matches the six-line listing.


3. Sabotage the counter rule: comment out the counter-raising lines in `DecodeLink`, restart, shorten, and observe the collision. Restore the lines and write one sentence on why decode-time is the only safe place for the rule. 

> ***Guided lab.***
>
> Expected: with the rule removed, the new link reuses code 1 and the restored link's data is clobbered or shadowed — data loss from a two-line omission.


### Practice exercises

- **Exercise 21.1 (core).** Standalone `Encode` drill at the boundaries (1, 9, 10, 35, 36, 61, 62, 63, 3844) — hand-trace in comments first, program second.
- **Exercise 21.2 (core).** `Decode` plus a mechanical round-trip proof for 1..1000.
- **Exercise 21.3 (core).** A minimal in-memory shortener with deduplication (either implementation — state which and why in a comment).
- **Exercise 21.4 (stretch).** Most-visited link over a `map[string]Link`: a linear scan keeping the maximum; note in a comment why the answer is stable despite random map order (unique maximum).

Solutions are in the appendix (Appendix A, Chapter 21).

### Common errors and pitfalls

- **Alphabet order drift.** `0-9a-zA-Z` versus `0-9A-Za-z` produce different codes for the same counter (10 is `a` in one, `A` in the other). The digit string is part of the spec; once data exists, changing it reassigns every code. Treat it as frozen.
- **The restarted counter.** The session's central bug class; it applies to task IDs identically (Session 20). Rule: counters are restored from data, never restarted from zero.
- *Counting visits in `Stats`.* A read that mutates corrupts its own metric. Only `Resolve` counts.
- **Ranging the map to write the file.** File line order churns between saves, diffs become noise, and "the first five lines" acceptance checks flake. Emit in counter order.

### Session summary

The project is complete: deterministic base-62 codes from a counter that survives restarts, deduplication on shorten, visit counting confined to resolve, and a stable, inspectable file format. Block 1's milestone is met when every acceptance run in the Project section passes on your build.


> ***Key points.***
>
> 
> - Code = counter in base 62 over `0-9a-zA-Z`. Hand-traceable, therefore testable.
> - `Decode(Encode(n)) == n` — prove it mechanically, don't believe it.
> - Counter rule: loading raises the counter past every restored code.
> - Deterministic file output: iterate counters, never range the map.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the maps chapter (2:37:16) is the storage half of this session; the functions chapter (1:58:37) covers the handler shapes.
- **Go Modules, Versions and Workspaces, End to End** — Ghaznix — https://www.youtube.com/watch?v=24iRLLn5ico — rewatch before the checkpoint: next week is quality gates and review, and your module should now look like its examples.

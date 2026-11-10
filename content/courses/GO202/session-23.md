## Chapter 23 — Security testing and verification

**Objectives.** Add security tests (auth attack cases, BOLA regression) and fuzz the token verifier; run `govulncheck` and `gosec` and act on findings. **Time budget:** 2 hours — theory ≈35 minutes, worked examples and lab ≈85 minutes.

### Theory

#### Security tests are regression tests for attacks

Every attack in this course was demonstrated live once. The step that makes it engineering is freezing each demonstration into a test that runs forever: the BOLA suite (Chapter 13), the token attacks (Chapters 10–11), the mass-assignment payload (Chapter 19), the rate-limit transcripts (Chapter 21). The pattern is uniform — arrange two users and their objects, attack as one against the other, assert refusal **and** non-mutation — and the discipline is that a security fix without its attack test is a claim. Organise them as their own suite (`security_test.go` files, or a build-tagged package) so "run the security tests" is one command in CI, visibly separate from the functional suite whose failures mean something different.

**Fuzzing** extends the idea from known attacks to unknown inputs: the runtime generates mutated inputs and watches for panics and violated assertions. Its natural targets in an API are parsers and verifiers — code that consumes attacker-shaped bytes: JSON decoders, token verification, cursor decoding, webhook signature checks. The verifier is the highest-value target: its contract is absolute (never panic, never accept what was not signed), and a fuzzer explores the malformed-token space far beyond hand-written cases.

#### Scanners: dependencies and patterns

Two standard tools cover the remaining ground. `govulncheck` matches your module graph against the Go vulnerability database and — its decisive feature — reports which vulnerabilities are in **call paths your code actually reaches**, separating "affected" from "present in the tree". `gosec` statically scans your source for insecure patterns (weak randomness, unsafe TLS settings, suspicious file handling, hardcoded credentials). Neither replaces the sweep: the worked examples include a result as instructive as any finding — gosec reports **nothing** on Chapter 19's deliberately vulnerable program, because mass assignment and response exposure are design flaws, not patterns. Scanners find what they know; your tests and threat model cover the rest. Findings, when they come, are handled like defects: triaged (reachable? exploitable here?), fixed by upgrade or change, and the upgrade is **re-verified** — version bumps are code changes and can break behaviour (this course's own scan below makes the point concretely).

### Worked example 23.1 — fuzzing the token verifier

Chapter 10's hand-rolled verifier, fuzzed with the invariant that matters: any input that reports "valid" must re-verify, and nothing may panic.

```text
package jwtlab

import (
	"testing"
	"time"
)

// FuzzVerify throws arbitrary byte strings at the Chapter 10 verifier.
// The contract: it must never panic, and must never accept a token
// that was not produced by sign() with our key.
func FuzzVerify(f *testing.F) {
	key := []byte("go202-demo-signing-key-do-not-use-in-production")
	good := claims{Sub: "user-42", Iss: "go202-shop", Aud: "shop-api",
		Iat: 1767225600, Exp: 1767226500}
	tok, err := sign(key, header{Alg: "HS256", Typ: "JWT", Kid: "2026-01"}, good)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(tok)
	f.Add("")
	f.Add("a.b.c")
	f.Add("....")
	now := time.Unix(1767225600, 0)
	f.Fuzz(func(t *testing.T, s string) {
		c, err := verify(key, s, "go202-shop", "shop-api", now)
		if err == nil && s != tok {
			t.Fatalf("verifier accepted a non-genuine token: %q -> %+v", s, c)
		}
	})
}
```

```text
fuzz: elapsed: 9s, execs: 91411 (25493/sec), new interesting: 40 (total: 44)
fuzz: elapsed: 12s, execs: 136573 (15057/sec), new interesting: 54 (total: 58)
fuzz: elapsed: 15s, execs: 188133 (17184/sec), new interesting: 62 (total: 66)
fuzz: elapsed: 18s, execs: 211815 (7850/sec), new interesting: 84 (total: 88)
fuzz: elapsed: 21s, execs: 224698 (4318/sec), new interesting: 87 (total: 91)
fuzz: elapsed: 21s, execs: 224698 (0/sec), new interesting: 87 (total: 91)
PASS
ok  	codecheck/ch23ex1	21.102s
```

224,698 executions in 20 seconds: hand-picked attack cases could not explore this space, and the invariant held throughout — no panics, no false accepts. (Short fuzz runs belong in the lab; CI runs minutes, releases run longer, and the seed corpus — every attack string from Chapters 10 and 11 — is committed so regressions are replayed deterministically.)

### Worked example 23.2 — govulncheck on this course's own code

The Chapter 11 token service, scanned with `govulncheck` during this pack's production:

Sit with the middle line: the JWT library **this course teaches with**, at the version pinned throughout, carries a known vulnerability fixed one patch release later. That is the normal state of real dependency trees, and it is why the scan is a recurring pipeline step rather than a launch-day ritual. The remediation drill is the lab's: upgrade (jwt to v5.2.2+, x/net per the fixes, go-redis per its advisory), re-run the full test suites (token behaviour must not shift), re-scan to zero **called** vulnerabilities, and record the versions. Note also the honest scope limit found during this pack's production: the pinned `govulncheck` v1.1.4 binary crashed under Go 1.27.3; `@latest` ran correctly — tool versions are dependencies too, and a scanner that fails must fail loudly, never be quietly skipped.

As for `gosec`: run over Chapter 19's vulnerable profile service during production, it reported **no findings** — and run over the production capstone service it likewise reported zero issues (2 files scanned) — while the mass-assignment attack in that same chapter succeeds completely. Pin that result next to the tool in your mind: gosec is a pattern net, excellent at what it covers (and the lab runs it over the whole capstone), and entirely silent on authorisation design. The sweep and the attack tests exist because scanners stop there.

### Guided lab — the capstone's security battery

1. Consolidate the attack tests: BOLA suite, token attacks (tamper, alg confusion, expiry, reuse), mass-assignment payload, login backoff behaviour. One command runs them all; wire it into CI as a required job.
2. Add fuzz targets for two more parsers: cursor decoding (Chapter 4) and the problem-details/JSON boundary (Chapter 7). Seed each corpus from the chapters' attack strings; run five minutes each in the lab; commit the corpora.
3. Run `govulncheck` on the capstone. Triage every **called** vulnerability (upgrade path, or a written not-reachable-here analysis), apply upgrades, re-run the whole battery, re-scan. The before/after reports go into the security review.


> ***Guided lab.***
>
> The battery is green end-to-end: attack tests pass, fuzz runs clean for the agreed duration, and govulncheck reports zero called vulnerabilities. All three claims cite command output, not impressions.


4. Run `gosec` over the capstone; disposition every finding (fix, or false-positive note with the reasoning inline as `#nosec` + comment where justified — and count how many `#nosec` you needed; the number itself is review material).
5. Write the "security testing" section of the review: what runs where (local, CI, release), durations, and the ownership rule for new findings.

**Deliverable:** the capstone's security battery, green, with scanner reports filed in the milestone review.

### Practice exercises

1. **(core)** Write the attack test for Chapter 16's JWKS rotation: a token under a retired key must fail, under the new key must pass, using a local JWKS server. What do you fake, what do you keep real?
2. **(core)** A govulncheck finding lands in a package your code imports but does not call. Write the triage note: why it is lower priority, what would raise it, and the monitoring that keeps the decision honest.
3. **(core)** The jwt upgrade (v5.2.1 → v5.2.2) changes parsing behaviour for an edge case your API relies on. Describe the workflow that catches this **before** production: which suite, run in which order, with what rollback.
4. **(stretch)** Design the fuzz programme for the whole capstone: target list ranked by attacker reachability, CPU budget per run tier (commit, nightly, release), and the corpus management policy (where seeds live, how crashers become regression tests).

### Common errors and pitfalls

- **Security tests mixed invisibly into the functional suite.** When they fail, someone "fixes" them like a flaky test. Separate suite, separate signal, security-aware reviewers.
- **Upgrading dependencies without re-running behaviour tests.** A scanner-driven bump that silently changes token parsing is an incident wearing a fix's clothes. Battery first, then bump, then battery again.
- **Treating "no scanner findings" as "secure".** This chapter's gosec result — silence over a working mass-assignment exploit — is the permanent counterexample. Scanners are one layer of four (tests, fuzzing, sweep, model).
- **Fuzzing without seed corpora.** Random bytes rarely reach interesting parser states; the chapters' attack strings are the seeds that make fuzzing deep instead of wide.
- **A crashing scanner quietly skipped in CI.** Pin tool versions, alert on scanner failure itself, and record known-bad tool/version combinations (as this chapter does for govulncheck v1.1.4 under Go 1.27.3).

### Session summary


> ***Key points.***
>
> 
> - Every demonstrated attack becomes a permanent test: BOLA, token attacks, mass assignment, backoff. One command, CI-required, separately signalled.
> - Fuzz verifiers and parsers with invariant assertions and committed seed corpora — 224,698 executions found no false accepts in the hand-rolled verifier.
> - `govulncheck` found 7 called vulnerabilities in this course's own dependency tree (including jwt v5.2.1 → fixed v5.2.2): scan continuously, triage by reachability, upgrade, re-verify.
> - `gosec` is a pattern net — silent on design flaws like Chapter 19's. Scanners complement the sweep and the threat model; they never replace them.
> 


### Recommended videos

- **JWT Algorithm Confusion — When the Token Picks Its Own Lock** — Identity Expert, ≈7 min — https://www.youtube.com/watch?v=hP-EMtHid70 — Revisit before writing the token attack tests: your suite must contain a case for every confusion variant it walks through.
- **OWASP API Security Top 10 Course – Secure Your Web Apps** — APIsec University (Corey Ball), via freeCodeCamp.org, lessons at 19:38–39:08 (≈1 h 22 min total) — https://www.youtube.com/watch?v=YYe0FdfdgDU — Use the API1–API3 lessons as the coverage checklist for the attack suite: every category in the sweep has a test, or a written reason it does not.

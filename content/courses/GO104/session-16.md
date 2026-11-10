## Chapter 16 — Fuzzing II: hunting a real bug and keeping the corpus

**Session length:** about 2 hours (35 minutes theory, 85 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Triage a fuzz-discovered crash: reproduce from the written corpus file, minimise, and find the root cause.
- Convert the failure into a permanent regression: corpus entry plus a named unit test.
- Design a differential property against a slow, obviously correct reference implementation.

### Theory

#### The crash is the beginning, not the end

When the fuzzer finds a violating input, it writes the input to `testdata/fuzz/<Target>/<hash>`, prints the failure, and stops. The file's contents are exact: a header line and the input encoded as a Go value. Running plain `go test` now replays that file as a unit case and fails — deterministically, in milliseconds, forever, until the bug is fixed. That replay is your reproduction, and it is why fuzz-discovered bugs are the most tractable bugs you will ever triage: no environment, no timing, no 'cannot reproduce'.

Triage proceeds in a fixed order. First, reproduce: the ordinary test run fails on the corpus input. Second, minimise further by hand if the input is large — the engine minimises automatically, but a human can often reduce the case to the essential shape that names the bug (here, in Example 16.1, the essential shape is simply **short**: any input under ten bytes). Third, find the root cause — the assumption the code made that the input violates — and fix the cause, never the input: special-casing the discovered string is the one forbidden move, because the fuzzer will simply find its neighbour. Fourth, keep the corpus file and add a named unit test beside it: the corpus entry is the machine's record, the unit test is the humans' explanation, and the pair together are the regression.

#### Differential oracles, and fuzzing's limits

Round-trips are one oracle shape. The other workhorse is the differential property: implement the same contract twice — once fast and clever, once slowly and obviously — and assert the two agree on every fuzzed input. The slow reference is written for clarity, not speed, and disagreement indicts one of them, with the reference presumed innocent until proven guilty. This unlocks fuzzing for code with no natural inverse: filters, classifiers, normalisers.

The limits deserve equal clarity. Fuzzing explores inputs against stated properties; a property you did not state is a bug class you did not hunt. Stateful systems — a store with a history, a protocol mid-handshake — resist the single-input target shape. And fuzzing never documents intended behaviour the way a table does: it complements the suite's specification, it does not replace it.

### Worked examples

#### Example 16.1 — The crash the fuzzer found

A date-prefix extractor that slices before it checks length — a latent bug that every hand-written test missed because every hand-written test used a realistic line. The captured run is the fuzzer finding, minimising, and filing the bug.

File: `slug.go`

```go
package task

import "strings"

// ParseDatePrefix extracts the date from a log line of the form
// "2026-03-01 rest of line". BUG: it slices before checking the length.
func ParseDatePrefix(line string) string {
	date := line[:10]
	if strings.Contains(date, "-") {
		return date
	}
	return ""
}
```

File: `fuzz_test.go`

```go
package task

import "testing"

func FuzzParseDatePrefix(f *testing.F) {
	f.Add("2026-03-01 task created")
	f.Add("2026-12-25 holiday")
	f.Fuzz(func(t *testing.T, s string) {
		_ = ParseDatePrefix(s) // must never panic, whatever the input
	})
}
```

Read the captured output as a triage document. The panic is a slice-bounds error; the failing input is a single character — the engine minimised a realistic seed down to the essential shape, **too short**, doing your second triage step for you. The corpus file's contents are shown: one line of header, one line encoding the string. Note the human failure this exposes: the seed corpus and every imagined test used plausible log lines, because testers write inputs that look like the domain. The fuzzer has no such politeness, which is the whole of its value.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -run '^$' -fuzz FuzzParseDatePrefix -fuzztime=60s .
fuzz: elapsed: 0s, gathering baseline coverage: 0/2 completed
fuzz: elapsed: 0s, gathering baseline coverage: 2/2 completed, now fuzzing with 4 workers
fuzz: elapsed: 0s, execs: 37 (459/sec), new interesting: 0 (total: 2)
--- FAIL: FuzzParseDatePrefix (0.09s)
    --- FAIL: FuzzParseDatePrefix (0.00s)
        testing.go:2078: panic: runtime error: slice bounds out of range [:10] with length 1
            goroutine 70 [running]:
            runtime/debug.Stack()
            	src/runtime/debug/stack.go:26 +0x9b
            testing.tRunner.func1()
            	src/testing/testing.go:2078 +0x1b0
            panic({0x85ba18?, 0x3acde283e1b0?})
            	src/runtime/panic.go:859 +0x125
            codecheck/ex16bug.ParseDatePrefix({0x6695e0?, 0x0?})
            	deliverables/packs-work/GO104/codecheck/ex16bug/slug.go:8 +0xde
            codecheck/ex16bug.FuzzParseDatePrefix.func1(0x0?, {0x6695e0?, 0x0?})
            	deliverables/packs-work/GO104/codecheck/ex16bug/fuzz_test.go:9 +0x3b
            reflect.Value.call({0x829288?, 0x86aa78?, 0x13?}, {0x64b398, 0x4}, {0x3acde281ad50, 0x2, 0x2?})
            	src/reflect/value.go:586 +0xed9
            reflect.Value.Call({0x829288?, 0x86aa78?, 0x55d308?}, {0x3acde281ad50?, 0x8672c8?, 0x687e71?})
            	src/reflect/value.go:369 +0xb9
            testing.(*F).Fuzz.func1.1(0x3acde272cd88?)
            	src/testing/fuzz.go:341 +0x312
            testing.tRunner(0x3acde272cd88, 0x3acde2840900)
            	src/testing/testing.go:2195 +0xea
            created by testing.(*F).Fuzz.func1 in goroutine 7
            	src/testing/fuzz.go:328 +0x678
            
    
    Failing input written to testdata/fuzz/FuzzParseDatePrefix/771e938e4458e983
    To re-run:
    go test -run=FuzzParseDatePrefix/771e938e4458e983
FAIL
exit status 1
FAIL	codecheck/ex16bug	0.091s
[exit 1]
$ find . -path ./testdata -prune -o -type f -name '*.go' -print; ls -R testdata 2>/dev/null; cat testdata/fuzz/FuzzParseDatePrefix/* 2>/dev/null
./slug.go
./fuzz_test.go
testdata:
fuzz

testdata/fuzz:
FuzzParseDatePrefix

testdata/fuzz/FuzzParseDatePrefix:
771e938e4458e983
go test fuzz v1
string("0")
[exit 0]
```

#### Example 16.2 — The fix, the corpus entry, the regression test

The same function with the length checked before the slice, the failing input pinned as a seed, and a named unit test covering the short-input family.

File: `slug.go`

```go
package task

import "strings"

// ParseDatePrefix extracts the date from a log line of the form
// "2026-03-01 rest of line". Fixed: the length is checked before slicing.
func ParseDatePrefix(line string) string {
	if len(line) < 10 {
		return ""
	}
	date := line[:10]
	if strings.Contains(date, "-") {
		return date
	}
	return ""
}
```

File: `fuzz_test.go`

```go
package task

import "testing"

func FuzzParseDatePrefix(f *testing.F) {
	f.Add("2026-03-01 task created")
	f.Add("2026-12-25 holiday")
	f.Add("0") // the fuzz-discovered failing input, pinned as a seed forever
	f.Fuzz(func(t *testing.T, s string) {
		_ = ParseDatePrefix(s)
	})
}

func TestParseDatePrefixShortInputs(t *testing.T) {
	for _, in := range []string{"", "0", "2026-03", "short"} {
		if got := ParseDatePrefix(in); got != "" {
			t.Errorf("ParseDatePrefix(%q) = %q, want empty", in, got)
		}
	}
	if got := ParseDatePrefix("2026-03-01 task created"); got != "2026-03-01" {
		t.Errorf("ParseDatePrefix(valid) = %q, want 2026-03-01", got)
	}
}
```

Three artefacts, each doing a different job. The fix addresses the root cause — the unchecked assumption about length — at the exact line the panic named. The seed (`f.Add("0")`) keeps the discovered input inside the target's own corpus, so any future fuzz run starts from the crime scene. The unit test generalises from the single input to its family — empty, one character, nine characters — because the regression worth pinning is the property (short inputs return empty), not the string. The captured verification runs the suite and a fresh 20-second fuzz session against the fixed code: both clean.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestParseDatePrefixShortInputs
--- PASS: TestParseDatePrefixShortInputs (0.00s)
=== RUN   FuzzParseDatePrefix
=== RUN   FuzzParseDatePrefix/seed#0
=== RUN   FuzzParseDatePrefix/seed#1
=== RUN   FuzzParseDatePrefix/seed#2
--- PASS: FuzzParseDatePrefix (0.00s)
    --- PASS: FuzzParseDatePrefix/seed#0 (0.00s)
    --- PASS: FuzzParseDatePrefix/seed#1 (0.00s)
    --- PASS: FuzzParseDatePrefix/seed#2 (0.00s)
PASS
ok  	codecheck/ex16	0.012s
[exit 0]
$ go test -run '^$' -fuzz FuzzParseDatePrefix -fuzztime=20s .
fuzz: elapsed: 0s, gathering baseline coverage: 0/3 completed
fuzz: elapsed: 0s, gathering baseline coverage: 3/3 completed, now fuzzing with 4 workers
fuzz: elapsed: 3s, execs: 69216 (23016/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 6s, execs: 113959 (14946/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 9s, execs: 181829 (22623/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 12s, execs: 280468 (32886/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 15s, execs: 367850 (29127/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 18s, execs: 463678 (31896/sec), new interesting: 1 (total: 4)
fuzz: elapsed: 20s, execs: 509626 (21919/sec), new interesting: 1 (total: 4)
PASS
ok  	codecheck/ex16	20.179s
[exit 0]
```

### Reading the evidence

Example 16.1's failure block is the fuzzing chapter's core document; read it as the fuzzer's incident report. The header lines narrate the campaign: baseline coverage gathered from your seeds, workers started, and then — within a fraction of a second of exploration — `failing input found`. Speed matters: this bug was not deep; it was **unimagined**, sitting one byte away from the seed corpus, which is the normal shape of fuzz findings. The panic line names the defect class before any stack: `slice bounds out of range [:10] with length 1` — a length assumed, not checked. The stack that follows is deliberately unglamorous: your function, the fuzz driver, the testing framework; read it for the **first frame that is yours**, the same skill as Chapter 1's failure block. Then the two artefacts the report leaves behind, which the chapter's workflow treats as the real output: the corpus file under `testdata/fuzz` whose entire content is `string("0")` — one byte, the minimal criminal — and the fuzzer's own suggestion of the command that replays it. Note what the fuzzer did **not** do: minimise beyond its first find, explain the code's intent, or judge whether the panic 'matters'. It found, it filed, it stopped. Triage, root cause, fix and the regression pin are human work — the division of labour the whole of Week 3 assumes.

### Guided lab

1. Fuzz the provided parser variant carrying the latent edge-case bug (length/unicode boundary). Let the engine find and file the failing input.
2. Reproduce with plain `go test`. Confirm the corpus file is the reproduction.
3. Minimise by hand if the filed input is larger than the essential shape; record the smallest input that still crashes.
4. Write the bug write-up in your project notes **before** fixing: failing input, the assumption it violates, the root cause in one sentence.
5. Fix the cause. Add the corpus entry (the engine already filed it — verify it is committed) and a named unit test for the input family. Run the full suite and a fresh 60-second fuzz session.
6. Revert the fix temporarily and confirm the regression test fails; restore the fix. This is the project's acceptance test, rehearsed.
7. Take the filed corpus entry from your Session 15/16 work and write the human unit test for its input family, naming the family (not the bytes) in the test's name.
8. Demonstrate the regression pin: revert your fix in a scratch copy, watch the pinned test fail, restore. File the failing line — it is the project's proof the pin works.


> ***Guided lab.***
>
> Checkpoint: the write-up names a root cause, not an input; the fix is at the cause; reverting it makes a test fail — demonstrated, not claimed.


### Practice exercises

- **(core)** Build a differential fuzz target: your project's fastest filter against a slow, obviously correct reference implementation written in the test file. Run 60 seconds and report agreement or the smallest disagreeing input.
- **(core)** Take the fixed function from Example 16.2 and hunt its **next** bug class: state a property it must hold that the current target does not assert (consider inputs of exactly ten bytes, or dates with no dashes), extend the target, and run it.
- **(stretch)** Write a fuzz target for the task-title validator with a property of your own design (the outline's L32). Document the property's derivation from the specification and one class of bug it cannot find.
- **(core)** The fuzzer files a crash whose input is 4 KB of binary data. Walk the triage: what you extract before minimisation, why the **filed** input — not a hand-shortened one — goes into the corpus first, and the moment at which shortening becomes your job rather than the fuzzer's.

### Common errors and pitfalls

Fixing the input instead of the cause — an early return for the exact discovered string — is the forbidden move; the fuzzer's next run finds the neighbouring input and the team's trust in the corpus collapses. Reviewers should treat a diff that mentions the literal failing input in production code as an automatic rejection.

Deleting the corpus file because 'the unit test covers it now' removes the engine's own regression case from future fuzz runs' seed material. Both artefacts stay.

Minimisation has a trap of its own: the smallest crashing input may not be the clearest. Keep the engine's filed input as the corpus entry, and let the unit test carry the human-chosen representatives of the family.

### Session summary

A fuzz crash arrives with its own reproduction filed as data. Triage is reproduce, minimise, name the root cause, fix the cause — never the input — then pin the regression twice: the corpus entry for the machine, a named unit test for the humans. Differential properties extend the hunt to code without inverses; unstated properties remain unhunted, which is fuzzing's honest limit.


> ***Key points.***
>
> - The corpus file is a deterministic reproduction. Start there.
> - Fix the assumption the input violated, never the input.
> - Pin regressions twice: corpus entry plus a named test for the input family.
> - Reverting the fix must make a test fail. Demonstrate it.


### Recommended videos

- **How to write a fuzz test | Demo** — Go (official channel) (≈7 min). Revisit the demo's wrap-up with a crash of your own now filed; the corpus discussion is the part to absorb. https://www.youtube.com/watch?v=y8Rpb3nrJn8
- **Fuzzing in Go: go test -fuzz Found the Bug My Tests Missed** — Golandia (≈9 min). Three passing table tests, a panic found in a fifth of a second, the corpus, and the fix — this session's exact workflow, end to end. https://www.youtube.com/watch?v=fxXcRD0Sfcg

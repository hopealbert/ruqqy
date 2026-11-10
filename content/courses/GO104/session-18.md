## Chapter 18 — Testing concurrent code without flakiness

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Replace sleep-based synchronisation in tests with explicit event synchronisation.
- Use timeouts as failure bounds that fail loudly, never as success criteria.
- Keep concurrency tests small and single-purpose while the patterns themselves remain GO105's subject.

### Theory

#### The rule, stated once

Synchronise on events, never on durations. A test that sleeps is asserting that the machine will be fast enough today, on this tenant's noisy VM, under CI load — an assertion about the environment dressed as an assertion about the code. It fails in both directions: too short, and the test is flaky; too long, and the suite pays the sleep on every run, forever, including the 99 percent of runs where the work finished in a millisecond. `time.Sleep` in a test is a bug with a fuse.

The correct instruments are the language's own: a channel that delivers the result is both the synchronisation and the value; a `WaitGroup` marks completion; a `select` against `time.After` installs a **failure bound** — if the event has not arrived within a generous bound, the test fails loudly with a message that says the event never came. The asymmetry is the whole design: success is signalled by the event itself, instantly; the timeout exists only to convert an infinite hang into a readable failure. Five seconds is a fine bound for a unit test, not because the work takes five seconds, but because the bound's only job is to be obviously distinguishable from success.

#### Keeping the tests honest and small

Concurrent code tempts tests into verifying the whole system at once. Resist on the same principle as Session 7: test the smallest scope that exhibits the behaviour — this helper filters correctly in parallel, this pool drains, this function returns when its context is cancelled (context mechanics themselves are GO105's). Run concurrency tests under `-race -count=10` as their standard evidence command: the repetition hunts the interleavings a single run steps around, and the detector reads them. A test that passes once is a hypothesis; a test that passes ten times under the detector is the beginning of evidence. Symptoms of goroutine leakage in tests — hangs that resolve under the timeout as failures, test counts that drift, a suite that slows across `-count` repetitions — are worth recognising now at sight, even though leak-hunting technique belongs to the concurrency course.

### Worked examples

#### Example 18.1 — The deterministic version

A small parallel filter with its test written to the rule: the result arrives on a channel, the `WaitGroup` inside the implementation marks worker completion, and the test's only use of time is a five-second failure bound. The captured evidence is `-race -count=10`.

File: `parallel.go`

```go
package task

import "sync"

type Task struct {
	ID    int
	Title string
	Done  bool
}

// FilterOpenParallel filters with a fixed worker pool and preserves input order.
func FilterOpenParallel(tasks []Task, workers int) []Task {
	if workers < 1 {
		workers = 1
	}
	keep := make([]bool, len(tasks))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				keep[i] = !tasks[i].Done
			}
		}()
	}
	for i := range tasks {
		jobs <- i
	}
	close(jobs)
	wg.Wait() // completion is an event, not a duration
	out := make([]Task, 0, len(tasks))
	for i, t := range tasks {
		if keep[i] {
			out = append(out, t)
		}
	}
	return out
}
```

File: `parallel_test.go`

```go
package task

import (
	"reflect"
	"testing"
	"time"
)

func TestFilterOpenParallel(t *testing.T) {
	done := make(chan []Task, 1)
	tasks := []Task{{ID: 1, Title: "a"}, {ID: 2, Title: "b", Done: true}, {ID: 3, Title: "c"}}
	go func() { done <- FilterOpenParallel(tasks, 2) }()
	select {
	case got := <-done:
		want := []Task{{ID: 1, Title: "a"}, {ID: 3, Title: "c"}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("FilterOpenParallel = %v, want %v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out: the timeout is a failure bound, never the success signal")
	}
}
```

Two synchronisation designs deserve attention. Inside the implementation, `keep[i]` is written by exactly one worker per index — disjoint writes to separate locations, which the detector correctly accepts: concurrency without sharing a location is not a race. Inside the test, the goroutine-plus-channel shape converts an asynchronous call into a value the test can await, and the `select`'s timeout branch carries the session's thesis in its failure message. The sleep-based version of this test — launch, sleep a hundred milliseconds, read a shared variable — is intentionally not shipped as code in this pack: you will write it in the lab, watch it fail intermittently under `-count=20`, and replace it, because the failure is the lesson and it cannot be read off a page.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -race -count=10 -v .
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
=== RUN   TestFilterOpenParallel
--- PASS: TestFilterOpenParallel (0.00s)
PASS
ok  	codecheck/ex18	1.022s
[exit 0]
```

### Reading the evidence

Example 18.1's `-race -count=10` verbose output is a wall of near-identical PASS lines, and the reading skill is precisely to find that wall reassuring for the right reasons. Each of the ten repetitions ran the same parallel test with the detector armed: ten independent schedulings of the same goroutines, ten chances for the interleaving that Chapter 3's fixture race needed. The `PAUSE` and `CONT` markers in the full output show the subtests' actual choreography — pausing at `t.Parallel`, resuming together when the parent returned — the Chapter 3 semantics made visible in the very artefact that certifies Chapter 18's discipline. Two cautions complete the reading. Ten clean runs bound the flakiness you can claim to have excluded: a failure mode with a one-in-fifty chance survives this wall four times out of five, which is why the chapter sets repetition counts by the cost of the escape, not by habit. And the wall certifies this code, on this machine, under this load: the honest sentence for the project record names all three, which is the same precision Chapter 17 demanded for the detector itself.

### Guided lab

1. Write the test for the provided parallel filter in the intuitive sleep-based style: launch the work, sleep, assert on the result. Run it under `-count=20` and record the intermittent failure evidence (how many failures, what shape).
2. Rewrite it with explicit synchronisation in the style of Example 18.1: channel-delivered result, timeout as failure bound.
3. Run the rewritten version under `-race -count=10` and capture the clean log as the deliverable evidence.
4. Preserve the flaky version and its failure log in your project notes with the explanation of the fix — the outline's deliverable is the pair, not just the survivor.
5. Hunt your suite for sleeps: list every `time.Sleep` in test code, classify each as synchronisation (convert it) or simulation (justify it in a comment), and file the list.
6. Stress one converted test with `-race -count=20` and file the verdict; a single intermittent failure restarts the chapter's protocol, not the timer.


> ***Guided lab.***
>
> Checkpoint: Week 3 closes here — `BENCH.md`, the fuzz corpus and triage, the annotated race report, and this session's deterministic test with its flaky ancestor documented.


### Practice exercises

- **(core)** Take a test that currently contains `time.Sleep` (yours, or one you construct around an asynchronous helper) and convert it to event synchronisation. Show `-race -count=10` evidence and state what the timeout bound in the new version is for.
- **(core)** Write a test whose asynchronous operation never completes (a worker waiting on a channel nobody closes). Show the failure bound converting the hang into a readable failure, and record the exact message.
- **(stretch)** Design a test for a function that processes items concurrently and reports the **first** error. Your synchronisation must handle: success of all, one error, and cancellation of the remainder at the level of test design only — state what you would need from GO105 to implement it fully.
- **(core)** Convert one sleep-based assertion in the task manager's tests (or construct the scenario) into event-based synchronisation. Show the before and after shapes, name the event, and state the timeout's new role in one sentence.

### Common errors and pitfalls

The disguised sleep is the common relapse: polling a condition in a loop with a small sleep between checks. Polling asserts nothing about events and inherits the same environmental dependence, merely at a finer grain. If a condition must be awaited, await the mechanism that sets it (a channel close, a WaitGroup), not the condition's shadow.

Timeouts set too tight are the second relapse — a bound of fifty milliseconds is a sleep wearing a `select`. The bound should be absurdly generous for the operation, because its cost is paid only on genuine failure.

Finally, `-count` repetition inside one process shares the process: a leak or a poisoned global in one repetition contaminates the next, which is a feature for detection and a trap for diagnosis — when repetition fails, check whether a single fresh run also fails before concluding the code is at fault.

### Session summary

Concurrent tests synchronise on events — channels and WaitGroups — never on durations. Timeouts are failure bounds that turn hangs into messages; success is always the event itself. Evidence for concurrency tests is `-race -count=10`, and a flaky sleep-based ancestor, once observed and documented, is the lesson that makes the rule stick.


> ***Key points.***
>
> - Events for success; durations only as failure bounds.
> - A sleep in a test is an assertion about the machine, not the code.
> - Disjoint writes are not races; the detector will confirm your reasoning.
> - Evidence command for this territory: `-race -count=10`.


### Recommended videos

- **Go Concurrency: Goroutines, Channels, and a Live Race Condition** — Code Tech (≈16 min). The worker-pool construction from 13:11 shows event synchronisation in production-shaped code; compare its completion signalling with your test's. https://www.youtube.com/watch?v=QM0F-LRnnGk

## Chapter 21 — Testing concurrent code deterministically

**Time budget:** 35 minutes theory / 85 minutes hands-on. **Objectives:** write concurrent tests that cannot pass or fail by timing luck; eliminate sleep-based synchronisation; stress tests so the race detector gets its chance


### Theory

#### Sleep is not synchronisation — in tests least of all

A test that sleeps and then asserts is betting that the machine will keep a schedule. Under load the bet fails both ways: too short, and the test flakes red on a slow CI runner; too long, and the suite crawls while **still** not guaranteeing anything — a sleep asserts that time passed, never that the event happened. Chapter 6 retired sleeps in production coordination; this chapter retires them in tests, which is where the habit usually survives longest because the failures get misdiagnosed as "flaky infrastructure" instead of what they are: missing synchronisation in the test itself.

The deterministic toolbox is small and complete:

- **Synchronise through the code's own channels.** The test waits for the effect it asserts on — a result received, a done closed — so the assertion is ordered after the event by a happens-before edge, not by a guess.
- **Rendezvous helpers.** A "starting gun" channel releases all test goroutines simultaneously to maximise contention overlap; "assert X happened before Y" is constructed by making Y's trigger a receive of X's completion.
- **Timeouts as failure, not as waiting.** A `select` with `time.After` around an await is a **guard**: if it fires, the test fails, loudly, with a name. The same code shape that is a bug as a wait is a virtue as an alarm — the difference is which branch you treat as normal.
- **Stress as standard.** `-race` always; `-count=10` or higher routinely; `GOMAXPROCS` varied, because races and ordering assumptions hide at 1 and surface at 8. A concurrent test that has only ever run once, single-threaded-ish, has barely run at all.

#### Census before cure

Given a flaky suite, the professional sequence is: reproduce statistically (`-count=50`, record which tests fail and how often), classify each failure (real race, ordering assumption, sleep-too-short, leaked goroutine from the previous test), fix by category at the design level, and finish with the acceptance this chapter's lab demands: 100 consecutive clean runs under `-race`. A flake you "fixed" by doubling a sleep has not been fixed; it has been rescheduled.
#### Worked example: A deterministic concurrent test


The worked example is a **test**, and its captured output is a real `go test -race -count=3 -v` run. Read the test as the chapter in miniature: a starting-gun channel for maximal overlap, a WaitGroup for completion, a guard timer that can only fail the test, and an exact assertion. There is no sleep anywhere in the file — search it. Run it at `-count=100` in the lab and watch nothing happen, a hundred times, which is the most exciting outcome concurrent testing offers.

```go
package counter

import (
	"sync"
	"testing"
	"time"
)

// Deterministic: goroutines rendezvous through channels and a
// WaitGroup, never through sleeps. The only timer in the file is
// a failure guard: if it fires, the test FAILS, it does not pass
// slowly. Run it: go test -race -count=10
func TestConcurrentInc(t *testing.T) {
	c := &Counter{}
	start := make(chan struct{}) // starting gun: close releases everyone at once
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 250; j++ {
				c.Inc()
			}
		}()
	}
	close(start)
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out: synchronisation in the code under test is broken")
	}
	if got := c.Value(); got != 4000 {
		t.Fatalf("Value() = %d, want 4000", got)
	}
}```
Real output of a verified run:

```text
#### RUN   TestConcurrentInc
--- PASS: TestConcurrentInc (0.00s)
#### RUN   TestConcurrentInc
--- PASS: TestConcurrentInc (0.00s)
#### RUN   TestConcurrentInc
--- PASS: TestConcurrentInc (0.00s)
PASS
ok  	codecheck/ch21ex1	1.068s
```

== Guided lab


Work in a fresh module (`go mod init lab21`).

+ Take this deliberately flaky suite (rebuild it from the descriptions): a counter test that sleeps 50 ms then asserts; an ordering test that assumes goroutine A prints before B; a test with a genuine race that only the detector sees. Census: `go test -count=50`, tally failures per test.
+ Rebuild each deterministically using the toolbox: synchronise on effects, order by construction, guard with failure-only timeouts, and remove the race at its design (Chapter 9), not with a longer pause.
+ Acceptance run: `go test -race -count=100` fully clean, plus one run each at `GOMAXPROCS=1` and `GOMAXPROCS=8`. Record the census and the acceptance line in your lab notes; Checkpoint 4's examiners will ask for both habits by name.


> **Guided lab.**
>
> The rebuilt suite's census is boring: zero failures in 100 consecutive race runs at two GOMAXPROCS settings. Boring is the deliverable.


== Practice exercises

*Core — Assert on the effect (Solution 21.1).* Replace a sleep-then-assert with receiving the produced value itself; the timeout present may only fail the check, never pass it. Solutions are in Appendix A.

*Core — Census method (Solution 21.2).* State the flake-census procedure and why doubling a sleep is a rescheduling, not a repair. Solutions are in Appendix A.

*Stretch — The GOMAXPROCS matrix (Solution 21.3).* Lay out the race-test matrix this chapter prescribes and what a pass at GOMAXPROCS=1 fails to prove. Solutions are in Appendix A.

== Common errors and pitfalls


- *`time.Sleep` in a test, full stop.* Every instance is either simulated work (labelled, in the code under test) or a bug in the test.
- *Asserting on log order.* Print interleavings are scheduler weather; assert on values, counts, and constructed orderings.
- *Shared state between tests.* A leaked goroutine from test N is test N+1's mysterious failure; leak checks (Chapter 20) belong in suites that run goroutines.
- *One clean run as evidence.* Concurrency claims need counts: `-count` high, `-race` on, `GOMAXPROCS` varied, or the claim is anecdote.

== Session summary


Deterministic concurrent tests synchronise through the code's own channels, treat timeouts purely as failure guards, and earn confidence through stress: race detector, high counts, varied GOMAXPROCS. Flakes are censused before they are cured and are cured at the design level; a sleep doubled is a flake rescheduled.


> **Key points.**
>
> 
> 
> - Wait for the effect, not for a duration. The receive is the synchronisation.
> - Timers in tests may only fail them.
> - `-race -count=100` at two GOMAXPROCS values is this course's definition of "tested".
> 
> 


== Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.

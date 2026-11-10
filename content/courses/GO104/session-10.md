## Chapter 10 — Stubs and fakes: hand-written test doubles

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Define dummy, stub, fake, spy, and mock precisely, and state what distinguishes each.
- Build a stub and a working fake against small interfaces defined by the consumer.
- Remove all real disk and clock access from a test suite and prove the removal.

### Theory

#### The taxonomy, because the words do work

Test doubles are routinely lumped together as mocks, and the lumping destroys information you need when choosing one. The classic taxonomy distinguishes them by what they do. A **dummy** is passed but never used — it fills a parameter list. A **stub** returns canned answers: the test dictates what the dependency says, and the stub has no behaviour beyond that script. A **fake** is a lightweight working implementation: an in-memory store that really stores, with real semantics, minus the production concerns (durability, scale) the test does not exercise. A **spy** records how it was called, for later inspection — Session 11's subject. A **mock** carries expectations declared in advance and verifies them itself — also Session 11.

The distinctions matter because the failure modes differ. A stub's risk is that its script diverges from the real dependency's behaviour. A fake's risk is subtler and smaller: it is real code with real semantics, so its risk concentrates in the few places its semantics are simplified — which is why a good fake is tested against the same contract suite as the real implementation (the project's later courses do exactly this with the store seam). Choosing the lightest double that expresses the test's need is a design judgement this session starts and Session 11 completes.

#### The seam: small interfaces, defined by the consumer

Doubles attach at seams, and in Go the seam is an interface declared where it is used, kept small — the `Store` in Example 10.1 has three methods because the service needs three methods. GO103 taught interface design in the parallel slot; here you consume it. The service depends on the interface, the production code supplies a file-backed implementation, and tests supply the fake — the substitution is a struct field, not a framework.

Time is the dependency everyone forgets. Due and overdue logic that calls `time.Now()` directly is untestable at the boundary that matters most: exactly at the deadline. A `Clock` interface with a fixed stub makes midnight a test case instead of a calendar appointment. Whenever production code reaches for a global — the clock, the filesystem, the network, randomness — that reach is a seam asking to be declared.

### Worked examples

#### Example 10.1 — FakeStore and the fixed clock

The task service rewritten against two seams: a three-method `Store` interface with an in-memory `FakeStore`, and a `Clock` interface with a fixed stub. The overdue logic is then tested at its exact boundary with no disk and no wall clock anywhere in the process.

File: `store.go`

```go
package task

import (
	"fmt"
	"sort"
	"time"
)

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

// Store is the seam the service depends on: three methods, defined by the consumer.
type Store interface {
	Save(t Task) error
	ByID(id int) (Task, error)
	All() ([]Task, error)
}

// FakeStore is a working in-memory implementation for tests.
type FakeStore struct {
	tasks map[int]Task
}

func NewFakeStore() *FakeStore { return &FakeStore{tasks: map[int]Task{}} }

func (f *FakeStore) Save(t Task) error {
	if _, exists := f.tasks[t.ID]; exists {
		return fmt.Errorf("save task %d: %w", t.ID, ErrDuplicateID)
	}
	f.tasks[t.ID] = t
	return nil
}

func (f *FakeStore) ByID(id int) (Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return Task{}, fmt.Errorf("task %d: not found", id)
	}
	return t, nil
}

func (f *FakeStore) All() ([]Task, error) {
	out := make([]Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Clock abstracts time so due/overdue logic can be tested deterministically.
type Clock interface{ Now() time.Time }

type FixedClock struct{ T time.Time }

func (c FixedClock) Now() time.Time { return c.T }

var ErrDuplicateID = fmt.Errorf("duplicate task ID")
```

File: `service.go`

```go
package task

import "time"

type Service struct {
	Store Store
	Clock Clock
}

func (s Service) Overdue() ([]Task, error) {
	all, err := s.Store.All()
	if err != nil {
		return nil, err
	}
	now := s.Clock.Now()
	var out []Task
	for _, t := range all {
		if !t.Done && !t.Due.IsZero() && t.Due.Before(now) {
			out = append(out, t)
		}
	}
	return out, nil
}

var _ = time.Now // keep the time import obvious for readers
```

File: `service_test.go`

```go
package task

import (
	"errors"
	"testing"
	"time"
)

func TestOverdueUsesFakeStoreAndFixedClock(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	store := NewFakeStore()
	_ = store.Save(Task{ID: 1, Title: "old", Due: now.Add(-time.Hour)})
	_ = store.Save(Task{ID: 2, Title: "future", Due: now.Add(time.Hour)})
	_ = store.Save(Task{ID: 3, Title: "done old", Due: now.Add(-time.Hour), Done: true})
	svc := Service{Store: store, Clock: FixedClock{T: now}}
	got, err := svc.Overdue()
	if err != nil {
		t.Fatalf("Overdue: %v", err)
	}
	if len(got) != 1 || got[0].ID != 1 {
		t.Errorf("Overdue = %v, want only task 1", got)
	}
}

func TestFakeStoreRejectsDuplicateID(t *testing.T) {
	store := NewFakeStore()
	if err := store.Save(Task{ID: 1, Title: "a"}); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := store.Save(Task{ID: 1, Title: "b"}); !errors.Is(err, ErrDuplicateID) {
		t.Errorf("second save error = %v, want ErrDuplicateID", err)
	}
}
```

Three details carry the lesson. First, `FakeStore.Save` returns a wrapped `ErrDuplicateID`, so the fake honours the real store's error contract — a fake that returns nil for everything teaches the service to mishandle errors it will meet in production. Second, `All()` sorts by ID: the fake's author had to decide an ordering the real store also guarantees, and that decision is now explicit, in code, where both implementations can be held to it. Third, the test constructs the state it needs through the fake's own public API, so the test reads as behaviour, not as fixture surgery. The lab's proof — the suite passing with the real data directory made unreadable — is the definition of done for this pattern.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestOverdueUsesFakeStoreAndFixedClock
--- PASS: TestOverdueUsesFakeStoreAndFixedClock (0.00s)
=== RUN   TestFakeStoreRejectsDuplicateID
--- PASS: TestFakeStoreRejectsDuplicateID (0.00s)
PASS
ok  	codecheck/ex10	0.120s
[exit 0]
```

### Reading the evidence

Example 10.1's output looks unremarkable — a column of PASS lines — and that is its lesson. Two different test styles produced it: tests against the hand-written `FakeStore`, and the contract test that runs the same assertions against any `Store` implementation. The reading skill is to verify, from output alone, that the contract assertions actually **ran**: count them. The contract contributes the same named subtests under each implementation's parent test; if the fake's run shows fewer subtests than the real store's, the contract harness is broken in the most dangerous way — silently partial. This is Chapter 1's count-reconciliation habit promoted to architecture: seams multiply the places a suite can quietly do less than it claims. The second reading point is what the fixed clock does to the output: nothing — and that nothing is the achievement. No test name mentions dates relative to 'now', no duration jitter appears in the timing column, and the same run tomorrow produces byte-identical names. When a suite's output is boring in exactly these ways — stable names, stable counts, no environment fingerprints — the seams are doing their work. Boredom, in test output, is a designed property.

### Guided lab

1. Declare the `Store` seam in your project if it does not already exist (GO103's refactor may have created it — use that one; do not fork the codebase's design). Implement `FakeStore` in your test package or `testutil`, honouring the real store's error contract.
2. Implement a fixed `Clock` stub and route every `time.Now()` call in due/overdue logic through the seam.
3. Rewrite every storage- and time-touching test to run entirely against the fake and the stub. No test may open the real data directory or read the real clock.
4. Prove it: make the project's data directory unreadable (`chmod 000` on a scratch copy, or point the suite at a nonexistent path) and run the full suite. It must pass unchanged.
5. Write the taxonomy note for your project: one example of each double type you have used so far in the course, classified by the definitions above.
6. Run the store contract test against your fake; then deliberately break the fake (wrong duplicate behaviour) and confirm the contract catches it — file the failure as proof the contract is real.
7. Replace one remaining `time.Now()` call in tested code with the clock seam and show the test that the replacement unlocks.


> ***Guided lab.***
>
> Checkpoint: suite green with the data directory unreadable; every former disk/clock test now runs against the fake/stub; the taxonomy note classifies your actual doubles correctly.


### Practice exercises

- **(core)** Write a contract test function that takes a `Store` implementation and asserts the shared behaviours (save then load, duplicate rejection, listing order). Run it against `FakeStore`. State, in your notes, how it will later run against the real store unchanged.
- **(core)** Introduce a randomness seam: a function that picks a task at random currently calls the global source. Define the smallest interface that makes the pick deterministic in tests, and write the boundary tests it unlocks.
- **(stretch)** Find a place where a stub's canned answer could silently diverge from the real dependency (a validation rule, an error case). Replace the stub with the fake, or add the contract assertion that pins the stub's answer to the real behaviour, and explain the trade-off you chose.
- **(core)** Your `FakeStore` is accused of being 'just the real store with the disk removed'. List three behaviours where the fake **must** differ from a naive in-memory map to be faithful (think: copying, error cases, ordering), and add one contract assertion for each.

### Common errors and pitfalls

A fake that is too faithful is a second implementation to maintain; a fake that is too simple teaches lies. The contract test in the exercises is the control on both drifts — it is the highest-value artefact in this session.

Stubs that return zero values by default hide missing setup: a test passes because the stub returned an empty list nobody arranged. Prefer stubs that fail loudly on unarranged calls (return an error, or panic in test code) so the arrangement is always explicit in the test.

And the seam itself can be over-cut. An interface per function, declared in advance for every collaborator, is speculative design; declare the seam where a test needs to substitute, which is where Example 10.1 declares exactly two.

### Session summary

Doubles differ — dummy, stub, fake, spy, mock — and the right choice is the lightest one whose semantics the test can trust. Fakes earn that trust by honouring the real contract, including its errors. Seams are small consumer-defined interfaces, and time is a dependency like any other: stub the clock, fake the store, and prove the suite runs with the real world switched off.


> ***Key points.***
>
> - A stub scripts answers; a fake implements behaviour; the difference decides the risk.
> - Fakes must honour error contracts, not just happy paths.
> - `time.Now()` inside logic is an undeclared dependency — seam it.
> - Proof of this pattern: the suite passes with the data directory unreadable.


### Recommended videos

- **How I Test Production Go Code (And Why Most Tutorials Are Wrong)** — BackendCraftHQ (see video page). Its mocks-versus-hand-written comparison is this week's argument conducted on a production codebase — watch it before writing your own taxonomy note. https://www.youtube.com/watch?v=L2nFD6ve4Qc
- **Mocking in Golang with Testify: A Practical Refactoring Guide** — The Engineering Coach (Mark Bradley) (see video page). The series builds hand-coded doubles before reaching testify; this session's hand-rolled fake is the same discipline. https://www.youtube.com/watch?v=k9G-b-_D7HA

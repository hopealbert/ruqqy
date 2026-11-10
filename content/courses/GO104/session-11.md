## Chapter 11 — Mocks, spies, and testify

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Verify a pure side effect with a hand-written spy, and state when interaction verification is justified.
- Use testify's `assert` and `require` with their correct continue/abort semantics.
- Express one expectation-style case with `testify/mock`, and write a reasoned keep/drop verdict for a real project.

### Theory

#### Interaction verification: a narrow, legitimate tool

State-based verification asks what the world looks like after the call. Interaction verification asks what the code said to its collaborators during the call. For most collaborators, state is the honest question — after `Save`, the store should contain the task. For a pure side effect — a notification sent, a metric emitted, a message queued — there may be no state you are entitled to inspect, and the interaction is the behaviour. That is the spy's and mock's legitimate home, and it is narrow.

A **spy** is a stub that records: it accepts the call, notes its arguments, and lets the test assert afterwards, in ordinary test code. A **mock** in the strict sense reverses the flow: expectations are declared before the call (`On(...).Return(...).Once()`), and the mock verifies them when asked. The mock's convenience is real and so is its characteristic disease — the test becomes a transcription of the implementation. Change the implementation's call pattern without changing any behaviour, and the mock suite goes red: the tests have coupled themselves to mechanism, violating Session 7's first principle. The symptoms are recognisable — tests that break on every refactor, assertions that restate the code they test, and the terminal stage, tests whose subject is effectively the mock itself.

#### testify, introduced at the right moment

testify is the ecosystem's standard assertion library, and this course introduces it only now — after you have written assertions by hand for ten sessions and can therefore judge what it buys. Its `assert` package records a failure and continues (`Error` semantics); its `require` package records and aborts (`Fatal` semantics). Choosing between them is the Session 1 decision with new spelling, and choosing wrongly in either direction reproduces the exact failure modes you already know. `testify/mock` provides the expectation-style mock of Example 11.1. A generator, `mockery`, exists that produces mock types from interfaces; know that it exists, and notice that generation does not change the coupling question at all — it only types the coupling faster.

### Worked examples

#### Example 11.1 — One notifier, two verifications

The due-soon reminder feature verified twice: first with a hand-written spy plus testify assertions, then with a `testify/mock` expectation. Both pass. The chapter's question is not which works, but which your project should keep.

File: `notify.go`

```go
package task

import "time"

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

type Notifier interface {
	NotifyDueSoon(t Task) error
}

// DueSoonNotifier is the hand-written spy: it records every call.
type SpyNotifier struct {
	Calls []Task
}

func (s *SpyNotifier) NotifyDueSoon(t Task) error {
	s.Calls = append(s.Calls, t)
	return nil
}

type ReminderService struct {
	Notify Notifier
	Now    func() time.Time
}

func (s ReminderService) Remind(tasks []Task) {
	now := s.Now()
	for _, t := range tasks {
		if t.Done || t.Due.IsZero() {
			continue
		}
		if t.Due.Sub(now) >= 0 && t.Due.Sub(now) <= 24*time.Hour {
			_ = s.Notify.NotifyDueSoon(t)
		}
	}
}
```

File: `notify_test.go`

```go
package task

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var fixedNow = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func sampleTasks() []Task {
	return []Task{
		{ID: 1, Title: "soon", Due: fixedNow.Add(2 * time.Hour)},
		{ID: 2, Title: "later", Due: fixedNow.Add(72 * time.Hour)},
		{ID: 3, Title: "done soon", Due: fixedNow.Add(time.Hour), Done: true},
	}
}

func TestRemindWithHandWrittenSpy(t *testing.T) {
	spy := &SpyNotifier{}
	svc := ReminderService{Notify: spy, Now: func() time.Time { return fixedNow }}
	svc.Remind(sampleTasks())
	require.Len(t, spy.Calls, 1)
	assert.Equal(t, "soon", spy.Calls[0].Title)
}

type MockNotifier struct{ mock.Mock }

func (m *MockNotifier) NotifyDueSoon(t Task) error {
	args := m.Called(t)
	return args.Error(0)
}

func TestRemindWithTestifyMock(t *testing.T) {
	m := &MockNotifier{}
	m.On("NotifyDueSoon", mock.MatchedBy(func(t Task) bool { return t.ID == 1 })).Return(nil).Once()
	svc := ReminderService{Notify: m, Now: func() time.Time { return fixedNow }}
	svc.Remind(sampleTasks())
	m.AssertExpectations(t)
	m.AssertNumberOfCalls(t, "NotifyDueSoon", 1)
}
```

Compare the two tests as a reviewer. The spy version's assertion is about the world the test can see — one call, with the soon task — and it stays true under any refactor of `Remind` that preserves behaviour. The mock version declares the expected call in advance, including the `Once()` cardinality; it is shorter, and it will fail if `Remind` ever notifies through a different but behaviourally identical route. Note also `require.Len` before `assert.Equal` on the first call: abort if the length is wrong, because indexing an empty slice would panic and bury the real failure — the `require`/`assert` distinction doing exactly its job.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestRemindWithHandWrittenSpy
--- PASS: TestRemindWithHandWrittenSpy (0.00s)
=== RUN   TestRemindWithTestifyMock
--- PASS: TestRemindWithTestifyMock (0.00s)
PASS
ok  	codecheck/ex11	0.016s
[exit 0]
```

### Reading the evidence

Example 11.1's output is a column of passes across three instruments — the spy suite, the `assert`/`require` suite, and the `testify/mock` suite — and the reading discipline is to know what each column would look like **broken**, before you ever meet it broken. A spy failure is an ordinary `Errorf` line in your own format: the least pretty and the most informative, because you wrote the message. An `assert` failure is testify's structured block — error trace, error value, message — prettier, and identical in shape for every project on Earth, which is its own kind of information loss. A mock failure is the treacherous one: unmet expectations are reported at `AssertExpectations` time, at the **end** of the test, in the mock's vocabulary ('missing call') rather than the domain's — the failure accuses the conversation, exactly as Chapter 11 warned, and a reader must translate it back into behaviour before acting. Three instruments, three failure dialects; the chapter's library guidance (stdlib first, testify where its dialect earns its keep) is, in the end, a claim about which dialect you want to read at 2 a.m.

### Guided lab

1. Add the `Notifier` seam to your project's due-soon feature (or the nearest equivalent side effect). Implement the reminder logic against the interface.
2. Verify it with a hand-written spy: exactly the due-soon, not-done tasks are notified; done and far-future tasks are not.
3. Re-express the assertions with testify: `require` where continuing is meaningless, `assert` where it is not. Run and confirm the suite.
4. Implement one expectation-style case with `testify/mock`, mirroring Example 11.1.
5. Write the five-line verdict the outline requires: which version the project keeps, and the reason, stated in terms of coupling and readability — not preference.
6. Rewrite one testify-mock test from your suite (or the chapter's) as a spy-based test; record which assertions changed kind — from interaction to state — and which could not.
7. Introduce one `require` conversion where a continuing assertion could panic, and write the one-line justification the chapter demands for every assert/require choice on a load-bearing line.


> ***Guided lab.***
>
> Checkpoint: both versions exist and pass; the verdict names a coupling or readability reason a reviewer could argue with, and your `require`/`assert` choices each survive the question 'what happens if this line fails?'


### Practice exercises

- **(core)** Deliberately change the reminder implementation's call pattern without changing its behaviour (for example, collect the tasks first, then notify). Record which test version fails and which survives, and connect the result to your verdict.
- **(core)** Write a test in which using `assert` where `require` was needed produces a panic that hides the real failure. Capture the output, fix the choice, and keep both outputs in your notes.
- **(stretch)** Survey your project's suite for any assertion that restates implementation (a call count on a stateful collaborator, an internal ordering). Rewrite one as a state-based assertion and record the diff in behaviour-coupling terms.
- **(stretch)** A test using testify's mock passes, but the production code it covers is wrong in a way the mock cannot see. Describe the wrongness class precisely (what does expectation-verification structurally never observe?), and rewrite the test's strategy — not its library — so the class becomes visible.

### Common errors and pitfalls

Mocking a collaborator you own, whose state you can inspect, is the canonical over-mocking case: prefer the fake from Session 10 and assert on state. Mocks earn their place at boundaries you cannot inspect — third-party senders, clocks already seamed, pure effects.

`AssertExpectations` forgotten is the mock equivalent of an undiscovered test: expectations declared and never verified pass vacuously. If the mock version stays, verification is part of its definition of done.

And testify's readability cuts both ways: `assert.Equal` on two structs prints a friendly diff, which tempts tests into comparing whole structs where the contract is one field. Assert on the contract.

### Session summary

Spies record; mocks expect. Interaction verification is justified for pure side effects and corrosive for stateful collaborators, because it couples tests to call patterns rather than behaviour. testify's `require` aborts and `assert` continues — Session 1's semantics with new spelling — and its mock package is a tool to adopt with a written verdict, not by default.


> ***Key points.***
>
> - Verify state where state exists; verify interactions only for pure side effects.
> - A mock suite that breaks on behaviour-preserving refactors is testing the implementation.
> - `require` = Fatal, `assert` = Error. Choose per line, not per file.
> - Unverified expectations assert nothing: `AssertExpectations` or it did not happen.


### Recommended videos

- **Mocking in Golang with Testify: A Practical Refactoring Guide** — The Engineering Coach (Mark Bradley) (see video page). Watch hand-coded doubles refactored into testify/mock expectations and judge the coupling change against this session's verdict exercise. https://www.youtube.com/watch?v=k9G-b-_D7HA
- **How I Test Production Go Code (And Why Most Tutorials Are Wrong)** — BackendCraftHQ (see video page). Its mockgen-versus-hand-written segment gives the generator's side of the argument your verdict must answer. https://www.youtube.com/watch?v=L2nFD6ve4Qc

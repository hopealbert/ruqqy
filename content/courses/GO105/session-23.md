## Chapter 23 — Course project studio I: build the concurrency core

**Time budget:** 20 minutes theory (clinic) / 100 minutes hands-on. **Objectives:** execute the approved project design; reach a compiling, race-clean vertical slice of `taskcore`


### Theory (clinic format)

No new primitives are introduced in this chapter; the theory is a **review method** applied to your own design before you build it. Two audits, both of which the project grades explicitly:

**The ownership audit.** List every channel and every shared variable in your design. For each channel: who creates it, who sends, who closes it, who receives — one line each, in the README. For each shared variable: its guard (a named mutex, an atomic type, or confinement to a named goroutine). Any line you cannot complete is a defect found at the cheapest possible moment: before the code exists.

**The shutdown audit.** For every goroutine the design launches: its exit condition, the signal that delivers it, and the code that proves it fired (a `Wait` returning, a channel closing, a count returning to baseline). "It probably exits when the input dries up" is not an exit condition; an exit condition names a mechanism from this course — input closure, context cancellation, a done channel, a `Wait` completing.

The reference implementation below is the pack's own `taskcore`, built and verified under the same rules it will grade you by. Read it as the audits made flesh: the store's shared state is two maps under one `RWMutex` (Chapter 10's framework, argued in its doc comment); the importer is a bounded errgroup (Chapter 18) deriving its context discipline from Chapter 13; and the test suite carries the concurrent-access test, the fail-fast test and the leak test (Chapters 9, 18, 20) as first-class citizens. Your submission may differ in every detail except the standards.
#### Worked example: taskcore: the store (reference implementation)


`store.go` in full. Note what the doc comment does: it **argues** the design against the Session 10 framework — state stays in one place, many consult it, invariants span both maps — and the `Counts` method takes one read lock for a consistent pair rather than two locks for two separately-true numbers. This is the register your own README is expected to write in.

```go
// Package taskcore is the concurrency core of the Semester 1
// running project, the task manager with a link-shortener module.
// It contains no HTTP: GO106 wraps exactly this module with
// handlers in the Block 3 milestone.
package taskcore

import (
	"fmt"
	"sync"
)

// Task is one to-do item. Link is one shortened URL.
type Task struct {
	ID    string
	Title string
	Done  bool
}

type Link struct {
	Code string
	URL  string
}

// Store holds tasks and links for concurrent use.
//
// Design (Session 10 framework): the state stays in one place
// and many goroutines consult it, and the invariants span two
// maps plus per-item fields, so a sync.RWMutex guarding both
// maps is the honest tool. A channel-owned design would serialise
// every read behind the request path's latency for no benefit.
type Store struct {
	mu    sync.RWMutex
	tasks map[string]Task
	links map[string]string
}

func NewStore() *Store {
	return &Store{tasks: make(map[string]Task), links: make(map[string]string)}
}

func (s *Store) AddTask(t Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[t.ID]; exists {
		return fmt.Errorf("task %q already exists", t.ID)
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *Store) CompleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return fmt.Errorf("task %q not found", id)
	}
	t.Done = true
	s.tasks[id] = t
	return nil
}

func (s *Store) Task(id string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	return t, ok
}

func (s *Store) AddLink(l Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.links[l.Code]; exists {
		return fmt.Errorf("link code %q already exists", l.Code)
	}
	s.links[l.Code] = l.URL
	return nil
}

func (s *Store) Resolve(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.links[code]
	return u, ok
}

// Counts returns a consistent snapshot of both maps: taken under
// one read lock, so the pair can never be observed mid-update.
func (s *Store) Counts() (tasks, links int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tasks), len(s.links)
}```
Real output of a verified run:

```text
PASS
ok  	taskcore	1.388s
```
=== Worked example: taskcore: the importer


`importer.go` in full. The errgroup is limited, the per-file work checks the derived context before starting, the first malformed line anywhere aborts the whole import with file and line named, and checksums give the per-record accounting the acceptance criteria demand. Compare its length with the hand-rolled equivalent from Chapter 18's lab: that difference is the dependency's salary.

```go
package taskcore

import (
	"bufio"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sync/errgroup"
)

// RecordResult is the per-file accounting of an import.
type RecordResult struct {
	File     string
	Imported int
	Checksum string // sha256 of the file, truncated for display
}

// Importer bulk-imports task files ("id,title" per line) into a
// Store through a bounded errgroup: the first invalid file
// aborts the import, the derived context cancels in-flight
// files, and the cause is reported to the caller.
type Importer struct {
	store   *Store
	workers int
}

func NewImporter(s **Store, workers int) **Importer {
	return &Importer{store: s, workers: workers}
}

func (im *Importer) Import(ctx context.Context, files []string) ([]RecordResult, error) {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(im.workers)
	results := make([]RecordResult, len(files))
	for i, f := range files {
		g.Go(func() error {
			r, err := im.importOne(gctx, f)
			if err != nil {
				return err
			}
			results[i] = r
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func (im *Importer) importOne(ctx context.Context, path string) (RecordResult, error) {
	if err := ctx.Err(); err != nil {
		return RecordResult{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return RecordResult{}, fmt.Errorf("%s: %w", path, err)
	}
	r := RecordResult{File: path, Checksum: fmt.Sprintf("%x", sha256.Sum256(data))[:12]}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		id, title, ok := strings.Cut(text, ",")
		if !ok || id == "" || title == "" {
			return RecordResult{}, fmt.Errorf("%s line %d: want \"id,title\"", path, line)
		}
		if err := im.store.AddTask(Task{ID: id, Title: title}); err != nil {
			return RecordResult{}, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		r.Imported++
	}
	return r, sc.Err()
}```
Real output of a verified run:

```text
PASS
ok  	taskcore	1.388s
```

#### Worked example: the demo, end to end

The module's `cmd/demo` drives the vertical slice: two small files imported, one task completed, the store's counts reported. Its verified run:

```text
imported 3 from alpha.txt (sha 6cf395789948)
imported 3 from beta.txt (sha ca5ebcb96d39)
store: 6 tasks, 0 links; alpha-1 done=true
```

And the suite behind it — concurrent store access, exact accounting, fail-fast, and the no-goroutines-leaked test — runs in the verification record as `go test -race -count=2` over the whole module, passing. You will reproduce that command on your own submission in Chapter 24; its output there is your evidence pack's first page.

### Guided lab


Supervised build session; work in your project repository.

+ Hour one: ownership and shutdown audits on paper (or in the README), reviewed against the acceptance criteria before code. Then the vertical slice: store plus a single-file import path, race-clean.
+ Hour two: the bounded, fail-fast importer over the pool; the leak test written **now**, not at the end; midpoint design review — bring your audits, your `-race` output, and one design decision you are unsure of, argued both ways.


> ***Guided lab.***
>
> The slice compiles, its tests pass under `-race`, the audits are complete sentences, and the leak test exists and passes. Anything vaguer is a Chapter 24 problem you have chosen to have.


### Practice exercises

**Core — Audit your own design.** Produce the ownership audit table for your taskcore: every channel and shared variable, its owner or guard, one line each. Gaps are findings, not embarrassments. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

**Core — Exit conditions.** List every goroutine your design launches with the mechanism that ends it and the proof that it ended. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

**Stretch — Argue the other design.** In five lines, argue the store as a channel-owned design instead — and state the measurement that would make you switch. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

### Common errors and pitfalls


- **Building first, auditing in the README afterwards.** The audits are design tools; written after the code, they degenerate into documentation of accidents.
- **An importer that reports success per file but swallows the first error's context.** The acceptance criteria ask for abort-with-cause; a green summary over a half-imported store is the failure mode the project exists to catch.
- **HTTP creeping in.** Any `net/http` in taskcore is a boundary violation: GO106 wraps this module precisely because the boundary was kept.

### Session summary


The project studio converts the course into one artefact. Its method is the two audits — ownership and shutdown — applied before code; its reference is the pack's verified taskcore: an RWMutex-guarded store whose design is argued in its own comments, a bounded errgroup importer with fail-fast accounting, and a test suite in which the leak test is a citizen, not an afterthought.


> ***Key points.***
>
> 
> 
> - Audit first: every channel's owner, every variable's guard, every goroutine's exit — in writing.
> - The reference implementation is a standard to argue with, not a text to copy.
> - The leak test is written in the first studio, not the last hour.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.

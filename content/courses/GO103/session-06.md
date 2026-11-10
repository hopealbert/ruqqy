## Chapter 6 — Interface design workshop (Week 1 checkpoint)

**Objectives.** By the end of this session you can: run a design clinic on
an interface — accept, shrink, move, or reject it with argued reasons;
name the four interface anti-patterns on sight; and demonstrate, with
two stores behind one contract, that interface choices are testable
claims about code. This session also sits **Checkpoint Quiz 1**
(Sessions 1–6), printed in the Checkpoint Quizzes part of this pack.

**Time budget.** Theory 30 minutes · hands-on 90 minutes (including the
quiz).

### Theory — the clinic's four questions

Every interface brought to the clinic gets the same four questions, in
this order. They are the week's chapters converted into a review tool.

1. **Who declares it?** If the answer is "the package that implements it,"
   the interface is in the wrong home (Chapter 1). The consumer declares
   the contract; producers merely satisfy it. An interface declared to
   describe one implementation in advance is an indirection, not an
   abstraction.
2. **How many methods, and for which caller?** Walk the method list and
   name the caller that needs each one. Any method without a caller
   leaves. Three is comfortable, one is ideal, and every method beyond
   three must argue for its place.
3. **What crosses it?** Check the shapes that flow through: are error
   returns the `error` interface (Chapter 2's trap), are receivers
   consistent so that values and pointers both work where promised
   (Chapter 5), and does anything returning the interface risk returning
   a typed nil?
4. **What would a second implementation need?** This is the falsification
   test. If you cannot imagine the second implementation — a fake, a
   file-backed version, a caching wrapper — the interface is probably
   describing **this** implementation with extra steps. Worked Example 1
   is this question, answered for real.

#### The anti-pattern gallery

- **The fat interface:** every operation anyone ever mentioned, forcing
  trivial implementations to stub most of it.
- **The producer interface:** declared beside its only implementation,
  returned by its constructor, changed whenever the implementation
  changes — a mirror, not a contract.
- **Interface pollution:** interfaces defined for types with one
  implementation, one caller, and no boundary in sight — indirection
  bought at full price for no option value ("interface everything").
- **The returned interface:** constructors that return interfaces hide the
  concrete type the caller often legitimately needs, and force the
  assertions of Chapter 4 downstream. Return concrete types; accept
  interfaces.

### Worked example 1 — one interface, two stores, behaviour fixed

```go
// Chapter 6, Example 1: the Week 1 workshop in miniature — two store
// implementations behind one consumer-side interface, behaviour fixed.
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// TaskStore is defined by the consumer (this program), listing exactly
// the operations the program performs.
type TaskStore interface {
	Add(title string) (int, error)
	All() []string
	Complete(id int) error
}

// --- implementation 1: in memory ---

type memoryStore struct {
	titles map[int]string
	done   map[int]bool
	next   int
}

func newMemoryStore() *memoryStore {
	return &memoryStore{titles: map[int]string{}, done: map[int]bool{}, next: 1}
}

func (m *memoryStore) Add(title string) (int, error) {
	id := m.next
	m.next++
	m.titles[id] = title
	return id, nil
}

func (m *memoryStore) All() []string {
	ids := make([]int, 0, len(m.titles))
	for id := range m.titles {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		mark := " "
		if m.done[id] {
			mark = "x"
		}
		out = append(out, fmt.Sprintf("[%s] %d. %s", mark, id, m.titles[id]))
	}
	return out
}

func (m *memoryStore) Complete(id int) error {
	if _, ok := m.titles[id]; !ok {
		return fmt.Errorf("task %d not found", id)
	}
	m.done[id] = true
	return nil
}

// --- implementation 2: a "file" store, simulated with a line slice ---
// (The real file store arrives in Chapter 20; here the point is the
// seam, not the medium.)

type lineStore struct{ lines []string } // "id|done|title"

func (l *lineStore) Add(title string) (int, error) {
	id := len(l.lines) + 1
	l.lines = append(l.lines, fmt.Sprintf("%d|0|%s", id, title))
	return id, nil
}

// parseLine splits one stored line "id|done|title". (Chapter 21's
// strings tour is the deep treatment; SplitN is the right tool here —
// a scanning verb like %s would stop the title at its first space.)
func parseLine(line string) (id int, done bool, title string) {
	parts := strings.SplitN(line, "|", 3)
	id, _ = strconv.Atoi(parts[0])
	return id, parts[1] == "1", parts[2]
}

func (l *lineStore) All() []string {
	out := make([]string, 0, len(l.lines))
	for _, line := range l.lines {
		id, done, title := parseLine(line)
		mark := " "
		if done {
			mark = "x"
		}
		out = append(out, fmt.Sprintf("[%s] %d. %s", mark, id, title))
	}
	return out
}

func (l *lineStore) Complete(id int) error {
	for i, line := range l.lines {
		lid, _, title := parseLine(line)
		if lid == id {
			l.lines[i] = fmt.Sprintf("%d|1|%s", id, title)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

var (
	_ TaskStore = (*memoryStore)(nil)
	_ TaskStore = (*lineStore)(nil)
)

// run is the program's behaviour, written once against the interface.
func run(s TaskStore) {
	id1, _ := s.Add("Write the GO103 pack")
	_, _ = s.Add("Review pull requests")
	_ = s.Complete(id1)
	for _, line := range s.All() {
		fmt.Println(line)
	}
}

func main() {
	fmt.Println("— memory store —")
	run(newMemoryStore())
	fmt.Println("— line store —")
	run(&lineStore{})
}
```

Output:

```
— memory store —
[x] 1. Write the GO103 pack
[ ] 2. Review pull requests
— line store —
[x] 1. Write the GO103 pack
[ ] 2. Review pull requests
```

Identical output is the point. `run` — the program's behaviour — was
written once against `TaskStore` and executed against a map-backed
store and a line-backed store without a changed line. Note the week's
details in the workmanship: the interface sits in the consumer (this
program); both implementations are asserted at compile time; the
constructors return concrete types; and the second implementation
stores exactly the bytes a file store would store (hence `parseLine`'s
`SplitN` — a `%s` scan would have silently truncated titles at their
first space, a real bug this example's ancestor taught us to avoid).
The lab takes this exact shape and does it with a real file.

### Worked example 2 — interface pollution, before and after

```go
// Chapter 6, Example 2: interface pollution, before and after.
//
// BEFORE (comment): one fat interface forces every consumer to depend on
// methods it never calls, and every fake to implement all of them:
//
//	type TaskService interface {
//	    Add(title string) error
//	    Complete(id int) error
//	    Delete(id int) error
//	    Export(w io.Writer) error
//	    Stats() (int, int)
//	    Close() error
//	}
//
// AFTER: consumers declare the slice they use. The report function below
// needs two methods; its parameter says so, and the tiny fake satisfies
// it in four lines.
package main

import "fmt"

// Reporter is all the report code needs.
type Reporter interface {
	Open() int
	Done() int
}

// summary is written against the two-method contract.
func summary(r Reporter) string {
	return fmt.Sprintf("%d open, %d done", r.Open(), r.Done())
}

// fake is a test double for summary. Under the fat interface it would
// need four more stub methods that exist only to satisfy the compiler.
type fake struct{ open, done int }

func (f fake) Open() int { return f.open }
func (f fake) Done() int { return f.done }

func main() {
	fmt.Println(summary(fake{open: 3, done: 5}))
}
```

Output:

```
3 open, 5 done
```

The before/after here is a **dependency** story. Under `TaskService`,
`summary`'s author would depend on six methods to use two, every fake
in every test would carry four stubs, and adding a seventh method to
the "service" would break all of them. Under `Reporter`, the fake is
four lines of behaviour and nothing else — which is also the exact
shape that makes GO104's testing course possible: a double that is
mostly stubs is a double nobody maintains, and tests built on it
quietly stop testing anything.

### Guided lab — the workshop (main task)

Redesign your own task manager's storage layer end to end, exactly as
Worked Example 1 does in miniature:

1. Define a **consumer-side** `TaskStore` interface, listing
   exactly the operations the program performs — no more.
2. Provide two implementations: the existing in-memory store, and a
   file-backed store using the file I/O you already know from GO101
   (the polished, crash-safe version arrives in Chapter 20).
3. Let `main` choose the implementation and inject it as an interface
   value; nothing below `main` may know which store it is talking to.


> ***Guided lab.***
>
> 
>   The program's observable behaviour — same commands, same output — is
>   unchanged across both implementations. Run your golden command
>   sequence against each and diff the outputs: they must be identical.
>   That diff **is** the checkpoint evidence for this week's milestone.
> 


### Checkpoint Quiz 1

Now sit **Checkpoint Quiz 1 (Sessions 1–6)**, printed in the Checkpoint
Quizzes part near the end of this pack. Closed notes, in the remaining
session time. The answers and explanations are for checking afterwards
— quiz performance is part of this course's continuous assessment (20%
coursework weight), and the result belongs in your gradebook space.

### Practice exercises

1. **(core)** Add a third implementation of the `TaskStore` seam from
   Worked Example 1: a **counting decorator** that wraps any other
   implementation, counts calls per method, and delegates. Print the
   counts after a run — this is Chapter 4's embedding payoff used for
   something real.
2. **(core)** Given one store type with read and write operations, write
   two consumers depending on two **different** small interfaces (one
   read-only, one write-only) so that neither consumer can call the
   other's half. State which methods each interface carries and why.
3. **(stretch)** Demonstrate "accept interfaces, return concrete types"
   from the caller's side: a constructor returning the concrete store,
   with callers assigning to interface variables at the points where
   they need the abstraction. Comment on what the concrete return buys
   the caller that an interface return would not.

### Common errors and pitfalls

- **Splitting without a consumer in mind.** Role interfaces named after
  the implementer's internals (`SaverToDisk`, `LoaderFromMemory`) have
  the coupling exactly backwards. Roles are named from the caller's
  side: `Adder`, `Lister`, `TaskStore`.
- **One interface per type, kept "just in case".** The case never comes;
  the maintenance is forever. Add the interface when the second consumer
  or implementation is real, or a boundary demands it — Sessions 1–5 all
  show boundaries that do.
- **Declaring the interface where the tests live only.** Test doubles are
  a genuine consumer, and GO104 will lean on them — but an interface
  that **only** tests use, declared only for testability theatre, with
  production wired to concretes elsewhere, splits the design in two.
  If the double matters, production code goes through the same seam.
- **Changing behaviour during the redesign.** The workshop's whole
  discipline is "seam first, behaviour identical." A redesign that also
  "fixes a few things" destroys its own evidence that the seam is safe.


> ***Watch out.***
>
> 
>   The clinic's questions are ordered deliberately. Most failed redesigns
>   start at question 2 (methods) while the interface is still in the
>   wrong home (question 1), and end up with a **smaller** interface that is
>   just as coupled. Home first, then shape, then traffic, then the
>   second-implementation test.
> 


### Summary

Week 1's chapters compress into four clinic questions — home, shape,
traffic, second implementation — and one falsification habit: an
interface is a claim that substitution is possible, and the claim is
only believed once the second implementation exists and the outputs
match byte for byte. The project in Block 4 and the doubles in GO104
both cash the cheque this week writes.


> ***Key points.***
>
> 
>   - Clinic order: who declares it → which callers need which methods →
>     what crosses it → what a second implementation requires.
>   - Anti-patterns: fat interfaces, producer-declared interfaces,
>     interface pollution, returned interfaces.
>   - Identical consumer output over two implementations is the interface
>     earning its keep.
>   - Small role interfaces make tiny, honest test doubles possible.
> 


### Recommended videos

- **Go Proverbs** — Rob Pike, ≈22 min (revisit from Chapter 1).
  https://www.youtube.com/watch?v=PAAkCSZUG1c — Second viewing, new
  ears: "accept interfaces, return structs", "the bigger the interface,
  the weaker the abstraction", and "don't design with interfaces,
  discover them" are the clinic's questions stated as aphorisms.

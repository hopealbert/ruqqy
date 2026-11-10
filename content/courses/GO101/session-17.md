## Chapter 17 — Collections of structs: slices and maps of domain data

**Objectives.** Design the project's storage two ways — a slice-backed store and a map-backed index — with deterministic iteration where it matters. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Two shapes, two trade-off profiles

The project needs to keep tasks and links in memory (files are Session 18). Two canonical shapes:

- **Slice-backed** (`[]Task`): insertion order preserved, iteration free and ordered, lookup by ID is a linear scan, deletion is a splice that shifts elements. Ideal when "list everything in order" is the main operation — which, for a CLI that prints lists, it is.
- **Map-backed** (`map[int]Task`): lookup/insert/delete by ID are direct; iteration order is random (Session 12), so **printing** requires collecting keys and sorting first; and map values are not addressable — updating a task means fetch → modify a copy → store back, or storing `*Task` values so mutation goes through the pointer.

Neither shape is "the right one"; the discipline is choosing by access pattern and writing the choice down. The reference project (Sessions 19–21) uses a slice-backed store for tasks (order matters, counts are small) and a map inside the shortener (code→link lookup is the hot path). Real backends make this same call at every scale; the vocabulary transfers directly.

#### The mutation idioms, precisely

Slice store operations:

- **Add:** `append` (Session 11 — keep the return value; the store keeps the slice header as a field and reassigns it).
- **Rename/update by index:** find the index, then `s.Tasks[i].Title = ...` — index access is addressable, so fields assign directly.
- **Remove:** `slices.Delete(s.Tasks, i, i+1)` or the manual append-splice; either way, elements after i shift down and backing arrays may still reference the removed value — a memory-hygiene detail the pitfalls revisit.
- **Find:** linear scan returning index, pointer (`&s.Tasks[i]` — Session 15's idiom), or (value, bool); pick one convention per store.

Map store operations:

- **Add:** `m[id] = task` — requires an initialised map (constructor's job).
- **Update:** `t := m[id]; t.Title = ...; m[id] = t` — the copy-out/copy-back dance; or store `*Task` and mutate through the pointer, accepting aliasing consequences (any holder of the pointer sees changes — sometimes the point, sometimes a bug).
- **Remove:** `delete(m, id)` — silent if absent.
- **Ordered print:** collect keys, `slices.Sort`, print in key order. Every time. No exceptions for "small" maps — small maps are where habits form.

#### Encapsulation: the store owns its slice

A store that hands out its internal slice invites callers to append, reorder and corrupt behind its back. The professional shape: the slice field is unexported; `All()` returns a clone (`slices.Clone`) or the store offers iteration helpers; `Find` returns a pointer **deliberately** or a copy **deliberately** — and the choice is documented, because each has consequences the caller must know.

### Worked examples

#### Example 17.1 — SliceStore

```go
// Example 17.1 — a slice-backed store: order preserved, updates by index.
package main

import (
	"fmt"
	"slices"
)

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

type Task struct {
	ID     int
	Title  string
	Status Status
}

// SliceStore keeps tasks in insertion order.
type SliceStore struct {
	tasks []Task // unexported: the store owns its slice
	next  int
}

func (s *SliceStore) Add(title string) Task {
	s.next++
	t := Task{ID: s.next, Title: title, Status: StatusPending}
	s.tasks = append(s.tasks, t)
	return t
}

// Find returns a pointer INTO the store (shared mutation, deliberate)
// or nil when the ID is unknown.
func (s *SliceStore) Find(id int) *Task {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			return &s.tasks[i]
		}
	}
	return nil
}

// Rename goes through an index, not a range copy (Session 10's trap).
func (s *SliceStore) Rename(id int, title string) bool {
	if t := s.Find(id); t != nil {
		t.Title = title
		return true
	}
	return false
}

// All returns a CLONE: callers may sort or mutate it freely.
func (s *SliceStore) All() []Task { return slices.Clone(s.tasks) }

func main() {
	var s SliceStore
	s.Add("write report")
	s.Add("deploy service")
	s.Rename(1, "write final report")
	for _, t := range s.All() {
		fmt.Println(t.ID, t.Title)
	}
}
```

Output:

```text
1 write final report
2 deploy service
```

#### Example 17.2 — MapStore with deterministic output

```go
// Example 17.2 — a map-backed store: direct lookup, sorted iteration.
package main

import (
	"fmt"
	"slices"
)

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

type Task struct {
	ID     int
	Title  string
	Status Status
}

// MapStore indexes tasks by ID. Values are stored as Task (not *Task):
// updates copy out, modify, and store back.
type MapStore struct {
	byID map[int]Task
	next int
}

func NewMapStore() *MapStore {
	return &MapStore{byID: make(map[int]Task)} // initialise or writes panic
}

func (s *MapStore) Add(title string) Task {
	s.next++
	t := Task{ID: s.next, Title: title, Status: StatusPending}
	s.byID[t.ID] = t
	return t
}

func (s *MapStore) Rename(id int, title string) bool {
	t, ok := s.byID[id] // comma-ok presence test
	if !ok {
		return false
	}
	t.Title = title
	s.byID[id] = t // store the modified copy back
	return true
}

// IDs returns the keys in ascending order: deterministic iteration
// is ALWAYS built, never assumed.
func (s *MapStore) IDs() []int {
	ids := make([]int, 0, len(s.byID))
	for id := range s.byID {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func main() {
	s := NewMapStore()
	s.Add("deploy service")
	s.Add("write report")
	s.Rename(2, "write final report")
	for _, id := range s.IDs() {
		fmt.Println(id, s.byID[id].Title)
	}
}
```

Output:

```text
1 deploy service
2 write final report
```

Note the constructor: `NewMapStore` exists because the zero value (`byID` nil) **cannot accept writes** — Session 14's rule in action: `New` earns its existence by guaranteeing the initialised map.

### Guided lab

1. Implement both stores with the full operation set (Add, Find, Rename, Remove, All/IDs). Then write a ten-line comparison in your notes: operation-by-operation costs and code shape, ending with a justified pick for the task manager and for the shortener index. 

> ***Guided lab.***
>
> Expected: your pick matches the access pattern argument (order + listing vs point lookup), not a blanket preference.


2. Remove from a slice store three ways (manual splice, `slices.Delete`, build-a-new-slice filter) and inspect the backing array afterwards via a longer view where possible; meet the stale-element effect and note how `slices.Delete` in newer Go zeroes the tail (read its doc with `go doc slices.Delete`).
3. Deliberately break encapsulation: add a method returning the internal slice itself, mutate it from `main`, and observe the store's invariants shatter. Then restore the clone and write the rule in your notes.

### Practice exercises

- **Exercise 17.1 (core).** Complete `SliceStore.Remove(id) bool` with `slices.Delete`; prove order of survivors is preserved.
- **Exercise 17.2 (core).** In `MapStore`, add `Remove(id) bool` that reports whether anything was removed (comma-ok first — `delete` alone cannot tell you).
- **Exercise 17.3 (core).** A `Pending()` filter on either store returning only pending tasks as a fresh slice.
- **Exercise 17.4 (stretch).** Convert: build a `MapStore` from a `SliceStore`'s contents and back, losing nothing; in a comment, state what each direction must be careful about (order, initialisation).

Solutions are in the appendix (Appendix A, Chapter 17).

### Common errors and pitfalls

- **Mutating the range variable expecting the store to change.** Session 10's copy trap, now with real stakes. Index or pointer — never the copy.
- **Printing a map store by ranging it.** Output order changes run to run; users and tests notice. Sort keys.
- *Forgetting `make` in the map store.* First `Add` panics. Constructors exist to make this impossible; direct struct literals of `MapStore` from other packages are prevented by the unexported field — use that.
- **Returning the internal slice.** Callers append/reorder and the store's invariants (IDs sorted by insertion, `next` consistency) break silently. Clone on the way out.

### Session summary

Slice stores preserve order and iterate naturally; map stores look up directly and must work for their order. Updates go through indexes or copy-out/copy-back; encapsulation means unexported fields and clones at the boundary; constructors guarantee initialised maps.


> ***Key points.***
>
> 
> - Choose the shape by access pattern; write the reason down.
> - Slice remove = splice/Delete; map update = copy out, modify, store back.
> - Deterministic printing from a map = sorted keys, always.
> - A store owns its collection: unexported fields, clones out.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapters at 2:37:16 (maps) and 57:16 (arrays & slices) are the two halves of this session; watch both with the two stores side by side.
- **Go Tutorial #13 | A list that grows: Go slices** — SyntaxPilot — https://www.youtube.com/watch?v=vO7BDqLtk1k — ≈12 min; the growing-list mechanics under SliceStore.Add.

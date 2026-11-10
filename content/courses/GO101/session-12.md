## Chapter 12 — Maps

**Objectives.** Use maps for counting, grouping and indexing; test presence with the comma-ok idiom; state clearly which map operations are safe on a nil map — and which one panics. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### What a map is

A `map[K]V` is Go's hash table: keys of any **comparable** type (numbers, strings, bools, structs of comparable fields, and so on — slices and maps themselves cannot be keys), values of any type. Reading a missing key is not an error: it returns the value type's **zero value**. That single design decision creates both the counting idiom and the presence problem:

```go
counts[word]++ // safe even the first time: missing reads as 0
```

— but it also means a plain read cannot distinguish "absent" from "present with zero value". The **comma-ok idiom** can:

```go
v, ok := m[key] // ok reports presence; v is the zero value if absent
```

When presence matters — configuration, caches, indexes — comma-ok is the only correct read. When only the value matters (counts, defaults), the plain read's zero-value behaviour is a feature.

#### nil maps: reads safe, writes panic

A declared-but-unmade map (`var m map[string]int`) is nil: len 0, rangeable (zero iterations), and **readable** — lookups return zero values, comma-ok returns false. But **writing** to it panics: `panic: assignment to entry in nil map`. Initialise with `make` or a literal before the first write. This asymmetry bites every Go programmer exactly once; the lab makes your once happen in controlled conditions.

#### Order, mutation, membership tools

- **Iteration order is deliberately random.** Go randomises map iteration so code cannot secretly depend on order — which means any output built by ranging a map must sort keys first when order matters (Reports! Session 17 uses this constantly).
- `delete(m, k)` removes a key and is a no-op (not an error) when the key is absent. `clear(m)` empties a map in place.
- Maps are **reference-like**: assigning a map copies the header, not the entries — two variables see the same table. A map parameter is therefore how functions share mutable lookup state (Sessions 17, 20–21 build the project's stores on this).
- Maps are **not safe for concurrent use** — one sentence now; GO104 gives it the chapter it deserves.

#### The working patterns

Counting (`m[x]++`), grouping (`map[K][]V` with append), indexing (build once, look up many), set emulation (`map[K]bool` or the crisper `map[K]struct{}` — struct{} occupies no space), and defaults-via-comma-ok. Every one appears in this session's examples or the project.

### Worked examples

#### Example 12.1 — Counting, and knowing whether a key exists

```go
// Example 12.1 — counting with the zero-value read; comma-ok for presence.
package main

import "fmt"

func main() {
	freq := make(map[string]int)
	for _, w := range []string{"go", "cli", "go", "store", "go", "cli"} {
		freq[w]++ // a missing key reads as 0: the counting idiom
	}
	fmt.Println("freq:", freq)

	// The zero-value ambiguity: is "rust" absent, or present with 0?
	fmt.Println("plain read of missing key:", freq["rust"])

	n, ok := freq["go"]
	fmt.Println("comma-ok go:  ", n, ok)
	n, ok = freq["rust"]
	fmt.Println("comma-ok rust:", n, ok)
}
```

Output (the map's print order varies between runs — see the pitfalls):

```text
freq: map[cli:2 go:3 store:1]
plain read of missing key: 0
comma-ok go:   3 true
comma-ok rust: 0 false
```

#### Example 12.2 — Grouping into map-of-slices

```go
// Example 12.2 — grouping: a map whose values are slices, built by append.
package main

import (
	"fmt"
	"sort"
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

func groupByStatus(tasks []Task) map[Status][]Task {
	groups := make(map[Status][]Task)
	for _, t := range tasks {
		groups[t.Status] = append(groups[t.Status], t)
	}
	return groups
}

func main() {
	tasks := []Task{
		{1, "write", StatusDone},
		{2, "deploy", StatusPending},
		{3, "review", StatusPending},
		{4, "test", StatusActive},
	}
	groups := groupByStatus(tasks)

	// Print in a FIXED order: iterate the statuses, not the map.
	for st := StatusPending; st <= StatusDone; st++ {
		titles := []string{}
		for _, t := range groups[st] {
			titles = append(titles, t.Title)
		}
		sort.Strings(titles)
		fmt.Printf("status %d: %v\n", st, titles)
	}
}
```

Output:

```text
status 0: [deploy review]
status 1: [test]
status 2: [write]
```

Notice the append-into-map-value line: `groups[t.Status] = append(groups[t.Status], t)` works because the missing key reads as a nil slice, and nil slices accept append (Session 10). Two zero-value guarantees compose into the grouping idiom.

#### Example 12.3 — The nil map, read safely and written fatally

```go
// Example 12.3 — a nil map reads fine and refuses writes, loudly.
package main

import "fmt"

func main() {
	var counts map[string]int // nil: no make, no literal

	fmt.Println("len:", len(counts))
	v, ok := counts["go"] // reads are perfectly safe
	fmt.Println("read:", v, ok)

	counts["go"] = 1 // PANIC: assignment to entry in nil map
	fmt.Println("never reached")
}
```

Real output:

```text
len: 0
read: 0 false
panic: assignment to entry in nil map

(program exits with status 2; a goroutine stack trace follows)
```

The panic message is worth meeting here, calmly, rather than in production. The fix is one word: `counts := make(map[string]int)`.

### Guided lab

1. Build the project's index pattern: from a slice of (ID, title) records, construct `map[int]string`; look up a present ID, an absent ID with comma-ok, and an absent ID without — and write one sentence on when each read is the right one.
2. Nil-map drill: reproduce Example 12.3, then fix it with `make`; then fix it again in a second version using a literal with initial entries. 

> ***Guided lab.***
>
> Expected: two working versions; the panic version kept in your notes with the exact message.


3. Deterministic output drill: range a map directly into prints three runs in a row; observe order changes; then collect keys, sort, and print by key — stable across runs. 

> ***Guided lab.***
>
> Expected: the sorted version's output is byte-identical across three runs; the ranged version is not.


### Practice exercises

- **Exercise 12.1 (core).** A set with `map[string]struct{}`: add three names, test membership of a present and an absent name via comma-ok.
- **Exercise 12.2 (core).** Group numbers by parity into `map[string][]int` ("even"/"odd") and print both groups sorted.
- **Exercise 12.3 (core).** `delete` and `clear` drills: build a map, delete a present and an absent key, print `len` after each, then `clear` and print again.
- **Exercise 12.4 (stretch).** Merge two frequency maps into a third (summing counts) without mutating either input — and prove the inputs are unchanged by printing them afterwards.

Solutions are in the appendix (Appendix A, Chapter 12).

### Common errors and pitfalls

- **Writing to a nil map.** The panic message tells you exactly what happened; the cause is a missing `make`. Functions that accept maps and write to them should document whether they expect an initialised map — better, initialise inside constructors (Session 17's stores do).
- **Ranging a map straight into output.** Random order makes reports, tests and diffs flaky. Sort keys, or iterate a known ordered list of keys (Example 12.2).
- **Treating a plain read as a presence test.** `if m[k] == 0` cannot tell absent from zero. When presence is the question, comma-ok is the answer.
- **Expecting maps to be copied by assignment.** `m2 := m` shares the table; mutations through one are visible in the other. Copy entries into a fresh map when independence is required (Exercise 12.4).

### Session summary

Maps give O(1)-style lookup with zero-value reads: counting for free, grouping by append, presence only via comma-ok. Nil maps read safely and panic on write. Iteration order is random by design — sort for output.


> ***Key points.***
>
> 
> - Missing key = zero value. Presence = comma-ok. Never confuse the two.
> - `var m map[K]V` is readable, rangeable, and unwritable until `make`/literal.
> - `delete` is safe on absent keys; `clear` empties in place.
> - Maps share on assignment; iteration order is random — sort keys for output.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 2:37:16 (maps and data structures) works maps inside a CLI-shaped example.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 2:17:20 (maps and structs) introduces maps alongside the struct work of the next session.

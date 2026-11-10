## Chapter 15 — Pointers I: addresses and indirection

**Objectives.** Use `&` and `*` fluently: mutate through pointers, return pointers from find-style functions, and apply nil discipline. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### What a pointer is (and is not)

A pointer holds the memory address of a value. `&x` takes the address of `x`; `*p` dereferences — follows — the pointer to the value. The type `*Task` is read "pointer to Task". That is nearly the whole mechanism, because Go strips away the parts that made pointers dangerous elsewhere:

- **No pointer arithmetic.** You cannot add to a pointer or walk memory with it. Addresses are for identity and indirection, never navigation. (The `unsafe` package can; this programme never does.)
- **No manual memory management.** Taking an address never obliges you to free anything; the garbage collector (Session 16) owns lifetime.
- **No dangling pointers from returning locals.** Returning `&local` is safe and idiomatic — the compiler arranges for the value to live as long as it is reachable (escape analysis, Session 16).

What pointers are **for** in Go, in order of frequency: (1) letting a function or method mutate a caller's value (Session 14's pointer receivers are this); (2) expressing absence or optionality — a `*Task` can be nil, a `Task` cannot; (3) sharing one large value instead of copying it (Session 16 weighs when size justifies this); (4) identity — two pointers can be recognised as pointing at the **same** value with `p == q`.

#### Nil discipline

The zero value of a pointer is `nil`, and dereferencing nil panics (`invalid memory address or nil pointer dereference` — you will meet the full message in Session 22's drills). Discipline is simple: a function returning `*T` documents whether nil is a possible, meaningful result (find functions: yes — "not found"); every receiver of a possibly-nil pointer checks before dereferencing; methods on pointer receivers decide explicitly whether nil receivers are legal for them. Field access through a pointer auto-dereferences (`p.Title` means `(*p).Title`) — convenient, and it means a nil `p` panics at the field access, not before.

`new(T)` allocates a zero `T` and returns its pointer; composite literals (`&Task{...}`) are the more common modern spelling when you have values to set.

#### Functions: by value, by pointer

Passing a value copies it (Session 13). Passing a pointer copies the **pointer** — the pointee is shared. The decision a function makes is about **semantics** first: "do I own a copy, or am I looking at your value?" Find-style functions return pointers when the caller should mutate the found item in place (Example 15.2) — and return a value plus `bool` when a snapshot is safer. Both patterns exist in the project; Session 17 fixes which the store uses and why.

### Worked examples

#### Example 15.1 — Mutation through a pointer

```go
// Example 15.1 — by value versus by pointer: only one of these sticks.
package main

import "fmt"

func doubleByValue(n int) int { return n * 2 } // returns a NEW number

func doubleByPointer(n *int) { *n *= 2 } // mutates the caller's variable

func main() {
	x := 21
	fmt.Println("by value returns:", doubleByValue(x), "| x still:", x)

	doubleByPointer(&x)
	fmt.Println("after doubleByPointer, x:", x)

	p := &x // p holds x's address; its type is *int
	fmt.Println("address:", p, "| through pointer:", *p)
}
```

Output (the address is real and differs on every run — its **form** is the lesson):

```text
by value returns: 42 | x still: 21
after doubleByPointer, x: 42
address: 0xc000096020 | through pointer: 42
```

#### Example 15.2 — Find returns a pointer, or nil

```go
// Example 15.2 — find returns *Task so callers can mutate in place,
// and nil when there is nothing to find.
package main

import "fmt"

type Task struct {
	ID    int
	Title string
	Done  bool
}

func find(tasks []Task, id int) *Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i] // address of the ELEMENT, not the loop copy
		}
	}
	return nil
}

func main() {
	tasks := []Task{{1, "write", false}, {2, "deploy", false}}

	if t := find(tasks, 2); t != nil {
		t.Done = true // mutates the slice's element
	}
	fmt.Println("tasks:", tasks)

	fmt.Println("missing:", find(tasks, 99)) // nil — and safe, unprinted deref avoided
}
```

Output:

```text
tasks: [{1 write false} {2 deploy true}]
missing: <nil>
```

The load-bearing line is `return &tasks[i]`: taking the address of the **element** (via index) — not of the range variable, which would hand back a pointer to a per-iteration copy and mutations would vanish, the Session 10 trap wearing a pointer costume.

### Guided lab

1. Write swap two ways: `swapValues(a, b int) (int, int)` returning the pair, and `swapPointers(a, b *int)` mutating in place. In your notes: which would the project use for IDs in a slice, and why is indexing the slice better than either?
2. Find-and-mutate against the real domain: implement `find` for `[]Task` by ID, mark the found task done through the pointer, print the slice. Then look up a missing ID and print the result guarded by a nil check. 

> ***Guided lab.***
>
> Expected: the mutation persists in the slice; the missing lookup prints a nil pointer and no dereference is attempted.


3. Nil drills: declare a `*Task` without initialising, print it, then compare it to nil, then (in a scratch copy) dereference it and read the panic message in full — file it away for Session 22.

### Practice exercises

- **Exercise 15.1 (core).** `increment(p *int)` and a `main` that proves the caller's variable changed; also print the pointer and the pointee.
- **Exercise 15.2 (core).** Find-by-title in a `[]Task` returning `*Task`; mutate `Status` through it; handle the nil case with comma-ok style discipline (a boolean-returning variant is acceptable — state the trade-off in a comment).
- **Exercise 15.3 (core).** `new(Task)` versus `&Task{}`: produce the same task both ways, print both, and comment on when each spelling is chosen.
- **Exercise 15.4 (stretch).** A `*int` chain: build `x`, `p := &x`, and a function taking `**int` that sets `x` through two dereferences; print before/after. In a comment: why real code almost never needs `**T`.

Solutions are in the appendix (Appendix A, Chapter 15).

### Common errors and pitfalls

- **Taking the address of the range variable.** `for _, t := range tasks { return &t }` points at a copy. Index the slice and take the element's address (Example 15.2).
- **Dereferencing without a nil check.** Find functions, map lookups returning pointers, optional fields: if nil is a possible value, the check is not optional. The panic message (Session 22) names the line.
- **Pointers for performance, reflexively.** For small values, copying is cheap and cache-friendly; indirection costs. Pointers are chosen for **semantics** (mutation, absence, identity) first — Session 16 adds the size lens.
- **Comparing pointers when you meant values.** `p == q` asks "same object?", not "equal contents?". Dereference and compare values when contents are the question (structs compare with `==` directly — Session 13).

### Session summary

Pointers in Go are addresses without arithmetic or manual lifetime: `&` takes, `*` follows, nil is the zero value and is checked, never dereferenced. Functions take pointers to mutate, return pointers to share mutable finds, and the element-address idiom (`&tasks[i]`) is the correct way to point into a slice.


> ***Key points.***
>
> 
> - `&x` address-of; `*p` dereference; `*T` the type. No pointer arithmetic, ever.
> - Returning `&local` is safe — the compiler extends the value's life.
> - Nil is a value with meaning ("not found", "absent") — check before use.
> - `&tasks[i]`, never `&` of the range variable.
> 


### Recommended videos

- **Go Pointers: Only What you Need to Know** — Golang for Devs — https://www.youtube.com/watch?v=zXzUgJtLT1M — ≈5 min. Exactly this session's scope, tightly presented (heap escaping at 3:34 previews Session 16).
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 4:03:57 (pointers) is the longer treatment.

## Chapter 16 — Pointers II and memory-model basics

**Objectives.** Explain at mechanism level where values live and why; predict escape-analysis verdicts for simple functions; make copy-versus-pointer decisions by size and semantics. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Two places values live

The **stack** is per-goroutine scratch space: frames are pushed and popped with calls, allocation is essentially free, and a value dies with its frame. The **heap** is the shared space for values that must outlive the frame that created them; heap allocations are found later by the garbage collector, and they cost — in allocation work, in GC work, and in cache locality.

Novices from C-family languages often arrive with manual instincts ("returning a local's address is a bug"). In Go the compiler decides placement, and its analysis has a name: **escape analysis**. When a value's lifetime or sharing cannot be proven to end with its frame, the value **escapes to the heap**. Classic escape triggers:

- Returning a pointer to a local (the value must outlive the call).
- Storing a value into a heap-held structure, or sending it somewhere the compiler cannot track.
- A value too large for the stack.
- Interface conversions in some cases (the compiler cannot always prove the concrete type's size — GO103 will meet this again).

When none apply — a local used only inside its function — the value stays on the stack and costs nothing extra. The slogan: **write natural code; the compiler moves what must move.**

#### Reading the compiler's verdicts

`go build -gcflags='-m'` prints escape decisions: `can inline`, `moved to heap`, `escapes to heap`, with file:line for every verdict (Example 16.1 shows real output). Profiling and optimisation are later courses' craft (GO204); this session's skill is **literacy**: given a small function, predict "stack or heap?" and verify. The predictions matter because pointer-versus-value choices you make in APIs (Sessions 14–15) influence what escapes — an API returning pointers forces heap residency on every caller.

#### Garbage collection, in one paragraph

Go's collector is a concurrent mark-and-sweep that runs alongside your program, tuned for low pause times rather than maximum throughput. You never free memory manually; you influence cost by **allocating less** and by keeping data structures compact and pointer-light where it counts. Knobs (`GOGC`, `GOMEMLIMIT`) and tuning are operations topics for GO204/GO205. Honest label: this session teaches the placement model and its literacy, not GC tuning.

#### Value or pointer, with the size lens added

Session 14/15 rules were semantic: mutators take pointers; absence is a pointer; identity is a pointer. Size adds a tiebreaker: passing a 200-byte struct by value copies 200 bytes per call — usually still fine, occasionally hot. Passing a 16-byte struct by pointer to "save copying" can **cost** more: it forces escape and a GC-tracked indirection. Default: small values by value; large structs and anything mutated or shared, by pointer; measure before micro-optimising (GO204).

### Worked examples

#### Example 16.1 — Escape verdicts, predicted then read

```go
// Example 16.1 — escape analysis made visible. Build this file with:
//
//	go build -gcflags='-m' .
//
// and the compiler explains, function by function, what moved to the heap
// and why. The learner's annotated output is the lab deliverable.
package main

import "fmt"

// staysOnStack: the value never leaves the function, so the compiler
// is free to keep it on the stack.
func staysOnStack() int {
	x := 40
	return x + 2 // the int itself (a copy) leaves, not its address
}

// escapesToHeap: the address leaves the function, so the value must
// outlive the stack frame: it escapes to the heap.
func escapesToHeap() *int {
	x := 42
	return &x
}

func main() {
	fmt.Println(staysOnStack(), *escapesToHeap())
}
```

Real compiler output (abridged to the lines this session teaches you to read):

```text
ex1/main.go:13:6: can inline staysOnStack
ex1/main.go:21:2: moved to heap: x
```

and the run prints `42 42`. The second verdict is the one to internalise: the `x` in `escapesToHeap` — **moved to heap** — because its address escaped. (`staysOnStack` is small enough to be inlined into `main`, the compiler's other everyday optimisation; the full output also notes that the returned pointer itself "escapes to heap" where `main` dereferences it.)

#### Example 16.2 — When size makes the choice

```go
// Example 16.2 — size changes the copy/pointer calculus.
package main

import (
	"fmt"
	"unsafe"
)

// Big is deliberately bulky: ten int64 fields = 80 bytes.
type Big struct {
	Vals [10]int64
}

func sumByValue(b Big) int64 { // copies 80 bytes per call
	var s int64
	for _, v := range b.Vals {
		s += v
	}
	return s
}

func sumByPointer(b *Big) int64 { // copies an 8-byte pointer
	var s int64
	for _, v := range b.Vals {
		s += v
	}
	return s
}

func main() {
	b := Big{Vals: [10]int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
	fmt.Println("unsafe.Sizeof(Big):", unsafe.Sizeof(b))
	fmt.Println("by value:  ", sumByValue(b))
	fmt.Println("by pointer:", sumByPointer(&b))
}
```

Output:

```text
unsafe.Sizeof(Big): 80
by value:   55
by pointer: 55
```

Same answer, different mechanics: the by-value call duplicated 80 bytes; the by-pointer call passed 8. `unsafe.Sizeof` is used here only as a measuring instrument (reading sizes is its safe party trick; the rest of `unsafe` stays out of this programme). The decision is rarely dramatic at this scale — which is precisely the point: reach for pointers when **semantics** demand, and let size break ties, not make policy.

### Guided lab

1. Prediction drills: for three given functions — returns a local by value; returns `&local`; stores a local into a package-level slice — write stack/heap predictions, then compile with `-gcflags='-m'` and reconcile. 

> ***Guided lab.***
>
> Expected: your predictions match the compiler's `moved to heap` lines; any miss gets a one-sentence explanation in your notes.


2. Take a type you designed (from Session 13's lab) and size it with `unsafe.Sizeof`; state, with the size as evidence, your copy-versus-pointer default for its methods.
3. Read a slightly larger `-m` output (the reference project from Sessions 19–21, or a provided file) and highlight every heap verdict; group them by trigger from the theory list.

### Practice exercises

- **Exercise 16.1 (core).** Two functions — one returning an int, one returning `*int` — with your predicted verdicts in comments; verify by building with `-gcflags='-m'` and paste the actual verdict lines into a comment marked VERIFIED.
- **Exercise 16.2 (core).** Compute `unsafe.Sizeof` for `Task` and `Link` and justify, in comments citing the sizes, the receiver choices Sessions 14 made.
- **Exercise 16.3 (core).** Show the same computation by value and by pointer over a 64-byte struct; print both results and the two copy costs in a comment.
- **Exercise 16.4 (stretch).** Make a value escape **without** returning its pointer (store it in a package-level variable) and capture the compiler's verdict line; explain the trigger in one sentence.

Solutions are in the appendix (Appendix A, Chapter 16).

### Common errors and pitfalls

- **"Returning a local's address is a bug"** (C instinct). In Go it is safe and idiomatic; escape analysis exists precisely to make it so.
- **Pointer-everything "for performance".** Pointers force heap residency and GC scanning; value copies of small structs are frequently the faster design. Semantics first, size as tiebreaker, measurement as arbiter (GO204).
- *Reading `-m` output as gospel beyond the simple cases.** Inlining and interface conversions shift verdicts between Go versions; use the output to understand **your* hot paths, not to memorise trivia.
- **Huge values on the stack by accident:** giant arrays as locals (`var buf [1 << 20]byte` used fleetingly) can overflow goroutine stacks in deep recursion — another reason big buffers live behind pointers or in dedicated allocations. Awareness suffices here.

### Session summary

Values live on the stack when the compiler can prove their life ends with the frame, and escape to the heap when it cannot — returning addresses is the everyday trigger, and `-gcflags='-m'` shows every verdict. GC reclaims the heap concurrently; your lever is allocating sensibly, with pointer decisions made on semantics first and size second.


> ***Key points.***
>
> 
> - Escape analysis decides placement; you influence it through API shape.
> - Returning `&local` is safe: the value moves to the heap, the compiler says so in `-m` output.
> - Heap = GC cost. Stack = free. Allocate less to pay less.
> - Small by value, large/mutated/shared by pointer; measure before optimising.
> 


### Recommended videos

- **Garbage Collection, Explained: C, C++, Python, Java and Go** — Kernel Kafe — https://www.youtube.com/watch?v=LcwTBfNvlNA — 11 min; the Go section starts at 7:19 and answers "what does Go actually sacrifice for those short pauses?" Honestly labelled: the pre-7:19 sections are about other languages and are context, not course content.
- **Go Pointers: Only What you Need to Know** — Golang for Devs — https://www.youtube.com/watch?v=zXzUgJtLT1M — the segment at 3:34 (heap escaping) is this session in miniature.

## Chapter 2 — Interface values under the hood

**Objectives.** By the end of this session you can: state what an interface
value physically holds; trace how a method call through an interface is
dispatched; predict — before running — whether a given interface value is
`== nil`; and diagnose and fix the typed-nil trap in both of its common
forms.

**Time budget.** Theory 45 minutes · hands-on 75 minutes.

### Theory

#### Two words: a type and a value

An interface value is a pair:

```
┌─────────────────────┬─────────────────────┐
│  dynamic type       │  dynamic value      │
│  (which concrete    │  (the data itself,  │
│   type is inside)   │   often a pointer)  │
└─────────────────────┴─────────────────────┘
```
**(diagram)**

The first word says which concrete type the value currently holds; the
second holds the data. (In the current implementation the first word
points to an **itab** — a small table pairing the interface type with the
concrete type and listing the function addresses for the interface's
methods. You do not need the itab's name to use interfaces well; you need
the pair model, because every surprise in this chapter is the pair model
in disguise.)

A method call through an interface is therefore indirect: the runtime
reads the type word, finds that type's implementation of the method in
the table, and calls it with the value word as the receiver. Two
consequences worth internalising:

- **Dispatch is dynamic.** The same call site runs different code depending
  on what is inside the interface at that moment. This is polymorphism,
  Go-style: no classes, no vtables in your source, but the same
  mechanism.
- **The concrete value is what it is.** If the value word holds a pointer,
  the method receives that pointer. If it holds a copyable value, the
  method receives the value. Interfaces do not add a layer of copying or
  referencing beyond what you put in.

#### nil, precisely

An interface value is `nil` only when **both** words are empty. Assign a
typed nil pointer to an interface and you fill the type word while
leaving the value word nil — the pair is not empty, so the interface is
not nil:

```go
var p *StoreError      // nil pointer, no interface involved
var err error = p      // err's type word: *StoreError; value word: nil
fmt.Println(err == nil) // false
```
**(fragment)**

This is the single most consequential fact about Go interfaces. It is
not an edge case bolted onto the language; it is the pair model applied
consistently, and it produces the typed-nil trap of Worked Example 2 —
a bug that has shipped in a great deal of production Go, usually inside
an `error` return exactly like the one this course's project will grow.

#### Comparing interfaces

Interface values are comparable with `==` and `!=`: two interfaces are
equal when both words match — same dynamic type, and dynamic values
equal by that type's own equality. Two nil interfaces are equal. Two
interfaces holding distinct pointers to identical structs are **not**
equal (pointers compare by address). And there is a trapdoor: if the
dynamic type is not comparable (a slice, map, or function, for instance),
comparing panics at run time with a `comparing uncomparable type`
runtime error. The compiler cannot save you, because it does not know
what will be inside the interface. Moral: reach for `==` on interfaces
deliberately — the `err == nil` check is the idiomatic use, and
Example 1 shows the rest.

#### The zero value of an interface type

`var s Store` declares an interface holding nothing: both words empty,
`s == nil` true. Calling a method on it panics — there is no type, hence
no implementation, to dispatch to. A nil interface is a valid state to
**hold and test**, never to call through. This is why functions that return
interfaces must return either a real implementation or untyped `nil`,
never a typed nil — the distinction is invisible in the signature and
total in the behaviour.

### Worked example 1 — anatomy, printed

Predict each line before you run it. If your prediction differs, the pair
model — not the program — is what to revisit.

```go
// Chapter 2, Example 1: an interface value is a pair —
// (dynamic type, dynamic value). Print both halves and the nil rules
// become obvious.
package main

import "fmt"

type StoreError struct{ Op string }

func (e *StoreError) Error() string { return "store error during " + e.Op }

func main() {
	// A nil interface: neither half is set.
	var err error
	fmt.Printf("nil interface:  type=%T value=%v isNil=%v\n", err, err, err == nil)

	// A typed nil: the type half is set, the value half is nil.
	var se *StoreError // nil pointer
	err = se           // now err holds (*StoreError)(nil)
	fmt.Printf("typed nil:      type=%T value=%v isNil=%v\n", err, err, err == nil)

	// A fully populated interface value.
	err = &StoreError{Op: "save"}
	fmt.Printf("real value:     type=%T value=%v isNil=%v\n", err, err, err == nil)

	// Interfaces are comparable when their dynamic values are.
	var a, b error
	fmt.Println("two nil interfaces equal:", a == b)
	a = &StoreError{Op: "save"}
	b = &StoreError{Op: "save"}
	fmt.Println("two distinct pointers equal:", a == b) // different addresses
	b = a
	fmt.Println("same pointer equal:", a == b)
}
```

Output:

```
nil interface:  type=<nil> value=<nil> isNil=true
typed nil:      type=*main.StoreError value=<nil> isNil=false
real value:     type=*main.StoreError value=store error during save isNil=false
two nil interfaces equal: true
two distinct pointers equal: false
same pointer equal: true
```

`%T` prints the type word; `%v` prints the value word (through the
`Error()` method here). The typed-nil line deserves a slow read:
`value=<nil>` and `isNil=false` coexist because they describe different
halves of the pair. Every typed-nil bug report ever filed reduces to
that line.

### Worked example 2 — the trap, live

This program is deliberately broken. It compiles, vets clean, and lies:

```go
// Chapter 2, Example 2: the typed-nil trap, exactly as it ships in real
// code. save() reports failure when nothing went wrong.
package main

import "fmt"

// StoreError is a typed error carrying the failed operation.
type StoreError struct{ Op string }

func (e *StoreError) Error() string { return "store error during " + e.Op }

// save returns the concrete *StoreError type — this is the bug's seed.
// (Returning the error interface instead is fix #1, in Example 3.)
func save(ok bool) *StoreError {
	if !ok {
		return &StoreError{Op: "save"}
	}
	return nil // a nil *StoreError
}

func main() {
	// The caller stores the result in the error interface and tests it
	// the way every Go programmer is taught to.
	var err error = save(true) // success... supposedly

	fmt.Printf("type=%T value=%v\n", err, err)
	if err != nil {
		fmt.Println("caller reports: SAVE FAILED") // wrong — nothing failed
	} else {
		fmt.Println("caller reports: saved")
	}
}
```

Output:

```
type=*main.StoreError value=<nil>
caller reports: SAVE FAILED
```

Trace the values. `save(true)` returns `nil` — but a nil of type
`*StoreError`. The assignment to `err` boxes it: type word
`*StoreError`, value word nil. The test `err != nil` asks whether the
**interface** is empty; it is not. The function did its job perfectly and
the caller still reports disaster. Notice that neither side is "wrong"
in isolation: the bug lives in the conversion between them.

### Worked example 3 — two fixes

```go
// Chapter 2, Example 3: two correct fixes for the typed-nil trap.
//
// Fix 1 (shown): declare the function's return type as the error
// interface, so a nil return is a genuinely nil interface.
// Fix 2 (comment): if a signature must return the concrete type, callers
// must test the pointer, not an interface built from it.
package main

import "fmt"

type StoreError struct{ Op string }

func (e *StoreError) Error() string { return "store error during " + e.Op }

func save(ok bool) error { // <- the interface, not *StoreError
	if !ok {
		return &StoreError{Op: "save"}
	}
	return nil // untyped nil: both halves of the interface stay empty
}

func main() {
	err := save(true)
	fmt.Printf("success case: type=%T value=%v isNil=%v\n", err, err, err == nil)

	err = save(false)
	fmt.Printf("failure case: type=%T value=%v isNil=%v\n", err, err, err == nil)
	if err != nil {
		fmt.Println("caller reports:", err)
	}
}
```

Output:

```
success case: type=<nil> value=<nil> isNil=true
failure case: type=*main.StoreError value=store error during save isNil=false
caller reports: store error during save
```

**Fix 1** — the one to internalise — is to declare error-returning
functions with the `error` interface as the return type (which is why
the whole ecosystem does). Then `return nil` produces an empty pair and
every caller's test works. The concrete type only ever crosses into the
interface carrying a real value.

**Fix 2** applies when an API genuinely must return the concrete type: the
caller tests the pointer (`if serr != nil`) **before** it is ever widened
to an interface. The moment it widens, the information "this was a nil
pointer" is represented in the pair — and the standard test stops seeing
it. When you review other people's Go, a concrete error type in a
signature is a smell worth one question: where does this get widened?

### Guided lab — debug the trap, then predict

1. Type in Worked Example 2 exactly as printed and run it. Confirm the
   false failure report.
2. Before changing anything, add a line printing `%T` and `%#v` of the
   returned value **inside** `save`, and state in a comment what you expect
   each to show. Run and compare.


> ***Guided lab.***
>
> 
>   Inside `save`, the return value prints as `*main.StoreError` with a
>   nil value. If your prediction disagreed, re-read the pair model
>   section, then continue.
> 


3. Apply Fix 1 (change the signature to return `error`) and re-run: the
   caller now reports success.
4. Revert Fix 1 and apply Fix 2 instead: keep the concrete signature and
   test the `*StoreError` directly in `main` before any widening. Re-run:
   success again, by the other road.
5. Write the deliverable: 5–8 lines explaining why the original
   `err != nil` was true. Use the words "dynamic type" and "dynamic
   value" — if the explanation works without them, it is not finished.

### Practice exercises

1. **(core)** Write a program that assigns three values to an `error`
   variable in sequence — nothing, a nil `*Boom` pointer (define `Boom`
   with an `Error` method), and a real `*Boom` — printing `%T`, `%v`,
   and `== nil` for each. Write your predictions as comments first;
   the program is the check.
2. **(core)** Take a function `load(ok bool) *LoadError` with the
   typed-nil bug and fix it at the signature, so the caller's
   `err != nil` test tells the truth in both cases. Show both cases.
3. **(core)** Explore nil collections: show that appending to a nil slice
   works, reading a nil map works, and writing to a nil map panics
   (catch the panic with `recover` and print it).
4. **(stretch)** Define a `Counter` type whose `Value` method works on a
   nil receiver, returning 0. Call it through a nil `*Counter`. In a
   comment, state when a nil-receiver-tolerant method is a good design
   and when it is a smell.

### Common errors and pitfalls

- **Returning a concrete error type.** The root cause of the trap. Return
  `error`; keep concrete types for the values you construct.
- **Testing an interface against the wrong nil.** `if err != nil` tests
  the pair, never the pointer inside. By the time you have an interface,
  the pointer test is no longer available.
- *"It printed `<nil>` so it was nil."* `%v` prints the value word only.
  The type word needs `%T`. Both halves, every time you debug this class
  of problem.
- **Comparing interfaces holding uncomparable values.** `==` on two
  interfaces whose dynamic type is a slice or map panics at run time.
  Compare something about the values instead — or do not store
  uncomparable values where comparison is expected.
- **Calling methods on a nil interface.** `var s Store; s.List()` panics:
  no type word means nothing to dispatch to. Nil interfaces are for
  testing, not calling.


> ***Watch out.***
>
> 
>   The typed-nil trap survives code review because each line looks
>   correct in isolation. The defence is a habit, not vigilance: error
>   functions return the `error` interface, always, and any concrete
>   error type in a signature gets questioned on sight.
> 


### Summary

Interface values are pairs: a dynamic type and a dynamic value. Method
calls dispatch through the type. `nil` describes the pair, not the
contents — which is why a typed nil pointer makes a non-nil interface,
and why disciplined signatures (return the interface) make the whole
class of bug impossible.


> ***Key points.***
>
> 
>   - Interface value = (dynamic type, dynamic value).
>   - `err == nil` is true only when both halves are empty.
>   - A nil `*T` boxed into an interface is a non-nil interface.
>   - Fix at the signature: declare returns as the interface type.
>   - Debug with `%T` (type word) and `%v`/`%#v` (value word) together.
> 


### Recommended videos

- **GopherCon 2016: Understanding nil** — Francesc Campoy, ≈30 min.
  https://www.youtube.com/watch?v=ynoY2xz-F8s — The definitive tour of
  nil in Go; the interface sections expand this chapter's pair model,
  and the rest previews nil behaviour you will meet all programme long.

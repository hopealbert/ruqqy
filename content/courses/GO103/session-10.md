## Chapter 10 — Error-handling discipline and API boundaries

**Objectives.** By the end of this session you can: decide, per layer of a
program, whether an error is handled, wrapped, converted, or allowed to
become a panic; state where `panic` and `recover` are legitimate and
where they are not; translate errors at a package boundary so internals
stay changeable; and write a short boundary policy for a real package.

**Time budget.** Theory 45 minutes · hands-on 75 minutes.

### Theory

#### Handle an error once

Week 2's discipline compresses to one sentence: *an error is handled
exactly once** — logged **or** returned, decided **or* propagated, never
both, never neither. The double-handling failure is the common one in
real codebases because each author was being responsible: the store
logs the failure "for visibility", returns it; the service logs it
"for context", returns it; the CLI prints it. One failure, three
reports, and on-call learns to ignore all of them. The zero-handling
failure you met in Chapter 7 — the swallowed `_`. The rule's positive
form: a function that returns an error has **not** handled it and says
nothing about it; the function that handles it (prints, logs, converts
to an exit code or a user message) does not return it further. Handling
has one address in the program per failure, and in this course's CLI
that address is always the top level.

#### Panic: the legitimate cases, and recover's one home

Chapters 7–9 kept panic behind glass. Here is the full policy:

- **Legitimate panic:** programmer errors — violations of a function's
  stated contract by the **caller in the same codebase** (a negative
  capacity, an impossible enum value); and truly unrecoverable
  initialisation, where the process cannot start meaningfully at all
  (the `Must`-function pattern: `template.Must`, configuration that
  must parse for the program to exist). The audience of a panic is a
  developer, and its text should read like a bug report to one.
- **Never panic:** anything the outside world controls — user input,
  file contents, network answers, disk states. Those are values
  (Chapter 7), full stop.
- *`recover` has exactly one home:* at a process or API boundary, where
  it converts a bug's blast radius into an error value or a controlled
  shutdown — one request handler dying must not kill a server; one
  import job's panic must not kill the tool. Worked Example 2 shows the
  pattern. Recovering **inside** ordinary logic, as a control-flow
  mechanism, is exceptions re-invented badly: this course does not do
  it, and review should reject it on sight.

#### Boundaries: errors become contract

An error that crosses a package boundary is no longer an implementation
detail — it is part of that package's public contract, because callers
classify on it with `Is`/`As`. Two consequences follow.

First, **leaks are commitments.** If your store wraps and returns the
storage engine's internal error type, then every caller may come to
depend on it, and swapping the engine becomes a breaking change to
**your** package. The remedy is translation at the boundary: the API
layer catches internal causes, folds the ones it recognises into its
own public vocabulary (its sentinels and types), and lets the rest
through wrapped in its own context. Worked Example 1 is exactly this:
an unexported storage sentinel that callers can never see, translated
into a public `ErrNotFound` they can classify on forever.

Second, **stability is a feature.** Sentinels, once exported, are
deprecated the way exported functions are: reluctantly, announced, and
never silently. Chapter 9 said a sentinel is a promise; this is where
the promise comes due. Design the exported error surface **small** —
you are signing for every entry.

A last discipline item, small and often missed: *errors and partial
results.* When a function returns both work and an error ("3 of 5
imported, and here is what failed"), the contract must say what the
partial result means — usable as-is? advisory only? Chapter 7's
import made the caller decide; the API's job is to make the decision
**possible** by documenting which it is.

### Worked example 1 — translation at the boundary

```go
// Chapter 10, Example 1: errors crossing a package boundary become that
// package's contract. The storage layer's internal sentinel must not
// leak; the API layer translates it.
package main

import (
	"errors"
	"fmt"
)

// --- storage package (simulated in this file) ---

var errRowMissing = errors.New("row missing") // internal, unexported

func storageGet(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf("get row %d: %w", id, errRowMissing)
	}
	return "Write the GO103 pack", nil
}

// --- API package: its own public vocabulary ---

var ErrNotFound = errors.New("not found")

// GetTask translates at the boundary: internal causes are folded into
// the public sentinel, so storage can change its internals freely.
func GetTask(id int) (string, error) {
	title, err := storageGet(id)
	if err != nil {
		if errors.Is(err, errRowMissing) {
			return "", fmt.Errorf("get task %d: %w", id, ErrNotFound)
		}
		return "", fmt.Errorf("get task %d: %w", id, err)
	}
	return title, nil
}

func main() {
	_, err := GetTask(42)
	fmt.Println("message:", err)
	fmt.Println("caller classifies with the public sentinel:", errors.Is(err, ErrNotFound))
	fmt.Println("internal cause visible to caller:", errors.Is(err, errRowMissing))
}
```

Output:

```
message: get task 42: not found
caller classifies with the public sentinel: true
internal cause visible to caller: false
```

In a real module the caller's `errors.Is(err, errRowMissing)` line
would not even compile — the sentinel is unexported, which is the
enforcement mechanism doing its quiet work. What the API published
instead is its own word: `ErrNotFound`. The storage layer may rename,
restructure, or replace `errRowMissing` next month and no caller
anywhere will know. That is what "small, stable, documented error
surface" buys, priced in one `GetTask` function.

Notice also what translation did to the message: `get task 42: not
found` — the internal wording is gone along with the internal identity.
Translation is a **conversion**, not a wrap: a deliberate chain-severing
of the `%v`-family kind from Chapter 8, done at the one place it is
always legitimate.

### Worked example 2 — panic for bugs, recovery at boundaries, errors for input

```go
// Chapter 10, Example 2: panic is for programmer errors; recover belongs
// at boundaries, converting a bug's blast radius into an error value.
// Ordinary bad input never panics — it returns an error like always.
package main

import (
	"fmt"
	"strings"
)

// splitRatio divides total by n parts. n == 0 is a programmer error:
// the function's contract says n must be positive, and violating a
// contract is a bug, not a runtime condition.
func splitRatio(total, n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("splitRatio: n must be positive, got %d", n))
	}
	return total / n
}

// handleImport is the API boundary: it recovers so one bad call cannot
// kill the process, and returns the panic as an error.
func handleImport(total, n int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("import failed: %v", r)
		}
	}()
	return splitRatio(total, n), nil
}

// slug is the opposite case: user input. Bad input is expected, so it is
// an error return, not a panic.
func slug(title string) (string, error) {
	s := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	if s == "" || s == "-" {
		return "", fmt.Errorf("slug: %q produces an empty slug", title)
	}
	return s, nil
}

func main() {
	v, err := handleImport(100, 4)
	fmt.Println("good call:", v, err)

	_, err = handleImport(100, 0)
	fmt.Println("bug contained at the boundary:", err)

	_, err = slug("")
	fmt.Println("bad input, no panic:", err)
}
```

Output:

```
good call: 25 <nil>
bug contained at the boundary: import failed: splitRatio: n must be positive, got 0
bad input, no panic: slug: "" produces an empty slug
```

Three failure theologies in one program. `splitRatio` panics — its
caller broke a contract stated in its own documentation, and a loud
crash **in development** is kinder than a quiet wrong answer. The
boundary fences that panic into an error, because at the API's edge
"crash the process" stops being an available move. And `slug` — facing
the outside world — never panics at all: an empty title is not a bug
in anyone's code, it is weather, and weather is reported as a value.
Keep the three apart and most panic debates evaporate.

### Guided lab — the error-chaos review

You are given a listing (it accompanies this pack's lab materials) in
which everything this week forbids happens at once: errors logged at
two layers and then returned, a wrapped error stringified with `%v`
and matched by text, an internal sentinel leaking to callers, and a
library function that panics on bad input.

1. Annotate the listing: mark every violation and name the rule it
   breaks (chapter and section).
2. Rewrite the listing to a defensible discipline — handle-once,
   chains intact, boundary translation in place, input failures as
   values.
3. Defend each change in a comment at the change site: not **what** you
   did, but which failure the original invited.
4. Finish with the deliverable: a short boundary policy for your
   project, of the form "the store package exports these errors; the
   CLI translates them to exit behaviour thus."


> ***Guided lab.***
>
> 
>   Your rewritten listing has exactly one print/log site for errors,
>   classification exclusively by `Is`/`As`, no panic reachable from
>   input, and a boundary policy a new teammate could enforce in review.
> 


### Practice exercises

1. **(core)** Write a two-layer program from scratch: an internal layer
   with its own unexported sentinel, and a public function translating
   it into an exported sentinel at the boundary. Prove with `Is` that
   callers see the public condition and not the internal one.
2. **(core)** Fix double handling: write the flawed version first (an
   inner function prints the error and returns it; the caller prints it
   again, differently worded), then the handle-once version, and show
   both outputs on the same failure.
3. **(stretch)** Fence a worker: a function that can panic on a contract
   violation, wrapped by a boundary function that recovers and returns
   the panic as an error. Show the good call, the contained bug, and a
   comment stating why the panic itself stays in the worker.

### Common errors and pitfalls

- **Log-and-return.** The double-handling classic. If you are returning
  it, you have not handled it; the level that can decide will do the
  reporting.
- **Recover as control flow.** A `recover` in the middle of business
  logic is a `catch` wearing a false moustache. Boundaries only.
- **Library panics on input.** A package that panics on data its caller
  could have validated has made the caller's robustness impossible.
  Return the error; let applications choose their blast radius.
- **Leaking by default.** Wrapping everything with `%w` and returning it
  publishes your internals as thoroughly as exporting them. Translate
  at the boundary for anything you are not willing to promise.
- **Undocumented partial results.** A `(result, error)` pair whose
  callers cannot tell whether `result` is usable will be used wrongly
  half the time. The contract is one sentence; write it.


> ***Watch out.***
>
> 
>   The exported error surface of a package ages like its exported
>   functions — other people's code grows around it. When in doubt,
>   export less: an unexported cause can be promoted to a public sentinel
>   in a later release without breaking anyone; the reverse migration
>   has no such mercy.
> 


### Summary

Discipline is the week's four sessions made into habits: handle once,
at the top; panic only for contract violations by programmers, and
fence panics at boundaries with `recover`; translate errors where
packages meet, so what callers depend on is the vocabulary you chose
to publish. Tomorrow the machinery meets the standard library's own
zoo of error idioms; the session after, the whole project gets the
pass.


> ***Key points.***
>
> 
>   - Handle once: log **or** return. The handler does not return; the
>     returner does not log.
>   - Panic = programmer error or impossible start. Input is neither.
>   - `recover` lives at process/API boundaries, converting blast radius
>     into error values.
>   - Errors crossing a boundary become contract: translate internal
>     causes into the public vocabulary.
>   - Exported sentinels are forever; keep the surface small.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). Chapters
7–9's readings carry this session's machinery.

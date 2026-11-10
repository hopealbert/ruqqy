## Chapter 12 — Error-surface refactor (Week 2 checkpoint)

**Objectives.** By the end of this session you can: audit a whole program's
error surface against the week's anti-pattern gallery; refactor string-
matching classification onto sentinels without changing success-path
behaviour; concentrate all error printing and exit codes at the CLI's
top level; and document the resulting surface so a reviewer can enforce
it. This session also sits **Checkpoint Quiz 2** (Sessions 7–12).

**Time budget.** Theory 30 minutes · hands-on 90 minutes (including the
quiz).

### Theory — the anti-pattern gallery, as a checklist

The clinic runs down four exhibits. You have met each in isolation;
today they become an audit instrument applied to a whole codebase —
yours.

1. **String matching on errors.** Classification by `strings.Contains(
   err.Error(), "...")` couples callers to message **wording**. The
   failure mode is the week's most sinister: it does not break loudly
   when the wording improves — it quietly starts lying (Worked Example
   1, run live).
2. *`%v` chain-breaking.* One absent-minded verb converts a classifiable
   chain into inert text (Chapter 8's four-line proof). In an audit,
   every `Errorf` gets its verbs read.
3. **Log-and-return.** Double handling (Chapter 10). In an audit, every
   print/log site inside a non-top-level function is presumed guilty
   until its comment proves it is the handler.
4. **Sentinel sprawl.** The opposite sin to string matching: conditions
   exported faster than callers can branch on them (Chapter 9). Every
   sentinel without a caller-side branch is a promise without a
   beneficiary.

The refactor's invariants, which the lab enforces and Week 2's
milestone grades: classification only by `Is`/`As`; chains intact end
to end; sentinels documented with the branches they serve; exactly one
place in the program — the CLI's top level — prints errors and chooses
exit codes; success-path behaviour byte-identical to before.

#### Exit codes are part of the surface

A CLI's error surface includes its exit status, the machine-readable
half of its contract. The discipline: the top level maps error **kinds**
to codes by classification (not-found, invalid input, unexpected each
get their documented code; success is 0), prints the message once to
stderr, and exits. Scripts and CI consume codes; humans consume
messages; both are designed, neither is an accident of where the error
happened to surface. Exercise 2 builds the mapping; the project brief
freezes the project's own codes.

### Worked example 1 — the refactor's core move, shown honestly

```go
// Chapter 12, Example 1: the refactor's core move, shown honestly.
//
// classifyBad matches on a phrase from the OLD store, which formatted
// its own message text ("no such task"). The new store wraps a
// sentinel instead — better code — and the phrase silently vanishes.
// String matching does not fail loudly; it just starts lying.
package main

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("not found")

// storeOld formats a bespoke message (the pre-refactor habit).
func storeOld(id int) error {
	return fmt.Errorf("no such task with id %d", id)
}

// storeNew wraps the sentinel: identity survives, wording is free.
func storeNew(id int) error {
	return fmt.Errorf("load task %d from disk: %w", id, ErrNotFound)
}

// classifyBad is keyed to the old wording.
func classifyBad(err error) string {
	if strings.Contains(err.Error(), "no such task") {
		return "not found"
	}
	return "other"
}

// classifyGood is keyed to identity.
func classifyGood(err error) string {
	if errors.Is(err, ErrNotFound) {
		return "not found"
	}
	return "other"
}

func main() {
	fmt.Println("bad  on old store:", classifyBad(storeOld(7)))
	fmt.Println("bad  on new store:", classifyBad(storeNew(7)))
	fmt.Println("good on new store:", classifyGood(storeNew(7)))
}
```

Output:

```
bad  on old store: not found
bad  on new store: other
good on new store: not found
```

Read the middle line as an incident report. The store's change was an
**improvement** — a sentinel, a wrap, real context — and nothing failed
to compile, no test crashed, no log line complained. The classifier
simply began answering "other" for every missing task, and would have
gone on doing so into production. String matching fails *silently and
semantically*, which is worse than failing loudly, and is why this
week treats it as the cardinal sin: every other anti-pattern in the
gallery announces itself eventually; this one wears the old wording
like a camouflage. The refactor's direction is now one line long:
classify by identity, and wording becomes free to improve forever.

### Guided lab — the whole-project error pass

Apply the audit to your entire task manager, as one pass:

1. **Boundaries:** walk every package boundary; at each, list what error
   values cross, in which direction, and whether internals leak
   (Chapter 10's translation test).
2. **Handling:** every error is handled exactly once; the CLI's top level
   is the only printing site and the only place exit codes are chosen.
3. **Classification:** grep-driven — no `strings.Contains`, no `==`
   against wrapped errors, no comparisons against message text
   anywhere.
4. **Chains:** read every `fmt.Errorf`: verbs correct, `%w` where the
   cause must survive, context added once per layer and never repeated.
5. **Sentinels:** every exported sentinel documented with when it is
   returned and which branch it serves; every caller branch traces to
   a sentinel or a typed extraction.
6. **Behaviour guard:** run your golden command sequences from Block 1 /
   Week 1 and diff: success paths must be byte-identical.


> ***Guided lab.***
>
> 
>   The pass is done when the greps are clean, the print-site count in
>   non-top-level code is zero, the sentinel list fits on an index card
>   with a branch named for each, and the golden diff is empty. This
>   state — the documented, coherent error surface — is a graded
>   milestone input.
> 


### Checkpoint Quiz 2

Now sit **Checkpoint Quiz 2 (Sessions 7–12)**, printed in the Checkpoint
Quizzes part near the end of this pack, in the remaining session time.

### Practice exercises

1. **(core)** Refactor a provided pre-refactor listing (it accompanies
   this pack's lab materials: string-matching classification, layered
   logging) onto one sentinel, `%w` wraps, and printing only in `main`.
   Show the before/after classification on the same failure.
2. **(core)** Map error kinds to exit codes at the boundary: a CLI whose
   top level classifies with `Is`/`As` and exits 0 (success), 1
   (unexpected), 2 (invalid input), 3 (not found) — or your documented
   equivalents — printing each message exactly once, to stderr.
3. **(stretch)** Document a package's error surface in one place: a
   single comment block (or doc page) listing every exported sentinel,
   every typed error, when each is returned, and what callers should
   do with it — such that a caller never needs to read the store's
   internals.

### Common errors and pitfalls

- **Refactoring errors and behaviour together.** The moment outputs
  change "a little, while I'm here", the golden diff stops proving
  anything. Two changes, two passes.
- **Leaving one string match "because it's internal".** Internal wording
  changes too — that is what wording is **for**. The example's lying
  classifier was internal.
- **Exit codes scattered through the program.** `os.Exit` deep in a
  library makes the code un-testable, un-recoverable, and rude. One
  exit point discipline: `run() error`, `main` decides.
- **Documenting the surface in five places.** The error contract belongs
  in one documented location — the package comment or one doc block —
  or it will drift into five slightly different contracts.


> ***Watch out.***
>
> 
>   A refactor pass like this one is where "it works" stops being the
>   standard. The graded milestone reads your error surface the way a
>   senior reviewer would: greps, print sites, sentinel docs, exit
>   mapping. Build the surface you would want to inherit.
> 


### Summary

Week 2 ends with the error surface treated as what it always was: a
designed, documented, gradeable part of the program — classified by
identity, chained without breaks, printed in exactly one place, mapped
to exit codes by kind. The gallery's four anti-patterns are now your
audit checklist for every future codebase, including the ones other
people wrote.


> ***Key points.***
>
> 
>   - String matching lies silently; identity classification survives
>     every wording improvement.
>   - Audit greps: `strings.Contains` on errors, `==` on wrapped errors,
>     `Errorf` verbs, print sites below the top level.
>   - One printing point, one exit-code mapping, both at the top.
>   - Golden outputs guard every refactor: success paths byte-identical.
> 


### Recommended videos

- **Learn Go #2: values, structs, methods, errors as values** — Learn Go, \"Zero to Hero\" series, ≈9 min
  (final revisit).
  https://www.youtube.com/watch?v=e2EgWQjF1mQ — Before Quiz 2, one more
  pass over the week's model in miniature.

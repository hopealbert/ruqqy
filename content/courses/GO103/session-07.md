## Chapter 7 — Errors as values

**Objectives.** By the end of this session you can: explain Go's
errors-as-values model and what it deliberately refuses to do; structure
code so the happy path reads straight down the page; state the real cost
of ignoring an error return; and distinguish the jobs of `errors.New`,
`fmt.Errorf`, and an early return.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### The model: errors are values, returned like anything else

Go has no exceptions for ordinary failure. A function that can fail says
so in its signature — typically `func Load(id int) (Task, error)` — and
**returns** the failure as a value of the `error` interface (one method:
`Error() string`). The caller checks the value, immediately, in plain
sight:

```go
task, err := store.Load(1)
if err != nil {
	return err
}
```
**(fragment)**

Compare what you are used to from exception languages. There, failure
travels invisibly: any line can throw, cleanup hides in `finally`, and
the signature lies about what can go wrong. The Go arrangement has real
costs — the checks are verbose, and this chapter does not pretend
otherwise — and one decisive benefit that compounds over a codebase's
life: **failure paths are part of the visible control flow.** The set of
things that can happen at a call is written at the call. Code review can
audit error handling by reading, because there is nothing hidden to
know. Rob Pike's proverb puts it flatly: in Go, errors are values, and
values can be programmed with — compared, wrapped, classified, counted.
Everything in Week 2 is programming with them.

#### The happy path reads straight down

The stylistic consequence is **guard clauses**: every failure is checked
and dealt with (or returned) immediately, at one level of indentation,
so the success path proceeds unindented down the left margin:

```go
id, title, err := parseTask(line)
if err != nil {
	return err
}
// ... the happy path continues here, at the margin ...
```
**(fragment)**

The anti-shape — success nested inside `else` blocks, indented deeper
with every check — is how exception-language habits leak into Go. In
idiomatic code the **shape** of a function tells you its logic at a
glance: conditions exit early; the code that remains at the bottom is
the code that runs when everything worked. When you find yourself
indenting the main flow, invert a condition instead.

#### The cost of ignoring an error return

Here is the model's sharp edge: ignoring an error is **compiler-silent**.
`n, _ := strconv.Atoi(s)` compiles beautifully and discards exactly the
information the function existed to provide. Nothing underlines it; `go
vet` does not flag it (a dedicated linter, `errcheck`, exists for this
— GO104's territory); only reviewers see it. And the cost is not
abstract: Worked Example 2 shows an import that reports a plausible
total while silently dropping a third of its input. A swallowed error
rarely crashes the program that swallowed it — it corrupts that
program's **output**, downstream, where nobody connects the wrong number
to the unchecked return. The rule for this course: every error return
is either checked, deliberately discarded *with a written reason at the
site*, or returned. There is no fourth option, and "deliberately" is
doing real work in that sentence.

#### Creating errors (a first pass)

Two tools cover nearly every case in this course:

- `errors.New("task not found")` — a bare error carrying a message.
- `fmt.Errorf("bad id in %q: %w", line, err)` — a formatted message;
  the `%w` verb wraps the cause, which is Chapter 8's whole subject.

Standing conventions, applied throughout the pack's code: messages are
lower-case, carry no trailing punctuation, and describe the failure from
the caller's perspective (`open /path: permission denied`, not `Error!
Failed!!`). An error's message is user-interface text — it will be
printed at boundaries, logged, and read by someone at their worst
moment of the day. Write it like it matters.

And one negative rule, stated now and defended in Session 10: `panic` is
not a control-flow tool. A disk that fills, a file that is absent, a
user who types "banana" into a date field — these are Tuesday, and they
travel as error values. Panic is for broken invariants; the boundary
cases are Session 10's business.

### Worked example 1 — failures as values, decisions where they occur

```go
// Chapter 7, Example 1: errors are values, returned like any other value.
// The happy path reads straight down the page; each failure is a decision
// point, checked where it occurs.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseTask parses one line of the task file format "id|done|title".
// It returns a value AND an error; the caller decides what failure means.
func parseTask(line string) (id int, title string, err error) {
	parts := strings.SplitN(line, "|", 3)
	if len(parts) != 3 {
		return 0, "", fmt.Errorf("malformed record %q", line)
	}
	id, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", fmt.Errorf("bad id in %q: %w", line, err)
	}
	return id, parts[2], nil
}

func main() {
	lines := []string{
		"1|0|Write the GO103 pack",
		"two|0|Bad id line",
		"3|1|Review pull requests",
		"incomplete",
	}
	for _, line := range lines {
		id, title, err := parseTask(line)
		if err != nil {
			fmt.Println("rejected:", err)
			continue // decision made here: skip and report, keep going
		}
		fmt.Printf("parsed:   %d %q\n", id, title)
	}
}
```

Output:

```
parsed:   1 "Write the GO103 pack"
rejected: bad id in "two|0|Bad id line": strconv.Atoi: parsing "two": invalid syntax
parsed:   3 "Review pull requests"
rejected: malformed record "incomplete"
```

Study the decisions. `parseTask` does not decide what a bad line
**means** — it reports, precisely (`malformed record`, or `bad id` with
the standard library's cause wrapped). `main` decides: an import
tolerates partial failure, so bad lines are reported and skipped while
good ones proceed. A different caller — say, a strict loader — would
make the opposite decision at the same call sites, and `parseTask`
would not change at all. That separation — *mechanism in the callee,
policy in the caller* — is only possible because the failure is a value
the caller can inspect, and it is the deepest reason Go's model scales.

Note too that two of the four lines are failures, and the program reads
as a success story with footnotes. Guard clauses, working as intended.

### Worked example 2 — the cost of swallowing, priced

```go
// Chapter 7, Example 2: the cost of swallowing errors.
//
// importSwallow drops bad records silently — the caller cannot tell a
// clean import from a lossy one. importPropagate returns what it could
// not do, and the caller decides whether partial success is acceptable.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var records = []string{"10", "20", "oops", "40", "NaN-ish", "60"}

// BEFORE: errors assigned to _ and lost. Returns a count that lies.
func importSwallow(recs []string) int {
	total := 0
	for _, r := range recs {
		n, _ := strconv.Atoi(r) // error discarded
		total += n              // bad records silently add 0
	}
	return total
}

// AFTER: every failure is accounted for; the good work is kept, the
// failures are reported as one joined error.
func importPropagate(recs []string) (int, error) {
	total := 0
	var errs []error
	for _, r := range recs {
		n, err := strconv.Atoi(r)
		if err != nil {
			errs = append(errs, fmt.Errorf("record %q: %w", r, err))
			continue
		}
		total += n
	}
	return total, errors.Join(errs...)
}

func main() {
	fmt.Println("swallowing version reports total:", importSwallow(records))

	total, err := importPropagate(records)
	fmt.Println("propagating version reports total:", total)
	fmt.Println("and the caller learns:")
	fmt.Println(err)
}
```

Output:

```
swallowing version reports total: 130
propagating version reports total: 130
and the caller learns:
record "oops": strconv.Atoi: parsing "oops": invalid syntax
record "NaN-ish": strconv.Atoi: parsing "NaN-ish": invalid syntax
```

The totals agree — 130 either way — and that is exactly the horror.
The swallowing version is not producing wrong **arithmetic**; it is
producing an **unlabelled** result. Its caller cannot distinguish "all
six records imported, total 130" from "four of six imported, total 130",
and will build reports, invoices, or migrations on the ambiguity. The
propagating version returns the same good work *plus an account of what
did not happen*, joined into one error value (Chapter 9 treats
`errors.Join` properly). Whether partial success is acceptable is the
caller's decision — but now it is a decision, made by someone who can
see the facts.

### Guided lab — rewrite the swallowing import

A provided version of a task-import function — in the form this session
warns against: errors assigned to `_`, functions that `fmt.Println`
their errors and return zero values as if nothing happened — is your
starting point (your instructor's copy accompanies this pack's lab
materials; Worked Example 2's `importSwallow` is its miniature).

1. Rewrite it so every failure propagates with a decision: handle it
   where handling is possible, wrap it where context is missing
   (Chapter 8 previews), or return it to a caller who decides.
2. Attach a one-line justification to each decision, in comments.


> ***Guided lab.***
>
> 
>   No error in the rewritten function is silently dropped: every one is
>   handled, wrapped, or returned, and each choice has its one-line
>   justification at the site. The function's good-path output is
>   unchanged from the provided version's.
> 


### Practice exercises

1. **(core)** Write a parse function for `"name:score"` lines whose
   failures are values: each malformed line produces a distinct,
   informative error, and `main` prints one line per input — the parsed
   pair or the rejection reason.
2. **(core)** Convert a function that signals failure by returning `-1`
   (find-by-name over a slice will do) into one returning
   `(int, error)`. Show a caller that could not tell "-1 the answer"
   from "-1 the failure" before, and can now.
3. **(core)** Rewrite a nested-if function (checks inside `else` blocks,
   happy path fully indented) into guard-clause form: every failure
   exits early, the happy path sits at one level of indentation. Both
   versions must produce identical output on the same inputs.
4. **(stretch)** Report partial success honestly: a batch function that
   processes every item, returns the count of successes **and** a joined
   error of the failures, with `main` deciding (and printing) whether
   the outcome counts as success.

### Common errors and pitfalls

- *Swallowing with `_`.* The compiler will not save you; reviewers and
  consequences will find you. If a discard is genuinely right, the
  reason is written at the site — this course's rule, no exceptions.
- **Error strings with capitals and punctuation.** `errors.New("Task Not
  Found.")` breaks the composability of messages once wrapping starts
  prefixing them (Chapter 8) and looks wrong in every log line.
  Lower-case, no trailing period.
- **Comparing error strings for control flow.** `err.Error() == "task not
  found"` shatters under wrapping, localisation, and one honest edit.
  Chapters 9–10 replace this with sentinels and `errors.Is` — if you
  feel the urge before then, note it and resist.
- **Nested happy paths.** If the main flow is three `else`s deep, invert
  the conditions. The function's shape is its first documentation.
- **Sentinel return values as error channels.** `-1`, `""`, and `nil`
  returns that mean "something went wrong" collide with legitimate
  values and carry no reason. That is what the second return value is
  for.


> ***Watch out.***
>
> 
>   Your future teammates — and GO104's tooling — will judge this codebase
>   by its error sites. An error audit like this session's lab, done once
>   with full attention, is worth more than a hundred runtime discoveries
>   that a total was quietly wrong because two records vanished.
> 


### Summary

Errors in Go are values: returned in signatures, checked in the open,
decided at the call site. Guard clauses keep the happy path at the
margin; swallowing is compiler-silent and output-corrupting; and the
caller's policy — never the callee's guess — decides what a failure
means. Tomorrow the values get richer: context, chains, and identity.


> ***Key points.***
>
> 
>   - Failure is a return value; the signature tells the truth.
>   - Check where it occurs; handle, wrap, or return — never drop.
>   - Guard clauses: failures exit early, success reads straight down.
>   - A swallowed error corrupts output, not (usually) the process.
>   - Messages: lower-case, no trailing punctuation, caller-facing.
> 


### Recommended videos

- **Learn Go #2: values, structs, methods, errors as values** — Learn Go, \"Zero to Hero\" series, ≈9 min.
  https://www.youtube.com/watch?v=e2EgWQjF1mQ — A compact restatement of
  this chapter's model in the test-driven style you use this afternoon
  in GO104; watch it before Chapter 8's wrapping builds on it.

## Chapter 8 — Wrapping and error chains: %w, errors.Is, errors.As

**Objectives.** By the end of this session you can: annotate a propagated
error with operation-and-argument context using `fmt.Errorf`; wrap a
cause with `%w` and explain the difference it makes versus `%v`; classify
a wrapped error with `errors.Is`; extract a typed error from anywhere
in a chain with `errors.As`; and decide, per layer, whether to wrap at
all.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Context goes up with the error

Chapter 7 said a propagated error gains context on its way up. The
mechanics are one format string:

```go
tasks, err := loadTasks(path)
if err != nil {
	return fmt.Errorf("load tasks: %w", err)
}
```
**(fragment)**

Read the result as a sentence assembled from the outside in: `load
tasks: read task file /data/tasks.txt: open /data/tasks.txt: no such
file or directory`. Each layer contributed what **it** knows — the
operation in this function — and nothing it does not. Three layers deep,
the message reconstructs the call path well enough to debug from,
without a stack trace and without any layer repeating another's words.
This only composes because of Chapter 7's conventions: lower-case, no
punctuation, no "failed to" prefixes, each fragment a phrase. The
grammar of good messages is mechanical: *operation, object, colon, next
layer down.*

#### What `%w` builds

`fmt.Errorf` with `%w` does more than format. The returned error is a
wrapper: it **contains** the original error, reachable later. The
mechanism is an interface you already know how to read:

```go
type wrapper interface {
	error
	Unwrap() error // returns the wrapped cause
}
```
**(fragment)**

An error chain is therefore a linked list built by wrapping: outermost
context node → cause → cause → …, down to the origin. The conservative
style this course teaches — and the standard library models — is *one
`%w` per Errorf call, one chain*. (Multiple `%w` verbs are legal since
Go 1.20 and produce a node unwrapping to several causes; Exercise 3
explores it as a stretch, because you will meet it in real code, but the
one-chain habit keeps classification predictable while you learn.)

Contrast `%v`: it formats the cause's **message** into yours but builds no
chain. The cause becomes text — readable, and programmatically
unrecoverable. Worked Example 2 prints both side by side: identical
messages, different values, and `errors.Is` telling them apart.

#### Walking the chain: errors.Is and errors.As

Two standard functions spend what `%w` saves:

- `errors.Is(err, target)` walks the chain asking each node "are you
  this target?" (and honouring a node's own `Is(target)` method if it
  defines one — Chapter 9 uses both hooks). It answers the **category**
  question: is this failure, anywhere inside, a not-exist? a
  not-found? This is the comparison that replaces string matching, and
  the reason `err == SomeSentinel` is wrong the moment anything wraps.
- `errors.As(err, &target)` walks the chain looking for a node of a
  concrete type and copies it out — Chapter 4's type assertion,
  chain-aware. It answers the **detail** question: the failure was a
  `*os.PathError` — what path, what operation? Its target must be a
  non-nil pointer to an error type; pass the wrong shape and it panics,
  deliberately, because that is a programmer error.

Worked Example 1 ends with both: the same chain that reads as one
sentence also classifies (`Is` → `fs.ErrNotExist`) and yields its typed
innermost system error (`As` → `*os.PathError`, op `open`).

#### Wrap at each layer — or not

Annotating is a decision, not a reflex, and there are three honest
options:

1. *Wrap with `%w` and return* — the default when your layer knows an
   operation or argument the layers above need, and the caller may want
   to classify the cause.
2. *Format with `%v` and return* — deliberately ending the chain.
   Appropriate at trust boundaries: you do not want an inner
   implementation detail to become part of **your** package's contract,
   because once callers match on it, you can never change it
   (Chapter 10 makes boundaries its whole subject).
3. **Return unwrapped** — when your layer adds nothing: `return err`
   unchanged is correct code, often the correct-est. Annotation that
   merely restates ("failed to load: load failed: …") is noise wearing
   the uniform of diligence.

The question at each `if err != nil` is small: *what do I know that the
layers above do not, and does the caller need the cause itself or just
the news?*

### Worked example 1 — one error, three layers, identity intact

```go
// Chapter 8, Example 1: one error, three layers of context, identity
// intact. Each layer adds what only it knows, using %w so the chain —
// and therefore errors.Is / errors.As — survives to the top.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// storage layer: knows the path.
func loadBytes(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read task file %s: %w", path, err)
	}
	return data, nil
}

// service layer: knows the operation.
func loadTasks(path string) ([]byte, error) {
	data, err := loadBytes(path)
	if err != nil {
		return nil, fmt.Errorf("load tasks: %w", err)
	}
	return data, nil
}

func main() {
	_, err := loadTasks("/nonexistent/tasks.txt")
	if err == nil {
		fmt.Println("no error?!")
		return
	}

	// One readable message assembled from all three layers.
	fmt.Println("message:", err)

	// Classification without string matching:
	fmt.Println("is not-exist:", errors.Is(err, fs.ErrNotExist))

	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		fmt.Println("path error at:", pathErr.Path, "| op:", pathErr.Op)
	}
}
```

Output:

```
message: load tasks: read task file /nonexistent/tasks.txt: open /nonexistent/tasks.txt: no such file or directory
is not-exist: true
path error at: /nonexistent/tasks.txt | op: open
```

Three layers, three exhibits. The **message** is the call path, readable
by a human at 3 a.m. The `Is` verdict reaches through both wraps to the
standard library's sentinel — note `fs.ErrNotExist`, the `io/fs`
vocabulary that Chapter 11 covers properly; `os.ErrNotExist` is its
alias. And `As` recovers the `*os.PathError` — the OS's own typed error
sitting at the chain's bottom — with its structured fields intact. One
value; a sentence for humans, a structure for programs. Nothing logged
on the way up, nothing decided before the top: Chapter 7's discipline,
now with the machinery to keep it honest.

### Worked example 2 — %v and %w: same words, different values

```go
// Chapter 8, Example 2: %v and %w print the same words but build
// different values. Only %w keeps the chain.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func wrapV() error {
	_, err := os.ReadFile("/nonexistent/tasks.txt")
	return fmt.Errorf("load tasks: %v", err) // %v: message only
}

func wrapW() error {
	_, err := os.ReadFile("/nonexistent/tasks.txt")
	return fmt.Errorf("load tasks: %w", err) // %w: message + chain
}

func main() {
	fmt.Println("percent-v message:", wrapV())
	fmt.Println("percent-v Is(ErrNotExist):", errors.Is(wrapV(), fs.ErrNotExist))
	fmt.Println("percent-w message:", wrapW())
	fmt.Println("percent-w Is(ErrNotExist):", errors.Is(wrapW(), fs.ErrNotExist))
}
```

Output:

```
percent-v message: load tasks: open /nonexistent/tasks.txt: no such file or directory
percent-v Is(ErrNotExist): false
percent-w message: load tasks: open /nonexistent/tasks.txt: no such file or directory
percent-w Is(ErrNotExist): true
```

This is the chapter in four lines. The messages are byte-identical —
no human reading logs could tell these two programs apart. The values
are entirely different: one chain survived, one was converted to text
at the moment of wrapping. Every "why can't my caller detect file
missing?" bug in Go is this output, discovered later and at greater
expense. Choose `%w` by default; choose `%v` only when severing the
chain is the **point** — and be able to say why, because Chapter 10 will
ask.

### Guided lab — instrument the load path

In your task manager, build the three-layer chain and then classify it:

1. Lowest layer: the file read wraps the OS error with the file path.
2. Store layer: wrap again with the store-level operation.
3. Service/CLI layer: wrap with the user-facing operation name.
4. Now write the caller the outline demands: one that distinguishes
   **file missing** from **file corrupt** using only `errors.Is` /
   `errors.As` on the returned error — no string inspection anywhere.
   (For "corrupt", have your loader's parse step fail on a deliberately
   malformed file and classify that class separately.)


> ***Guided lab.***
>
> 
>   Print the chain as one message: it names each layer's context exactly
>   once, in order. Then demonstrate both classifications from the same
>   returned-error machinery, on a missing file and on a corrupt one.
> 


### Practice exercises

1. **(core)** Wrap an `os.ReadFile` failure at two layers (path context,
   then operation context) and show that `errors.Is(err,
   fs.ErrNotExist)` still holds and the message reads as one sentence.
2. **(core)** From the same wrapped failure, extract the `*os.PathError`
   with `errors.As` and print its `Op` and `Path` fields; comment on
   what string parsing would have had to do to get the same facts.
3. **(stretch)** Use one `fmt.Errorf` call with **two** `%w` verbs
   (supported since Go 1.20) and demonstrate that `errors.Is` finds
   both wrapped causes. In a comment, reconcile this with the chapter's
   one-verb-one-chain style rule: when is each right?

### Common errors and pitfalls

- **Wrapping nil.** `fmt.Errorf("op: %w", nil)` produces a non-nil error
  with a corrupted message — a cousin of Chapter 2's trap. Only wrap
  inside `if err != nil`, and let `go vet`'s `Errorf` checks stay green.
- *`%v` by habit.* Every absent-minded `%v` silently ends a chain some
  caller might have classified. When you reach for it, the boundary
  question should already be answered in a comment.
- **Restating at every layer.** "failed to load tasks: could not load
  tasks: unable to read file" wastes the reader's eye and signals that
  nobody decided what each layer knows. Context, not commentary — and
  no "failed to" prefixes, which are pure restatement.
- **Annotating with data you do not have.** Guessing at causes in the
  message ("file probably locked") poisons debugging. State the
  operation and the object — facts your layer owns.
- *Comparing with `==` after wrapping exists.* `err == fs.ErrNotExist`
  compares the outermost wrapper and fails. The day wrapping enters a
  codebase, `errors.Is` becomes the only comparison.


> ***Watch out.***
>
> 
>   The `%w` decision is an API decision. Any error you wrap becomes
>   visible to callers' `errors.Is`/`As` checks — which means it becomes
>   something your package **promises**. Wrap generously inside your own
>   code; at package boundaries, know that you are publishing the chain
>   you build. Chapter 10 returns to this with intent.
> 


### Summary

`%w` turns propagation into narration: each layer adds the operation it
owns, the printed message assembles into the call path, and the chain
stays walkable — `errors.Is` for category, `errors.As` for the typed
detail inside. `%v` keeps the sentence and severs the structure, a
boundary tool rather than a default. Tomorrow: naming the categories
with sentinels and giving errors data of their own.


> ***Key points.***
>
> 
>   - Message grammar: operation + object, lower-case, colon, next
>     layer — context composes because fragments stay phrases.
>   - One `%w` per `Errorf` is this course's chain discipline.
>   - `errors.Is` classifies through any depth of wrapping; plain `==`
>     cannot.
>   - `errors.As` extracts the first chain node of a concrete type —
>     pointer target, panics if malformed.
>   - Wrap with what your layer knows; return bare when it knows nothing
>     new.
> 


### Recommended videos

- **Learn Go #2: values, structs, methods, errors as values** — Learn Go, \"Zero to Hero\" series, ≈9 min
  (revisit from Chapter 7).
  https://www.youtube.com/watch?v=e2EgWQjF1mQ — The wrapping section of
  the talk is this chapter in miniature; the difference between keeping
  a cause and formatting it away is demonstrated in code.

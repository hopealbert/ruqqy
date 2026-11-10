## Chapter 11 — Error values across the standard library

**Objectives.** By the end of this session you can: handle `io.EOF` as
the sentinel-that-is-usually-success it is; classify file failures with
`errors.Is` against the `io/fs` vocabulary; extract the standard
library's typed errors (`*os.PathError`, `*json.SyntaxError`) with
`errors.As`; and run a five-scenario failure matrix against a file
loader without a crash or a string comparison anywhere.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### The standard library speaks this week's language

Everything in Week 2 was preparation for interoperability: the standard
library's packages return errors in exactly the shapes you have been
building — sentinels for categories, typed errors for detail, wrapping
for context. Your job as a consumer is to classify with the machinery,
never with message text. The vocabulary that matters most:

- *`io.EOF`* — a sentinel with a twist: it usually means "finished",
  not "failed". Worse (better): the `io.Reader` contract permits data
  and `EOF` to arrive **in the same call** — `n > 0, err == io.EOF` —
  so a read loop must process the bytes **before** it tests the error,
  or it loses the final chunk. Worked Example 2 is built on this.
  And the comparison idiom: in read loops, `err == io.EOF` persists
  even in codebases that classify everything else with `errors.Is` —
  because `Read` implementations return the sentinel itself, unwrapped.
  Knowing **why** the idiom is safe here (the producer hands you the
  value directly) is what distinguishes it from the `==` habit
  Chapter 8 retired.
- *The `io/fs` error vocabulary* — `fs.ErrNotExist`, `fs.ErrInvalid`,
  `fs.ErrPermission`, `fs.ErrExist`, `fs.ErrClosed`. The `os` package
  aliases the famous ones (`os.ErrNotExist` is `fs.ErrNotExist`), and
  classifies correctly through `errors.Is` because the OS errors wrap
  the underlying syscall errno in a way `Is` understands. Your code
  should test against the `fs` names; they are the canonical set.
- *`errors.ErrUnsupported`* — the sentinel for "this implementation
  does not support that operation", the polite way for a filesystem or
  driver to decline.
- **Typed errors worth extracting** — `*os.PathError` (op, path, cause:
  the anatomy of nearly every file failure), `*os.LinkError`,
  `*os.SyscallError`, and from `encoding/json`, `*json.SyntaxError`
  (with its byte `Offset`) and `*json.UnmarshalTypeError`. JSON gets
  its own session in Chapter 23; today its error types serve as `As`
  targets, as the outline intends.

#### The pattern: classify once, at the boundary

The standard way to consume all of this — and the shape of Worked
Example 1 — is a single `classify` function near the boundary mapping
an arbitrary error onto your program's stable set of user-facing
classes: missing → start empty; corrupt → say where; unreadable → say
the OS refused; anything else → unexpected, with the message preserved.
Each class gets a distinct behaviour and message; classification uses
`Is` first (categories), then `As` (typed detail), in a deliberate
order — `Is(fs.ErrNotExist)` before a generic `As(*PathError)`, since
a missing file **is** a PathError too, and the specific branch must win.
Order in a classifier is policy; write it consciously.

### Worked example 1 — the failure zoo, classified

```go
// Chapter 11, Example 1: classify the standard library's real failures
// with errors.Is / errors.As — never by matching message text.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// classify turns an error into a stable user-facing class.
func classify(err error) string {
	var pathErr *os.PathError
	var synErr *json.SyntaxError
	switch {
	case err == nil:
		return "no error"
	case errors.Is(err, fs.ErrNotExist):
		return "missing: the file does not exist yet (start empty)"
	case errors.As(err, &synErr):
		return fmt.Sprintf("corrupt: JSON syntax error at byte %d", synErr.Offset)
	case errors.As(err, &pathErr):
		return "unreadable: the OS refused (" + pathErr.Op + ")"
	default:
		return "unexpected: " + err.Error()
	}
}

func main() {
	dir, err := os.MkdirTemp("", "zoo")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	// Scenario 1: missing file.
	_, errMissing := os.ReadFile(dir + "/nope.json")
	fmt.Println("missing file ->", classify(errMissing))

	// Scenario 2: a directory offered where a file is expected.
	_, errDir := os.ReadFile(dir)
	fmt.Println("directory    ->", classify(errDir))

	// Scenario 3: truncated JSON.
	var v any
	errJSON := json.Unmarshal([]byte(`{"title": "Write the GO103 pack"`), &v)
	fmt.Println("truncated    ->", classify(errJSON))
}
```

Output:

```
missing file -> missing: the file does not exist yet (start empty)
directory    -> unreadable: the OS refused (read)
truncated    -> corrupt: JSON syntax error at byte 32
```

Three scenarios, three mechanisms. The missing file classified by
**identity** (`Is` against the sentinel — this also works when the error
has been wrapped by intermediate layers, which `classify` cannot see
and does not need to). The directory classified by **type** — a
PathError whose op is `read`: the OS happily opened the directory and
refused the read, a failure no amount of message-matching would
reliably sort from a permission refusal on another platform. The
truncated JSON classified by type **with data**: byte 32, the offset a
user (or a repair tool) actually needs. One function, no strings
inspected — the whole week's discipline pointed at the library's own
errors.

### Worked example 2 — io.EOF: data first, error second

```go
// Chapter 11, Example 2: io.EOF is a sentinel that usually means
// "finished", not "failed" — and data may arrive in the same call.
// The read loop must process n > 0 bytes BEFORE testing the error.
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// countLines reads r to exhaustion. The final line has no trailing
// newline: it arrives together with io.EOF, and a loop that checks
// err first would lose it.
func countLines(r io.Reader) (int, error) {
	br := bufio.NewReader(r)
	lines := 0
	for {
		_, err := br.ReadString('\n')
		lines++ // a successful read OR a final partial line both count
		if err == io.EOF {
			return lines, nil // normal termination
		}
		if err != nil {
			return lines, err // a real failure
		}
	}
}

func main() {
	input := "Write the GO103 pack\nReview pull requests\nBook flights" // no trailing newline
	n, err := countLines(strings.NewReader(input))
	fmt.Printf("lines=%d err=%v\n", n, err)
}
```

Output:

```
lines=3 err=<nil>
```

Trace the last iteration, because it is the whole lesson. `ReadString`
returns `"Book flights"` — real data, a real line — **together with**
`io.EOF`, because the stream ended without the delimiter. The loop
counts the line first (the `lines++` sits before the error test, and
the code comment says why), then recognises EOF as the normal
termination it is. Reorder those statements — check `err`, then count
— and the program prints 2, silently, forever, on every input lacking
a trailing newline. This is the single most common real-world bug in
Go read loops, and the `io` contract states the defence in one
sentence: *when a Read encounters an error or end-of-file after
successfully reading n > 0 bytes, it returns the number of bytes read;
callers should always process n > 0 bytes before considering the
error.* Session 19 builds the streaming machinery on this foundation.

### Guided lab — the five-scenario failure matrix

Harden your task manager's file loading against the real zoo:

1. Construct all five scenarios against your loader: missing file;
   directory where a file belongs; permission-denied file; truncated /
   malformed content; empty file.
2. For each, classify with `Is`/`As` only, and produce a distinct,
   honest user-facing message per class (the empty file is a
   legitimate state, not an error — say so in its message).
3. Tabulate the deliverable: scenario → error chain → classification →
   user message. Demonstrate all five by running them.


> ***Guided lab.***
>
> 
>   No scenario crashes, hangs, or produces another scenario's message;
>   the matrix table matches the runs line for line; and `grep` finds no
>   message-text matching anywhere in the loading path.
> 


### Practice exercises

1. **(core)** Using `os.OpenFile` with `O_CREATE|O_EXCL`, implement
   create-or-fail and classify the already-exists outcome with
   `errors.Is(err, fs.ErrExist)` — `ErrExist` is `ErrNotExist`'s
   mirror. Show both the fresh-create and the refusal paths.
2. **(core)** Write the chunked copy loop over an `io.Reader` with a
   small fixed buffer: always process `n > 0` bytes before testing the
   error, treating `io.EOF` as normal termination. Verify with an
   input whose length is not a multiple of the buffer size.
3. **(core)** Deliberately produce a `*json.SyntaxError`, extract it with
   `errors.As`, and print its `Offset` alongside the offending input
   position marked with a caret.
4. **(stretch)** Explore `io/fs` path rules: show that `fs.ValidPath`
   rejects `"../escape"` and `"a//b"`, and that a filesystem operation
   on an invalid path classifies with `fs.ErrInvalid`.

### Common errors and pitfalls

- **Testing the error before the data.** The EOF bug, Example 2. In any
  loop over `Read`, `n` is processed first. No exceptions, including
  (especially) the last iteration.
- **Treating EOF as failure.** A read loop that reports `io.EOF` upward
  as an error makes every successful stream look broken. EOF is a
  **state**, usually the successful one.
- **Matching OS messages.** `"no such file or directory"` is a Unix
  spelling; other platforms, locales, and Go versions phrase it
  differently. The sentinel is identical everywhere. This is the
  string-matching sin with its most expensive accent.
- **Classifier order by accident.** A `*os.PathError` branch placed
  before the `fs.ErrNotExist` branch swallows the missing-file class
  whole. Specific categories first, generic types after, `default`
  last — and a test per class (the lab's matrix) to prove it.
- *Assuming `os.ErrNotExist` and `fs.ErrNotExist` differ.* They are
  the same value; prefer the `fs` name in new code and do not "fix"
  working checks against the alias.


> ***Watch out.***
>
> 
>   Permission-denied deserves respect in testing: a test running as a
>   privileged user may find its "unreadable" file perfectly readable and
>   report a phantom pass. Construct the scenario (mode `000`, verified
>   with a directory listing) and check the classification actually came
>   from the OS refusal, not from a branch that fires for everything.
> 


### Summary

The standard library's errors are Week 2's shapes in production:
sentinels in the `io/fs` vocabulary, typed errors carrying offsets and
paths, `io.EOF` as a successful state that can share a call with your
last bytes. Classify with `Is` and `As`, in a deliberate order, at one
boundary — and the zoo becomes a matrix: five scenarios, five classes,
five messages, zero surprises.


> ***Key points.***
>
> 
>   - Process `n > 0` bytes before testing `err` — always.
>   - `io.EOF` usually means finished; `err == io.EOF` in read loops is
>     the sanctioned comparison idiom, because `Read` returns the
>     sentinel unwrapped.
>   - Classify against `fs.ErrNotExist` / `fs.ErrExist` /
>     `fs.ErrPermission` / `fs.ErrInvalid`; extract `*os.PathError` and
>     `*json.SyntaxError` with `As`.
>   - Classifier order is policy: identities first, types second,
>     default last.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). The `io`
package documentation's `Reader` contract paragraph is this chapter's
companion text — read it verbatim once.

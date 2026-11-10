## Chapter 19 — The io package: streaming as a design language

**Objectives.** By the end of this session you can: design functions
around `io.Reader`/`io.Writer` seams instead of concrete sources; use
the adapter family (`TeeReader`, `LimitReader`, `MultiWriter`,
`MultiReader`, `SectionReader`) to add behaviour without touching the
stream's owner; state the `io` EOF contract and write loops that honour
it; and judge when whole-reading with `io.ReadAll` is fine — and when it
is a loaded footgun.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Two methods underpin everything

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }
```
**(fragment)**

Week 1's smallest interfaces turn out to be the standard library's
load-bearing walls. Files, sockets, buffers, HTTP bodies, compressed
streams, test fakes — all of them are `Reader`s and/or `Writer`s, so a
function written against these two interfaces is written against the
whole ecosystem at once. This is interface design's payoff at library
scale, and the design rule for your own code follows directly: *stream
functions accept `io.Reader`/`io.Writer` parameters, not `*os.File`,
not `[]byte`, not a path.* The caller chooses the source; your function
does its one job; Chapter 6's seam discipline, in the standard library's
native tongue.

`io.Copy(dst, src)` is the emblem: it moves bytes between any pair,
with a modest internal buffer, returning the count and the first error.
That buffering is **the caller's choice to arrange** — `Copy` uses its
own buffer or the specialised fast paths the endpoints offer; if you
need a different buffer policy you wrap the endpoints (`bufio`, next
session), not the copy.

#### The EOF contract (the paragraph to internalise)

From Chapter 11, now as design law: a `Read` may return `n > 0`
**together with** `err == io.EOF`. Callers process the bytes first, then
the error. `io.EOF` itself is a sentinel signalling "no more input" —
a state, normally the successful conclusion of a stream. Every helper
in this chapter (`Copy` included) implements this contract internally;
your loops must too (Chapter 11's Example 2 is the counting proof).

#### Adapters: behaviour as wrapping

The adapter family adds behaviour by **wrapping** a stream, each a small
type satisfying the same interface it consumes — Chapter 3's embedding
and Chapter 4's decorators, industrialised:

- `io.TeeReader(r, w)` — every byte read from `r` is also written to
  `w`. Instrumentation (counting, hashing, logging) without the
  reader's owner knowing.
- `io.LimitReader(r, n)` — yields at most `n` bytes, then reports EOF.
  The defensive import cap: read `n+1` and the extra byte is your
  proof of overflow (Worked Example 1).
- `io.MultiWriter(w...)` — one write fans out to many destinations.
- `io.MultiReader(r...)` — several sources read as one concatenated
  stream (a header part and a body part become one import).
- `io.SectionReader(ra, off, n)` — a byte window over an
  `io.ReaderAt`, itself a `Reader` (and `Seeker`): paging through a
  large file without loading it.

Composition (`io.ReadWriteCloser` and friends) is Session 4's interface
embedding in the wild — the composed contract is a union of small ones,
each independently satisfiable. And `io.ReadAll`: perfectly fine for
bounded, small, known inputs (a config file, a test fixture); the sin
is **unbounded** reading of an input whose size someone else controls.
The cap pattern exists precisely to convert "unbounded" back into
"bounded" before `ReadAll` is allowed near it.

### Worked example 1 — export counted, import capped

```go
// Chapter 19, Example 1: io adapters around the task manager's export
// and import. TeeReader counts what flows past; LimitReader enforces
// a size cap whose breach becomes a wrapped, classifiable error.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrTooLarge = errors.New("input too large")

// exportTasks writes tasks to w, teeing a copy through a counter so
// the caller learns the byte count without buffering anything.
func exportTasks(w io.Writer, tasks []string) (int64, error) {
	var count int64
	counting := &countWriter{w: &count}
	tee := io.TeeReader(strings.NewReader(strings.Join(tasks, "\n")+"\n"), counting)
	_, err := io.Copy(w, tee)
	return count, err
}

type countWriter struct{ w *int64 }

func (c *countWriter) Write(p []byte) (int, error) {
	*c.w += int64(len(p))
	return len(p), nil
}

// importTasks refuses inputs larger than limit bytes rather than
// discovering the size after reading them into memory.
func importTasks(r io.Reader, limit int64) (string, error) {
	limited := io.LimitReader(r, limit+1) // +1 so "exactly limit" passes
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("import tasks: %w", err)
	}
	if int64(len(data)) > limit {
		return "", fmt.Errorf("import tasks: %w (limit %d bytes)", ErrTooLarge, limit)
	}
	return string(data), nil
}

func main() {
	var buf bytes.Buffer
	n, err := exportTasks(&buf, []string{"Write the GO103 pack", "Review pull requests"})
	fmt.Printf("exported %d bytes, err=%v\n", n, err)

	ok, err := importTasks(strings.NewReader("small input"), 100)
	fmt.Printf("small import: %q err=%v\n", ok, err)

	_, err = importTasks(strings.NewReader(strings.Repeat("x", 500)), 100)
	fmt.Println("huge import classified:", errors.Is(err, ErrTooLarge), "|", err)
}
```

Output:

```
exported 42 bytes, err=<nil>
small import: "small input" err=<nil>
huge import classified: true | import tasks: input too large (limit 100 bytes)
```

Three design notes. The counting writer is five lines because the seam
is one method — instrumentation as a wrapper, export itself untouched.
The `limit+1` trick is the cap's honest arithmetic: `LimitReader`
cannot distinguish "exactly at the cap" from "over", so read one byte
past and let the length decide. And the breach is reported as a
**wrapped sentinel** — the error surface discipline of Week 2 applied to
a streaming boundary, so the CLI classifies "too large" exactly like
"not found".

### Worked example 2 — MultiWriter and SectionReader

```go
// Chapter 19, Example 2: more of the io vocabulary — Copy moves bytes
// between any Reader and Writer, MultiWriter fans one stream out to
// many destinations, SectionReader windows a ReaderAt.
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func main() {
	src := strings.NewReader("Write the GO103 pack\nReview pull requests\n")

	// One copy, two destinations: the archive and the console buffer.
	var archive, console bytes.Buffer
	mw := io.MultiWriter(&archive, &console)
	n, err := io.Copy(mw, src)
	fmt.Printf("copied %d bytes, err=%v, destinations agree: %v\n",
		n, err, archive.String() == console.String())

	// SectionReader exposes a byte window as its own Reader.
	ra := strings.NewReader("0123456789ABCDEF")
	section := io.NewSectionReader(ra, 4, 6)
	window, _ := io.ReadAll(section)
	fmt.Println("window [4:10]:", string(window))

	// ReadAll is fine when the input is bounded and small — the sin is
	// unbounded reading, not reading.
	fmt.Println("archive re-read:", archive.String() == console.String())
}
```

Output:

```
copied 42 bytes, err=<nil>, destinations agree: true
window [4:10]: 456789
archive re-read: true
```

`MultiWriter` is fan-out with the error semantics you would design
yourself: a write goes to every writer in order, and the first failure
stops the line and surfaces. `SectionReader` turns random access into
streaming — the window `[4:10]` is a full `Reader` over six bytes of a
source it never loads. And the closing `ReadAll` note is placed
deliberately: by now you should flinch at unbounded reads, not at
reads in general.

### Guided lab — streaming import/export for the task manager

1. Export: write the task list through an `io.Copy` instrumented with a
   `TeeReader` so the caller learns the exported byte count without
   any buffering.
2. Import: read through a `LimitReader` enforcing a size cap of your
   choosing (state it); a breach returns your wrapped
   "input too large" sentinel for the CLI to classify.
3. Demonstrate both against a normal file and an oversized one.


> ***Guided lab.***
>
> 
>   No code path in import/export reads an unbounded input into memory;
>   the export count is exact; the oversized import fails with the
>   sentinel's message and the program continues normally afterwards.
> 


### Practice exercises

1. **(core)** Apply the cap pattern with a different budget and its own
   sentinel: a reader that refuses inputs over 1 KiB and reports the
   breach as a wrapped, classifiable error of your naming.
2. **(core)** Use `io.MultiReader` to read a header source and a body
   source as one single import stream; print the combined result and
   the total byte count.
3. **(core)** Count **lines** (not bytes) as they flow: a `TeeReader`
   whose side-writer counts `\n` bytes during an `io.Copy`, reporting
   lines copied at the end.
4. **(stretch)** Page through an `io.ReaderAt` in fixed windows using
   `io.SectionReader`, printing each window's offset and length —
   the shape of a file previewer.

### Common errors and pitfalls

- **Accepting concrete stream types.** `func load(f *os.File)` cannot be
  fed a buffer in a test, a socket in production, or a string in a
  demo. `io.Reader` costs nothing and buys all three.
- *`ReadAll` on the open internet (or an open file format).* Anything
  whose size an attacker, a bug, or a runaway exporter controls gets a
  cap first — the limit pattern is two lines; the incident report is
  longer.
- **Forgetting the EOF contract in hand-rolled loops.** Chapter 11's
  data-first rule applies to every `Read` you ever write. `io.Copy`
  exists partly so you write fewer of them.
- *Assuming one `Write` writes everything.* The `Writer` contract
  allows short writes with an error; for raw `Write` calls, check `n`
  — or use `io.Copy` / buffered writers, which handle the loop.


> ***Watch out.***
>
> 
>   A `TeeReader`'s side-writer errors surface as read errors on the
>   main stream — instrumentation can fail the operation it observes.
>   Decide, per use, whether that is the semantics you want (for a byte
>   counter it never fails; for a logging writer it might) and document
>   the choice.
> 


### Summary

`io` is Week 1's interface philosophy at ecosystem scale: two-method
seams, adapters that compose behaviour by wrapping, one EOF contract
honoured everywhere. Write against `Reader`/`Writer`, cap before you
read wholesale, and instrument by composition instead of by editing
the code under observation.


> ***Key points.***
>
> 
>   - Stream functions take `io.Reader`/`io.Writer`, never concrete
>     sources.
>   - Process `n > 0` before testing `err` — the contract, again.
>   - Cap pattern: `LimitReader(r, limit+1)`, then let length decide.
>   - `TeeReader` observes, `MultiWriter` fans out, `MultiReader`
>     concatenates, `SectionReader` windows.
>   - `ReadAll` is for bounded inputs; unbounded is the sin.
> 


### Recommended videos

- **Lexical Scanning in Go — Rob Pike** — Rob Pike (Google Tech Talk,
  2011), ≈51 min.
  https://www.youtube.com/watch?v=HxaD_trXwRE — A lexer built as a chain
  of small functions over io.Reader-like seams; watch how little code
  each state needs when the interfaces are small.

The `io` package documentation remains the companion text — its
interface contracts are worth reading verbatim.

## Chapter 20 — bufio and os: files done properly

**Objectives.** By the end of this session you can: explain why buffering
exists and discharge the `Flush` obligation correctly; configure a
`bufio.Scanner` past its default token limit and never skip its error
check; publish file updates atomically with the temp-then-rename idiom;
and choose whole-file helpers (`ReadFile`/`WriteFile`) versus streaming
with intent.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Buffering: syscalls are the cost

Every unbuffered write to a file is a system call, and system calls are
orders of magnitude more expensive than memory copies. `bufio.Writer`
accumulates your small writes in memory and issues one syscall per
buffer-full (4 KiB by default); `bufio.Reader` mirrors it on the way
in. Chapter 19's seams make this a wrapping decision: the same `Writer`
interface, a buffered implementation slipped underneath, no call-site
changes.

The price is one obligation, and it is this chapter's first law:
**buffered writes are not written until flushed.** `Flush()` is where
buffered errors surface — a disk that filled three writes ago reports
itself at the flush (or at `Close`, if you are lucky and the writer
forwards). The standing pattern for a save path is: write everything,
check `Flush`'s error, check `Close`'s error, **then** consider the data
saved. A `defer w.Flush()` whose error nobody reads is Chapter 7's
swallowed error in a trench coat. Worked Example 2's save function
checks each stage separately — create, write, flush, close, rename —
each with its own wrapped context, which is what a failure at 3 a.m.
actually needs to be diagnosable.

#### Scanner: tokens, limits, and the mandatory Err check

`bufio.Scanner` splits a stream into tokens (lines, by default). Two
facts define its competent use:

- **There is a token limit.** By default a token may not exceed 64 KiB;
  a longer line ends scanning with `bufio.ErrTooLong` ("bufio.Scanner:
  token too long"). `Scanner.Buffer(buf, max)` raises the ceiling —
  Worked Example 1 provokes the failure and then configures past it.
- *`Scanner.Err()` after the loop is not ceremony.* When `Scan()`
  returns false, the loop cannot distinguish "input ended cleanly"
  from "input ended because a token was too long / the disk errored"
  except through `Err()`. Skipping the check converts corruption into
  apparent success — an import that silently drops its tail. A long
  line is exactly how it happens in practice (one pasted mega-title
  among thousands of fine ones).

Other `os` essentials, kept to the ones the project uses: `os.Open` /
`os.Create` with modes and permissions understood at creation time
(permissions are **set at create and masked by umask**, not adjusted
after); `defer f.Close()` — and for files you **wrote**, Close's own
error is real information (deferred-close error handling gets its
named-return pattern in Exercise 4); `os.ReadFile`/`os.WriteFile` for
genuinely whole-file problems (small configs, state files — where
streaming is ceremony), with Chapter 19's cap discipline in mind;
`os.MkdirAll` for idempotent directory creation; `os.Args` and
`os.Getenv` for the CLI's inputs.

#### Rename: the atomic publish

The idiom that makes saves crash-safe: *write to a temp file in the
same directory, flush, close, then `os.Rename` over the target.*
Rename within one filesystem is atomic — readers see the old file or
the new one, never a torn half-write; a crash mid-write abandons a
temp file instead of corrupting the real one. Same-directory matters:
rename across filesystems is a copy, and the atomicity evaporates.
Worked Example 2 simulates the crash and reads the survivor.

### Worked example 1 — the token limit, provoked and configured

```go
// Chapter 20, Example 1: bufio.Scanner's default token limit is a real
// failure mode. First the default scanner fails on a long line — with
// Scanner.Err reporting why — then a configured buffer succeeds.
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func scanAll(input string, configure bool) ([]string, error) {
	sc := bufio.NewScanner(strings.NewReader(input))
	if configure {
		// Raise the ceiling: start at 64 KiB, allow up to 1 MiB.
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	}
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	// The error check after the loop is not optional ceremony: without
	// it, a too-long line looks exactly like end of input.
	return lines, sc.Err()
}

func main() {
	long := strings.Repeat("x", 200_000) // one 200 KB "title"
	input := "short line\n" + long + "\n"

	_, err := scanAll(input, false)
	fmt.Println("default scanner:", err)

	lines, err := scanAll(input, true)
	fmt.Printf("configured scanner: lines=%d err=%v long-line-length=%d\n",
		len(lines), err, len(lines[1]))
}
```

Output:

```
default scanner: bufio.Scanner: token too long
configured scanner: lines=2 err=<nil> long-line-length=200000
```

Notice what the default run **would** have returned without the `Err()`
check: one line ("short line") and silence — a partial import posing
as a complete one. The configured scanner's ceiling (1 MiB here) is a
**policy** decision: big enough for legitimate data, small enough that
Chapter 19's memory concerns stay theoretical. Scanner also offers
other split functions (`ScanWords`, `ScanBytes`, `ScanRunes`, and your
own) — `Split` is a parameter, not a fork of the API.

### Worked example 2 — atomic save, crash simulated

```go
// Chapter 20, Example 2: the atomic-publish idiom — write to a temp
// file in the same directory, flush, close, then rename over the
// target. A failure mid-write (simulated here) leaves the previous
// good file untouched; a direct write would have truncated it.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// saveAll writes lines to path atomically. failAt >= 0 simulates a
// crash (disk full, power loss) when writing that line.
func saveAll(path string, lines []string, failAt int) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("save: create temp: %w", err)
	}
	w := bufio.NewWriter(f)
	for i, line := range lines {
		if i == failAt {
			f.Close()
			os.Remove(tmp)
			return errors.New("save: simulated crash mid-write")
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			f.Close()
			return fmt.Errorf("save: write: %w", err)
		}
	}
	if err := w.Flush(); err != nil { // buffered errors surface HERE
		f.Close()
		return fmt.Errorf("save: flush: %w", err)
	}
	if err := f.Close(); err != nil { // and the close itself can fail
		return fmt.Errorf("save: close: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("save: rename: %w", err)
	}
	return nil
}

func main() {
	dir, err := os.MkdirTemp("", "atomic")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tasks.txt")

	_ = saveAll(path, []string{"Write the GO103 pack"}, -1)
	_ = saveAll(path, []string{"Write the GO103 pack", "Review pull requests"}, 1) // crashes

	data, _ := os.ReadFile(path)
	fmt.Printf("after crashed save, file still holds: %q\n", string(data))

	_ = saveAll(path, []string{"Write the GO103 pack", "Review pull requests"}, -1)
	data, _ = os.ReadFile(path)
	fmt.Printf("after clean save: %q\n", string(data))
}
```

Output:

```
after crashed save, file still holds: "Write the GO103 pack\n"
after clean save: "Write the GO103 pack\nReview pull requests\n"
```

The crashed save wrote its first line into the **temp** file and died;
the target kept yesterday's good content, complete and readable. Had
`saveAll` written directly to `path` — `os.Create` truncates on open —
the same crash leaves a one-line file claiming to be the whole list,
and Chapter 7's swallowed-error horror returns wearing a storage
costume. This function, near-verbatim, is the file store's save path
in the reference implementation.

### Guided lab — crash-safe save, hardened importer

1. Implement your file-backed store's save path as
   write-to-temp-then-rename, with a buffered writer and explicit
   flush/close error handling at each stage (wrapped, per stage).
2. Write the line-based importer with `Scanner`, configured so an
   over-long line survives (your ceiling, stated), with `Scanner.Err()`
   checked and classified.
3. Demonstrate against a deliberately corrupted input file: a crash
   mid-save (old file intact) and a mega-line import (handled, not
   truncated-in-silence).


> ***Guided lab.***
>
> 
>   After a simulated mid-write failure the previous file is byte-
>   identical; after the mega-line import, either the line is imported
>   or the failure is reported by class — never a silent partial read.
> 


### Practice exercises

1. **(core)** Whole-file I/O for a whole-file problem: a tiny config
   store using `os.ReadFile`/`os.WriteFile` only — load, one mutation,
   save — with errors wrapped at each stage.
2. **(core)** Use `os.MkdirAll` to create a nested path idempotently
   (run it twice), then report the directory's permissions via
   `os.Stat`, commenting on creation-time permissions and the umask.
3. **(core)** Scan with a non-default split function: `bufio.ScanWords`
   over a paragraph, printing each word with its index.
4. **(stretch)** Close with consequences: write a function using the
   named-return pattern so a deferred `Close`'s error is reported to
   the caller when everything else succeeded — and does not mask a
   real earlier error when one exists.

### Common errors and pitfalls

- **Flush forgotten, Close trusted blindly.** Data sits in the buffer,
  the program exits "successfully", the file is short. Flush-then-
  close, both checked, every save path.
- **Scanner without Err.** The silent-partial-import machine. If a
  scanner loop in review lacks the post-loop check, the review is
  over: fix that first.
- **Raising the Scanner ceiling to "unlimited".** The limit exists
  because tokens live in memory. Raise it to a **policy** number sized
  for your format, and keep Chapter 19's cap thinking switched on.
- **Direct-write saves of irreplaceable files.** `os.Create` truncates
  before your first byte lands. Anything a user would grieve gets
  temp-then-rename.
- **Cross-filesystem rename.** Temp in `/tmp`, target in the data dir:
  the rename becomes a copy and atomicity is gone. Temp lives beside
  the target, always.


> ***Watch out.***
>
> 
>   `defer f.Close()` is for files you only **read** (where close errors
>   are unactionable) — on write paths it buries the one error that says
>   whether the data landed. Write paths close explicitly, in order,
>   with their errors read. The distinction is a review checkpoint.
> 


### Summary

Buffering converts syscall storms into memory copies at the price of
one obligation — flush, and read its error. Scanner converts streams
into tokens at the price of two — configure the limit, and read
`Err()`. And rename converts a hopeful overwrite into an atomic
publish. Files done properly is mostly these three prices, paid every
time, on purpose.


> ***Key points.***
>
> 
>   - Write paths: write → `Flush` (checked) → `Close` (checked) →
>     consider it saved.
>   - Scanner: set a policy ceiling with `Buffer`; always check
>     `Scanner.Err()` after the loop.
>   - Atomic publish = temp file **in the same directory** + flush +
>     close + `Rename`.
>   - Whole-file helpers for whole-file problems; streaming for the
>     rest.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself).

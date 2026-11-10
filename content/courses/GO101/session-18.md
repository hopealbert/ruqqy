## Chapter 18 — File I/O and command-line input

**Objectives.** Persist the store in a plain-text format you design; read and write files with correct error handling; parse the CLI's `-file` flag. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### The plain-text format is a design decision

The project's storage format is deliberately yours: one record per line, fields separated by a tab, record kind first:

```text
task	1	2	write report
link	1	2	https://go.dev
```

Design constraints you must respect (they return as project acceptance criteria): titles may contain spaces (so space cannot be the separator — tabs can); fields must parse unambiguously with basic string tools (`strings.SplitN` with a count limit keeps a title containing further tabs intact); the format must survive a restart exactly (Session 21's counter rule lives here). What is **not** allowed is reaching for JSON — encoding is GO103's subject, across the seam, and the comparison later will be instructive precisely because you built this by hand first.

#### File operations: the small surface

- `os.ReadFile(path)` — whole file in one call, error if absent. Right for this project's scale.
- `os.WriteFile(path, data, 0o644)` — whole file out, creating/truncating. Permissions are the usual Unix bits; `0o644` is the standard document choice.
- Errors are values (Session 8) and are **informative**: `os.IsNotExist(err)` distinguishes "no file yet" — a normal first run, treated as an empty store — from real failures (permissions, directories where files belong), which must surface, not be swallowed.
- `os.Args` is the raw argument vector: `os.Args[0]` is the program name, the rest are the user's words, unparsed.
- `defer f.Close()` for anything opened with `os.Open`/`os.Create` — not needed with ReadFile/WriteFile (they close internally), essential knowledge for streaming I/O in GO102.

#### flag: the standard CLI parser

The `flag` package parses `-name value` arguments before the positional ones:

```go
file := flag.String("file", "taskman.txt", "data file path")
flag.Parse()
rest := flag.Args() // positional arguments after the flags
```

Conventions: flags precede positional arguments (the first non-flag argument ends flag parsing); `-h`/`-help` prints generated usage and exits 0; unknown flags print usage and exit 2. Define flags, call `Parse` once, early. GO102's projects keep this package; fancier CLI frameworks are consciously not used in this programme — the standard tool teaches the mechanics frameworks hide.

### Worked examples

#### Example 18.1 — Save and load, whole-file

```go
// Example 18.1 — whole-file persistence in this course's plain-text format.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

type Task struct {
	ID     int
	Title  string
	Status Status
}

// Encode renders one task as a line: task <TAB> id <TAB> status <TAB> title
func Encode(t Task) string {
	return fmt.Sprintf("task\t%d\t%d\t%s", t.ID, int(t.Status), t.Title)
}

// DecodeTask parses one line back. SplitN with 4 keeps tabs inside a
// title intact.
func DecodeTask(line string) (Task, error) {
	parts := strings.SplitN(line, "\t", 4)
	if len(parts) != 4 || parts[0] != "task" {
		return Task{}, fmt.Errorf("bad task line: %q", line)
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		return Task{}, err
	}
	st, err := strconv.Atoi(parts[2])
	if err != nil {
		return Task{}, err
	}
	return Task{ID: id, Title: parts[3], Status: Status(st)}, nil
}

func main() {
	tasks := []Task{{1, "write report", StatusDone}, {2, "deploy", StatusPending}}
	var b strings.Builder
	for _, t := range tasks {
		b.WriteString(Encode(t) + "\n")
	}
	if err := os.WriteFile("demo.txt", []byte(b.String()), 0o644); err != nil {
		fmt.Println("write:", err)
		return
	}

	data, err := os.ReadFile("demo.txt")
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		t, err := DecodeTask(line)
		fmt.Println(t, "| decode err:", err)
	}
}
```

Output:

```text
{1 write report 2} | decode err: <nil>
{2 deploy 0} | decode err: <nil>
```

The round trip is exact: what `Encode` wrote, `DecodeTask` read. Note the error style — malformed lines produce errors naming the offending content (`bad task line: ...`), the habit Session 22's troubleshooting builds on.

#### Example 18.2 — The flag package, as the CLI will use it

```go
// Example 18.2 — flag parsing: build it, then run ./taskman -h.
package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	file := flag.String("file", "taskman.txt", "data file path")
	status := flag.String("status", "", "only list tasks with this status")
	flag.Parse()

	fmt.Println("file:  ", *file)
	fmt.Println("status:", *status)
	fmt.Println("args:  ", flag.Args())
	fmt.Println("joined:", strings.Join(flag.Args(), " "))
}
```

Built and run as `taskman -file demo.txt -status active add "write report"`, the real output:

```text
file:   demo.txt
status: active
args:   [add write report]
joined: add write report
```

Flag values come back as **pointers** (`*file`) — the package writes into variables it owns, and your code dereferences. And run the same binary with `-h`: the usage text listing both flags and their defaults is generated for free. That text is your CLI's first documentation.

### Guided lab

1. Wire Session 17's store to Example 18.1's encode/decode: save on exit, load on start, with a missing file treated as an empty store (`os.IsNotExist`). Round-trip drill: add three tasks, exit, restart, list — identical. 

> ***Guided lab.***
>
> Expected: byte-identical listing across the restart; the data file opens in a text editor and reads as the designed format.


2. Corruption drill: hand-edit the data file — truncate a line, write a non-numeric ID, add a blank line at the end. For each, state what your loader does and whether that is the behaviour you **want**. 

> ***Guided lab.***
>
> Expected: malformed lines error loudly (or are skipped by an explicit, commented policy); a trailing blank line never crashes the loader — blank-line handling is a decision, so make it one.


3. Flag drills: run the binary with `-h`, with an unknown flag, with a flag **after** a positional argument. Record exit behaviours. 

> ***Guided lab.***
>
> Expected: usage+exit 0 for `-h`; usage+exit 2 for unknown; the after-positional flag lands in `flag.Args()` unparsed — the "flags first" rule made visible.


### Practice exercises

- **Exercise 18.1 (core).** Round-trip a `[]Link` through your own line format; prove visits survive (compare before/after prints field by field).
- **Exercise 18.2 (core).** A loader that skips blank lines explicitly and reports the count of skipped malformed lines (a policy, in code and comment).
- **Exercise 18.3 (core).** Add a `-verbose` boolean flag that prints each loaded record; default off; `-h` shows it.
- **Exercise 18.4 (stretch).** Two flags interacting: `-file` selects the data file and `-status` filters the listing; runs against two different files must not contaminate each other (state where the isolation comes from — one process, one parsed flag set).

Solutions are in the appendix (Appendix A, Chapter 18).

### Common errors and pitfalls

- **Swallowing the not-exist case and the real-error case together.** `if err == nil { parse }` with no else hides permission failures behind an "empty store" and loses data on the next save. Distinguish `os.IsNotExist` from everything else.
- *Splitting titles on spaces or naive `Split`.* A title is user text; it contains spaces and may contain tabs. `SplitN` with a field count is the minimum viable respect for your own format.
- **Writing before validating.** Save paths that serialise a half-updated store on error paths lose good data. Complete the in-memory operation, then save.
- **Flags after positional arguments.** `taskman add -file x` treats `-file` as data, not a flag — standard `flag` behaviour, surprising exactly once (the lab makes it this once).

### Session summary

You designed the record format (tab-separated, kind first, `SplitN`-safe), round-tripped it with `os.ReadFile`/`os.WriteFile`, treated a missing file as a fresh store while surfacing real errors, and parsed CLI flags the standard way — values arrive as pointers, usage is generated, flags come first.


> ***Key points.***
>
> 
> - Format design is yours: separator that user text cannot collide with, `SplitN` to parse, round-trip tested.
> - `os.IsNotExist` = fresh start; every other error = report it.
> - `flag.Parse` once, early; flags precede positional args; `-h` is free documentation.
> - Save after the in-memory operation succeeds — never half-way.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the packages chapter at 2:22:36 shows `os` and friends inside a project; this session's `flag` work is the standard library used the same way.
- **Go Modules, Versions and Workspaces, End to End** — Ghaznix — https://www.youtube.com/watch?v=24iRLLn5ico — rewatch the opening (project layout) before the project week: Sessions 19–21 assemble everything into one module.

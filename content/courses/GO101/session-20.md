## Chapter 20 — Building the CLI I: commands and task operations

**Objectives.** Assemble the complete task manager: command table, per-command arity checking, monotonic ID allocation, save-after-success — running end to end. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### main as a translator

The `main` package of the reference build does exactly four things: parse the `-file` flag, load, dispatch one command, and translate results into terminal output (stdout for answers, stderr + exit code for failures). Each command is a function `func(args []string) error` — returning an error keeps every handler free of `os.Exit` and printing policy; `main` owns both:

- exit 0: success (including read-only commands like `list`, `stats`).
- exit 1: the command ran and failed (`no task #99`, unreadable file).
- exit 2: the invocation itself was malformed (no command, unknown command) — the same convention the `flag` package uses.

#### The dispatch table

Session 9's map-of-functions becomes the architecture:

```go
commands := map[string]func([]string) error{
	"add": cmdAdd, "list": cmdList, "done": cmdDone,
	"rename": cmdRename, "remove": cmdRemove,
	"shorten": cmdShorten, "resolve": cmdResolve, "stats": cmdStats,
}
cmd, ok := commands[args[0]]
```

Adding a command = writing one function + one map entry. Unknown commands are a comma-ok miss, reported with the usage text. Compare the if/else chain this replaces: eight branches, each a place for a typo the compiler cannot catch; the table has one lookup, type-checked entries, and the command list is data — printable for usage, testable in principle.

#### Defensive parsing, monotonic IDs

Every handler checks arity first (`usage: add <title>`), parses IDs through one `parseID` helper (so the error `task id must be a number, got "x"` is identical everywhere), and validates against the store before mutating. IDs come from the store's monotonic counter (`next++`), never from `len(tasks)+1` or `max+1` — Session 20's exercise proves why: deleting the newest task and adding another must not resurrect the deleted ID, or anything that remembered it (a user, a note, a shell history) now points at a different task.

#### Save-after-success

Handlers that mutate call `save()` **after** the in-memory operation prints its confirmation path is clear — and read-only handlers (`list`, `stats`) never save at all... one exception, made deliberately: `resolve` saves, because resolving a link increments its visit counter — a read with a side effect, named and treated as a mutation. Ordering failures honestly: if `save()` errors, the handler returns that error; the user is told their change may not have persisted rather than being shown a success that evaporates.

### Worked example

#### Example 20.1 — The command table and a handler

From the reference `main.go` (211 lines total; the load/save helpers are Session 18's code):

```go
func parseID(args []string) (int, error) {
	if len(args) < 1 {
		return 0, fmt.Errorf("missing task id")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("task id must be a number, got %q", args[0])
	}
	return id, nil
}

func cmdDone(args []string) error {
	id, err := parseID(args)
	if err != nil {
		return err
	}
	t := tasks.Find(id)
	if t == nil {
		return fmt.Errorf("no task #%d", id)
	}
	t.MarkDone()
	fmt.Printf("done #%d: %s\n", t.ID, t.Title)
	return save()
}
```

and in `main`:

```go
args := flag.Args()
if len(args) < 1 {
	usage()
	os.Exit(2)
}
cmd, ok := commands[args[0]]
if !ok {
	fmt.Fprintf(os.Stderr, "taskman: unknown command %q\n", args[0])
	usage()
	os.Exit(2)
}
if err := cmd(args[1:]); err != nil {
	fmt.Fprintln(os.Stderr, "taskman:", err)
	os.Exit(1)
}
```

Read `cmdDone` once for its discipline: arity/parse guard, existence guard (via the store's `Find` returning nil — Session 17), mutate through the pointer, print, save. Every handler is this shape; boredom here is correctness.

#### Example 20.2 — The reference session, live

A scripted run of the reference binary (each line a separate invocation — the file carries the state):

```text
$ taskman add write report
added #1: write report
$ taskman add deploy service
added #2: deploy service
$ taskman add review PRs
added #3: review PRs
$ taskman list
#1 [pending] write report
#2 [pending] deploy service
#3 [pending] review PRs
$ taskman done 1
done #1: write report
$ taskman rename 3 review the PRs
renamed #3: review the PRs
$ taskman list pending
#2 [pending] deploy service
#3 [pending] review the PRs
$ taskman remove 2
removed #2
$ taskman list
#1 [done] write report
#3 [pending] review the PRs
$ taskman done 99
taskman: no task #99        (stderr; exit code 1)
```

And the data file afterwards, complete — two lines, tabs shown as `\t` for legibility:

```text
task\t1\t2\twrite report
task\t3\t0\treview the PRs
```

Task 1's status field is `2` (`StatusDone`); task 2 is gone; task 3 kept ID 3 — the monotonic counter's fingerprint. If your build's file differs in shape, it is not wrong **aesthetically**; it fails the acceptance criteria because the format was specified. Match the spec.

### Guided lab

1. Assemble the full task half: `store` from Session 17 + encode/decode from Session 18 + handlers for add/list/done/rename/remove behind the table. Run the Example 20.2 script verbatim against a scratch file. 

> ***Guided lab.***
>
> Expected: every line matches, including the exit code of the `done 99` probe (`echo $?` shows 1) and the two-line data file.


2. ID-integrity drill: add A, B, C; remove C; add D. 

> ***Guided lab.***
>
> Expected: D is #4, not #3. If D is #3, your allocator is len- or max-derived — find it and fix it before continuing.


3. Abuse drill: no arguments; unknown command; `done` with no ID; `done x`; `rename 1` with no title; `list bogus`. For each: message on stderr, sensible exit code, data file untouched (checksum it before and after the read-only failures).

### Practice exercises

- **Exercise 20.1 (core).** A two-command dispatcher (`echo`, `count`) over a function-value table, exercised from hard-coded calls.
- **Exercise 20.2 (core).** `parseAdd(args)` returning `(string, error)` with arity and length checks; demonstrate both failures.
- **Exercise 20.3 (core).** An `Allocator` type with `NextID()`; in a comment, argue monotonic-counter versus max+1 in terms of ID reuse after deletion.
- **Exercise 20.4 (stretch).** Unknown-command handling that returns the error **with** the usage text, so a typo teaches the interface.

Solutions are in the appendix (Appendix A, Chapter 20).

### Common errors and pitfalls

- *IDs from `len` or `max`.** Both reuse deleted IDs. A counter field, incremented on Add and **restored correctly on load* (Session 21's counter rule applies to tasks too: after loading, `next` must be at least the largest loaded ID — the store's decode handles it, and the project spec tests it).
- **Saving from read-only paths.** A `list` that rewrites the file can corrupt data on a crash mid-write and always muddies "when did the file change?" Save only on mutation — with `resolve` the documented exception.
- **Exit codes as decoration.** Scripts (and users) branch on them. 0/1/2 discipline, errors to stderr, results to stdout — pipelines depend on the split.
- *Handlers printing their own errors and calling `os.Exit`.* That scatters policy across eight functions. Return errors; `main` prints once, exits once.

### Session summary

The task manager runs: a table dispatches to uniform handlers; parsing is defensive and shared; IDs are monotonic; saves follow successful mutations; exit codes and stderr carry failures. Session 21 adds the shortener behind the same table.


> ***Key points.***
>
> 
> - Handler shape: `func([]string) error`. `main` prints errors and owns exit codes (0 ok, 1 failed, 2 malformed).
> - Dispatch = a map lookup. New command = one function + one entry.
> - IDs from a monotonic counter only — restored on load.
> - Mutations save after success; reads do not save (resolve excepted, deliberately).
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the packages chapter (2:22:36) and functions chapter (1:58:37) are the two techniques this build combines.
- **Go Tutorial #9 | Go functions can return two values** — SyntaxPilot — https://www.youtube.com/watch?v=Xck3U16fmrA — ≈11 min; the `(value, error)` handler shape in miniature.

## Chapter 22 — Debugging with delve

**Session length:** about 2 hours (35 minutes theory, 85 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Drive a delve session unaided: breakpoints by location and condition, stepping, and state inspection.
- Choose breakpoints and inspection over print statements for state-heavy bugs, and justify the choice.
- Produce an inspection trail that proves where program state diverges from intent.

### Theory

#### What the debugger adds

Print instrumentation answers the questions you predicted. A debugger answers the questions the evidence raises next, without recompiling between them: stop the program at a location, inspect any variable in scope, walk the call stack, list the goroutines and their states, then step and watch the state move. For the bug classes where prints are weakest — large structured state, a wrong value whose birthplace is unknown, behaviour that depends on the path taken — the debugger is not a convenience but a different category of evidence.

Delve is Go's debugger, built for the language: it understands goroutines, the runtime's structures, and Go's expressions in its `print` command. Its working vocabulary fits on one screen: `break` (by `file:line`, by function, optionally with a condition), `continue`, `next` (step over), `step` (step into), `stepout`, `print`, `locals`, `args`, `stack`, `goroutines`. Modes follow the artefact: `dlv debug` builds and debugs a package, `dlv test` debugs a test (the mode you will use most in this course's remaining work — a failing test under the debugger, stopped at the assertion, with the production state live in front of you), `dlv exec` attaches to a built binary. The VS Code Go extension drives the same debugger through a launch configuration; the vocabulary transfers unchanged, which is why this session teaches the command line: it is the form that works everywhere, including the remote and containerised contexts GO205 will put you in.

#### The planted state bug

Session 22's lab bug is the archetype that justifies the tool. A list of tasks is sorted by title; the code then marks 'the first task' done — meaning the task with ID 1, but indexing the sorted slice at position 0, which after sorting holds a different task. The program does not crash; it silently does the wrong thing to the wrong record. Print debugging finds this eventually, by spraying values. The debugger finds it in one stop: break after the sort, print the slice, and the divergence between intent and state is simply **visible** — the inspection trail the outline demands as the deliverable is the record of that moment and the values that prove it.

### Worked examples

#### Example 22.1 — The wrong task, caught in the act

The planted state bug as a complete program: after sorting by title, index 0 is no longer task ID 1. The captured run first shows the program's wrong output, then a scripted delve session breaking after the sort and printing the slice — the moment of divergence, as data.

File: `main.go`

```go
package main

import (
	"fmt"
	"sort"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

// BUG (planted for Session 22): after sorting by title, the code updates
// tasks[0] believing it is still task ID 1. Sorting moved a different task
// to index 0.
func main() {
	tasks := []Task{
		{ID: 1, Title: "Write the report"},
		{ID: 2, Title: "Approve budget"},
		{ID: 3, Title: "Book flights"},
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].Title < tasks[j].Title })
	tasks[0].Done = true // intended: mark ID 1 done; actually marks ID 2
	for _, t := range tasks {
		fmt.Printf("ID %d %-18s done=%v\n", t.ID, t.Title, t.Done)
	}
}
```

The program's own output states the symptom: ID 2 is marked done; the report intended ID 1. The scripted delve session (commands replayed from `dlv-commands.txt` via `--init`, with `--allow-non-terminal-interactive=true` because the session is not attached to a terminal) stops at `main.go:24` — after the sort, before the mutation. `print tasks` shows the slice in its new order: Approve budget (ID 2) first, Book flights (ID 3) second, Write the report (ID 1) last. `print tasks[0]` names the victim precisely: ID 2, `Done: false`. One `next` executes line 24, and `tasks[0]` now reads `Done: true` — the wrong task, marked in front of you. No print statement was added and no code changed to learn this; the inspection trail **is** the deliverable the outline asks for. The fix belongs to the design, not the debugger — find the task by ID after sorting, or mark it before sorting — and Chapter 21's discipline closes the loop: a failing test first (assert the done flag lands on ID 1), then the fix, then this session never needs to happen again.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go install github.com/go-delve/delve/cmd/dlv@latest
go: downloading github.com/go-delve/delve v1.27.2
...(module downloads trimmed)...
[exit 0]
$ dlv version
Delve Debugger
Version: 1.27.2
Build: $Id: 360e7b2181d3da54115aaee4f569954bca95cfe3 $
[exit 0]
$ go build -gcflags='all=-N -l' -o prog . && ./prog
ID 2 Approve budget     done=true
ID 3 Book flights       done=false
ID 1 Write the report   done=false
[exit 0]
$ dlv exec ./prog
Type 'help' for list of commands.
Breakpoint 1 set at 0x4bb28a for main.main() ./main.go:24
> [Breakpoint 1] main.main() ./main.go:24 (hits goroutine(1):1 total:1) (PC: 0x4bb28a)
    19:			{ID: 1, Title: "Write the report"},
    20:			{ID: 2, Title: "Approve budget"},
    21:			{ID: 3, Title: "Book flights"},
    22:		}
    23:		sort.Slice(tasks, func(i, j int) bool { return tasks[i].Title < tasks[j].Title })
=>  24:		tasks[0].Done = true // intended: mark ID 1 done; actually marks ID 2
    25:		for _, t := range tasks {
    26:			fmt.Printf("ID %d %-18s done=%v\n", t.ID, t.Title, t.Done)
    27:		}
    28:	}
[]main.Task len: 3, cap: 3, [
	{
		ID: 2,
		Title: "Approve budget",
		Done: false,},
	{
		ID: 3,
		Title: "Book flights",
		Done: false,},
	{
		ID: 1,
		Title: "Write the report",
		Done: false,},
]
main.Task {
	ID: 2,
	Title: "Approve budget",
	Done: false,}
> main.main() ./main.go:25 (PC: 0x4bb2a2)
    20:			{ID: 2, Title: "Approve budget"},
    21:			{ID: 3, Title: "Book flights"},
    22:		}
    23:		sort.Slice(tasks, func(i, j int) bool { return tasks[i].Title < tasks[j].Title })
    24:		tasks[0].Done = true // intended: mark ID 1 done; actually marks ID 2
=>  25:		for _, t := range tasks {
    26:			fmt.Printf("ID %d %-18s done=%v\n", t.ID, t.Title, t.Done)
    27:		}
    28:	}
main.Task {
	ID: 2,
	Title: "Approve budget",
	Done: true,}
[exit 0]
```

### Reading the evidence

Example 22.1's session transcript rewards the same slow reading as any captured output in this pack. The breakpoint confirmation line (`Breakpoint 1 set at ... main.go:24`) is the session's contract: the debugger promises to stop **before** line 24 executes, and everything after depends on that 'before' — the first `print tasks` shows `Done: false` everywhere because the mutation has not happened yet. The source listing that follows the stop is delve orienting you: the `=>` marker is the next instruction, and the lines above it are the recent past — sort already executed, slice already reordered. Then the two inspections: the slice printed in full (length, capacity, every element's fields) is the moment the bug becomes undeniable — ID 2 sits at index 0 — and the single-element print isolates the victim. After `next`, the same print shows `Done: true` on that element, and the session has produced what Chapter 21 demands of any debugging claim: a reproduction, an observation at the point of divergence, and a before/after pair that a sceptic can replay from `dlv-commands.txt` alone. A debugging session that cannot be replayed is an anecdote; this one is evidence.

### Guided lab

1. Reproduce the bug by running the program: task ID 2 is marked done; the report intended ID 1.
2. Debug it with delve only — no added prints. Break after the sort, print the slice and `tasks[0]`, and write the inspection trail: breakpoints set, values observed, the exact line where state and intent diverge.
3. Fix the cause (select the task by ID, not by position — and note how the fix's shape follows from the trail).
4. Add the regression test: a case where sort order and ID order disagree, asserting the ID-selected task is the one marked.
5. Repeat the session once with `dlv test` on a failing test in your project: stop at the assertion and inspect the live state.
6. Repeat the scripted session with a breakpoint inside the sort comparator: print `i`, `j` and the two titles at three successive hits, and note what the comparator's local view can and cannot tell you versus the post-sort inspection.
7. Produce your inspection trail for the lab bug as a file artefact: commands, the values observed, the moment of divergence in one sentence — the deliverable Session 22 exists to teach.


> ***Guided lab.***
>
> Checkpoint: the delve transcript in your notes contains the divergence as observed values, the fix follows from it, and the regression test orders IDs and titles in opposition.


### Practice exercises

- **(core)** Set a conditional breakpoint that stops only for the task with a chosen ID in a loop over many tasks. Record the condition's syntax and the number of hits versus an unconditional break.
- **(core)** Use `goroutines` and `stack` in a delve session on any concurrent program from Sessions 17–18. Capture the listing and identify each goroutine's state and current function.
- **(stretch)** Write the VS Code `launch.json` configuration equivalent to your `dlv test` workflow, run the same failing test through it, and note one respect in which the two interfaces differ in what they make easy.
- **(core)** During a delve session you find the variable you need shows as optimised away. State what you rebuild and with which flags, what it costs you (name two things that change about the program under inspection), and why the session's findings still transfer to the optimised build.

### Common errors and pitfalls

Optimised builds defeat debuggers: inlining and variable elimination make locals vanish or lie. Delve invoked through `dlv debug`/`dlv test` handles the flags for you; for `dlv exec`, build with `-gcflags='all=-N -l'` as the example does, and treat a 'variable not found' from an optimised binary as a build problem, not a mystery.

Breakpoints set by line number drift as you edit; breakpoints by function name survive. During an active investigation, prefer function breakpoints plus conditions.

And the debugger's ease creates its own failure mode: wandering. The Session 21 loop still governs — walk in with a hypothesis and a named divergence point, and the session is short. Walk in to 'look around', and the state space of a real program will happily consume the afternoon.

### Session summary

Delve stops the program and lets you interrogate live state — breakpoints, stepping, `print`, `locals`, `stack`, `goroutines` — which answers the questions prints cannot predict, above all where a wrong value was born. Drive it with Session 21's discipline: a hypothesis, a divergence point, an inspection trail as evidence, then the fix and its regression test.


> ***Key points.***
>
> - `dlv test` on the failing test is the working debugger workflow.
> - Break, inspect, step: the state at the divergence point is the proof.
> - Optimised binaries hide locals; `-gcflags='all=-N -l'` for `dlv exec`.
> - The debugger does not replace the loop; it instruments its fourth step.


### Recommended videos

- **Hands on debugging with Delve** — Derek Parker, FOSDEM 2019 (conference talk). Delve's creator demonstrating the tool from basic breakpoints to goroutine debugging — the reference session for everything this chapter introduces. https://www.youtube.com/watch?v=fBH7hJL4zSU

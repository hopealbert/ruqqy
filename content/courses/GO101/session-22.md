## Chapter 22 — Reading failures: compiler errors and runtime panics

**Objectives.** Diagnose the common failure classes from their messages alone: unused declarations, type mismatches, index and nil panics, division by zero; apply a fixed troubleshooting method. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Two failure families, two reading skills

**Compile errors** are the compiler refusing to build: the message gives file, line, column and a precise claim ("cannot use 42 ... as string value"). Code with compile errors never ran — every fact you need is in the message and the named line. Read the **first** error first: later errors are often echoes of the same cause, and fixing top-down clears most of the list per fix.

**Panics** are run-time failures: the program started, then hit a state the runtime refuses (index beyond length, nil dereference, integer divide by zero, nil-map write). A panic prints its reason, then a **stack trace** — the chain of calls alive at the failure — and the process exits with status 2. Reading order: the panic line (what), then the **first frame in your code** (where — file and line), then the frames below it (how you got there: the call path). Frames in the standard library or runtime are context; your frame is the crime scene.

#### The method

Five steps, in order, every time — the discipline this session installs:

1. **Reproduce minimally.** Smallest input, smallest program. A failure you cannot reproduce is a rumour.
2. **Read the first message literally.** Quote it to yourself. It is more precise than your paraphrase of it.
3. **Localise.** Compile error: the named position. Panic: your topmost frame. Form one hypothesis about the cause — one.
4. **Fix one thing.** The smallest change that tests the hypothesis.
5. **Re-run and re-check.** The original reproduction now passes; then re-run the neighbourhood (the lab's abuse drills) to catch the sibling failure — broken program B4 below hides a **second** panic behind the first, which is why step 5 exists.

The meta-rule: error messages in Go are written to be acted on. "Declared and not used" is not an insult; it is an instruction. Programmers from ecosystems with cryptic tooling often guess first; Go rewards reading first.

### Worked examples: four broken programs, diagnosed

#### B1 — Leftovers (compile errors)

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	count := 3
	fmt.Println("starting")
}
```

Real compiler output:

```text
./main.go:7:2: "strings" imported and not used
./main.go:11:2: declared and not used: count
```

Diagnosis: two complaints, one cause — code left behind by an edit (Session 2's rules). Fix: delete the import, use or delete the variable. The fixed version is Exercise 22.1 / Appendix solution 22.1.

#### B2 — The conversion that does not exist

```go
func main() {
	var label string = 42
	fmt.Println(label)
}
```

Real compiler output:

```text
./main.go:8:21: cannot use 42 (untyped int constant) as string value in variable declaration
```

Diagnosis: Session 5's rule — there is no implicit conversion, and `string(42)` would be a **rune** conversion anyway, not digits. The correct tool is `strconv.Itoa(42)`. Note how the message names the value, its type, the wanted type and the position: everything except the fix's name, which Session 6's toolkit supplies.

#### B3 — Index out of range (panic)

```go
func main() {
	scores := []int{10, 20, 30}
	i := 5
	fmt.Println("score:", scores[i]) // index out of range
}
```

Real output:

```text
panic: runtime error: index out of range [5] with length 3

goroutine 1 [running]:
main.main()
	.../b3/main.go:10 +0x9
exit status 2
```

Diagnosis: the panic line gives the index (5) and the length (3) — the mismatch is arithmetic, not mystery; the frame gives the exact line. Fix at the source: validate `i < len(scores)` where `i` is produced, not at the print. (A recover-based catch is GO103's topic and is the wrong instinct here: the bug is the unchecked index, not the panic.)

#### B4 — Two panics, one visible

```go
func main() {
	total := 10
	count := 0
	fmt.Println("average:", total/count) // panic 1

	var t *Task
	fmt.Println(t.Title) // panic 2, hiding behind panic 1
}
```

Real output (first failure only):

```text
panic: runtime error: integer divide by zero

goroutine 1 [running]:
main.main()
	.../b4/main.go:15 +0x9
exit status 2
```

Fix the division (guard `count == 0`), re-run — and the second panic surfaces: `panic: runtime error: invalid memory address or nil pointer dereference`. B4 is the method's parable: **a fixed panic proves nothing about the rest of the program.** Re-running after every fix (step 5) is not caution; it is the only way the second failure becomes visible at all.

### Guided lab

1. Diagnosis relays: for each broken program B1–B4, write the diagnosis in the method's format (quote the message; name file:line; one hypothesis; minimal fix) **before** touching code. Then fix and verify. 

> ***Guided lab.***
>
> Expected: four written diagnoses that match the messages; B4's entry records both panics and the order they surfaced.


2. Message census: deliberately trigger each remaining classic and file its exact wording — unused variable in a **function** versus at package level (only one of these errors — which, and why?), `append` result unused, assignment mismatch from Session 8, nil-map write (Session 12's message, from memory first).
3. Stack-trace reading: take a panic three calls deep (provided helper chain) and identify, from the trace alone, the failing line and the call path that reached it.

### Practice exercises

- **Exercise 22.1 (core).** Fix B1; in a comment, state the single cause behind both compiler complaints.
- **Exercise 22.2 (core).** Fix B2 with the correct conversion function; comment on why `string(42)` would have been wrong even if it compiled here.
- **Exercise 22.3 (core).** Fix B3 by validating the index where it originates; the program prints a clear message for the out-of-range case instead of panicking.
- **Exercise 22.4 (core).** Fix B4 completely — both panics — and show the run after each fix (two runs, two outputs, in comments marked RUN 1 and RUN 2).

Solutions are in the appendix (Appendix A, Chapter 22).

### Common errors and pitfalls

- **Fixing the last error first.** Compilers report in order; cascades flow downhill from the first real mistake. Top-down.
- **Reading the paraphrase, not the message.** "Something about strings" loses to `"strings" imported and not used` at `./main.go:7:2`. Quote messages in your notes and in any help request — it is also how you will search documentation effectively.
- **Treating panics as a category of "crash" to suppress.** A panic is a precise report with a location. Suppressing it (blanket recover, ignored bounds) keeps the bug and deletes the evidence.
- **One fix, no re-run.** B4's lesson. The verification run is part of the fix.

### Session summary

Compile errors are instructions with positions; panics are reports with a reason and a call path. The five-step method — reproduce, read literally, localise, fix one thing, re-run — converts both from interruptions into information.


> ***Key points.***
>
> 
> - First error first; first frame in **your** code is the scene.
> - Panic = reason + stack trace + exit status 2.
> - Fix one hypothesis at a time, then re-run — siblings hide behind first failures.
> - Quote error messages exactly when recording or asking.
> 


### Recommended videos

- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 3:41:34 (defer, panic and recover) shows panics in motion; this course defers recover itself to GO103's error-design treatment, but the panic half is this session's material.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — revisit any single chapter whose topic produced your most frequent error this week; the census in the lab tells you which.

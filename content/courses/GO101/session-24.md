## Chapter 24 — Course review and exam preparation

**Objectives.** Consolidate the whole course against its learning outcomes; rehearse under exam conditions (timed mixed drills and a mock practical); build your personal review plan from evidence, not vibes. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### The course, as one map

Week 1 gave you the machine: toolchain and modules (Sessions 1–3), the type system with zero values, constants and conversions (4–5), strings as bytes-and-runes (6). Week 2 gave flow: decisions and loops (7), functions and the `(value, error)` contract (8–9), and the collection mechanisms — slices as views (10–11), maps and comma-ok (12). Week 3 gave structure: structs (13), methods and receivers (14), pointers (15), memory placement (16), store shapes (17), files and flags (18). Week 4 gave the profession: the project assembled (19–21), failures read fluently (22), quality gates (23), and now consolidation.

Against the programme outcomes, GO101 owns EO1 (language command — every mechanism above) and grounds EO9 (professional workflow — gates, documentation, review). The honest gaps are equally part of the map: no concurrency (GO105), no testing craft yet (GO104), no HTTP/JSON (GO103/GO106), no databases (GO201). Naming what a course did **not** teach is part of finishing it well.

#### How the final exam is shaped (and how to rehearse for it)

The exam mirrors the course's assessment model: theory 40 marks, practical 60, pass mark 70% overall (the full paper is in this pack's Exam section). Rehearsal principles:

- **Theory marks reward mechanism answers.** "What does the descriptor contain?", "What prints, and why?" — predictions with reasons, the same muscle as the labs' predict-then-run drills. Rehearse by writing predictions **before** running anything.
- **Practical marks reward a small, correct, gate-clean program** over an ambitious unfinished one. The marking scheme gives explicit credit for gofmt/vet cleanliness and for error handling at the boundaries — the habits of Sessions 8 and 23, not heroics.
- **Time discipline:** theory first (it is finite), then the practical in slices — skeleton compiling early, features in order of marks, gates before submission.

#### Building the review plan from evidence

Your error census from Session 22 and your lab notes are the syllabus of your remaining study — not the table of contents. The appendix's "what to review if you are stuck" map keys each learning outcome to the sessions and labs that repair it; work it top-down from your weakest evidence.

### Worked example

#### Example 24.1 — One program, whole course

```go
// Example 24.1 — the whole course in one small program: types and zero
// values, control flow, functions with error returns, slices, maps,
// structs, methods, pointers, and the standard slices package.
package main

import (
	"fmt"
	"slices"
)

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

func (s Status) Describe() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusActive:
		return "active"
	case StatusDone:
		return "done"
	}
	return "unknown"
}

type Task struct {
	ID     int
	Title  string
	Status Status
}

func (t *Task) MarkDone() { t.Status = StatusDone }

// longestTitle returns a pointer to the task with the longest title,
// or nil for an empty slice — nil as "absent" (Session 15).
func longestTitle(tasks []Task) *Task {
	if len(tasks) == 0 {
		return nil
	}
	best := 0
	for i := range tasks {
		if len(tasks[i].Title) > len(tasks[best].Title) {
			best = i
		}
	}
	return &tasks[best]
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "write report", Status: StatusActive},
		{ID: 2, Title: "deploy", Status: StatusPending},
		{ID: 3, Title: "review the big pull request", Status: StatusPending},
	}
	tasks[0].MarkDone()

	counts := make(map[Status]int)
	for _, t := range tasks {
		counts[t.Status]++
	}
	order := []Status{StatusPending, StatusActive, StatusDone}
	for _, st := range order {
		fmt.Printf("%-8s %d\n", st.Describe(), counts[st])
	}

	if lt := longestTitle(tasks); lt != nil {
		fmt.Printf("longest title: #%d %q (%d bytes)\n", lt.ID, lt.Title, len(lt.Title))
	}

	titles := make([]string, 0, len(tasks))
	for _, t := range tasks {
		titles = append(titles, t.Title)
	}
	slices.Sort(titles)
	fmt.Println("titles A-Z:", titles)
}
```

Output:

```text
pending  2
active   0
done     1
longest title: #3 "review the big pull request" (27 bytes)
titles A-Z: [deploy review the big pull request write report]
```

Every construct in it was some session's headline: the enum (5), struct (13), method on the enum and a pointer-receiver mutator (14), find-returning-pointer with nil for absent (15), map counting (12), counts printed in a fixed order rather than map order (12 again), byte-length awareness (`27 bytes` — Session 6's wording, chosen deliberately), and sorting a fresh slice so the source data is untouched (11). If you can narrate this program line by line, you are ready for the drills.

### Guided lab

1. Timed mixed circuit (40 minutes, closed notes): six micro-tasks drawn from the circuit themes — a string metric, a slice transform, a map aggregate, a pointer update, an error-returning parser, a tiny store. Score against the appendix solutions **after** finishing all six; note per-task time. 

> ***Guided lab.***
>
> Expected: a score and a per-topic time log — the data your review plan is built from, replacing any general feeling of readiness.


2. Mock practical (60 minutes): build a miniature of the project shape from a blank module — types, one store, two commands, persistence — to the gates standard. It will be smaller than Sessions 19–21; the shape is what is being rehearsed.
3. Write the review plan: from the circuit scores, Session 22's census, and the appendix map, list your three weakest outcomes with the specific sessions/labs that repair each, scheduled before the exam. 

> ***Guided lab.***
>
> Expected: three named outcomes, three named repairs, dates attached. "Revise slices" is not a plan; "redo Lab 11.1 and Exercises 10.1/11.1 on Tuesday" is.


### Practice exercises

- **Exercise 24.1 (core).** Mixed circuit, text half: count words longer than four letters in a sentence via `strings.Fields` and a predicate function.
- **Exercise 24.2 (core).** Mixed circuit, collections half: the per-status report over a `[]Task` (counts by status, fixed print order).
- **Exercise 24.3 (stretch).** Exam conditions, solo: the inventory practical — a price map, a basket slice, a `totalCents` returning `(int, error)`, unknown items as errors, all gate-clean. Mark yourself against the exam's practical rubric in this pack.

Solutions are in the appendix (Appendix A, Chapter 24).

### Common errors and pitfalls

- **Re-reading as revision.** Recognition is not recall. Every effective drill in this course was production — predict, write, run. Keep producing.
- **Rehearsing only strengths.** The circuit's timing log exists to route effort to weaknesses; comfort is not evidence.
- **Skipping gates under time pressure.** The practical rubric pays for them; two minutes of `gofmt`/`vet` is the cheapest marks on the paper.
- **Treating the mock as a verdict.** It is a diagnostic with a date on it. The review plan is the response; the exam is the verdict.

### Session summary

The course consolidates into one map — machine, flow, structure, profession — with named gaps owned by named later courses. Examination rehearsal is timed production against the same rubrics the real paper uses, and the review plan is built from your own error evidence via the appendix map.


> ***Key points.***
>
> 
> - Predict-before-running is the theory skill; small-correct-gate-clean is the practical skill.
> - Your census + circuit times, not the contents page, set the review plan.
> - GO101's honest boundary: no concurrency, testing, HTTP/JSON or databases yet — GO105, GO104, GO103/GO106 and GO201 own them, in that order of encounter.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — use it as a revision index: rewatch only the chapters your review plan names.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — same use: the chapter list maps closely onto Weeks 1–3 for targeted rewatching.

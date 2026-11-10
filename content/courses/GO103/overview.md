// GO103 front matter: cover, contents, how to use, syllabus.


    Go Backend Engineering Curriculum
    GO103 — Idiomatic Go
    Interfaces · Composition · Error discipline · Generics · Package design · The standard library
    
    Semester 1 · Block 2 (Programme Weeks 5–8) · Course A\
    24 sessions · 48 contact hours
  
    
    Toolchain pinned for this pack: **Go 1.27.3** (`go 1.27` in every `go.mod`)\
    Standard library only — this course introduces no third-party packages.
  


## Contents


## How to use this pack

This pack is the complete course: theory, worked examples, labs, exercises,
quizzes, the course project, and the final exam. You do not need any other
reading to complete GO103. The only external material is the short list of
verified videos at the end of each chapter, and the course stands alone
without them.

### The shape of a study day

GO103 is Course A, the first of your two daily sessions, running in parallel
with GO104 (Testing, Debugging and Code Quality). Each session is about two
hours, split roughly 35% theory and 65% hands-on. That split is printed at
the top of every chapter — protect the hands-on share. Reading about
interfaces does not build the judgement this course exists for; writing,
breaking, and refactoring code does.

The sequencing is deliberate, and it interlocks with GO104: the interfaces
and error handling you learn here in the morning are exactly the seams
GO104's test doubles and error assertions attach to in the afternoon. Do not
reorder sessions.

### Anatomy of a chapter

Each of the 24 chapters follows the same rhythm:

- **Objectives and time budget** — what you will be able to do, and how the
  two hours divide.
- **Theory** — the concept and, more importantly, the mechanism and the
  reasoning behind it. Go's design choices are argued, not just stated.
- **Worked examples** — complete, runnable programs. Every one was compiled
  and executed with Go 1.27.3; the output printed in the chapter is the
  program's real output. Type them in rather than pasting where you can —
  and always run them.
- **Guided lab** — a numbered build, usually on the running project, with
  checkpoints that tell you what you should see.
- **Practice exercises** — tagged **core** (mandatory; they feed the exercises
  grade) and **stretch** (for the top band). Statements only: full solutions
  are in Appendix A, so attempt before you look.
- **Common errors and pitfalls** — real compiler and runtime messages, and
  the fix for each.
- **Summary and key takeaways**, then **recommended videos** (verified links
  only).

### The running project

You bring your Block 1 task manager (with its link-shortener module) into
this course and refactor it, session by session, into idiomatic Go. The
finished state is the course project, **Task Manager, Idiomatically**
(specification after Chapter 24). Keep the project in its Git repository
and commit at the end of every session — several labs ask you to compare
behaviour before and after a refactor, and your history is the evidence.

Four intentionally flawed listings ship with the course's lab instructions
(the typed-nil bug of Session 2, the error-swallowing function of Session 7,
the "error chaos" listing of Session 10, and the over-generic designs of
Session 16). They are reproduced inside their chapters; you need no other
files.

### Assessment


| **Component** | **Weight** | **Form in this course** |
| --- | --- | --- |
| Session exercises | 20% | The core exercises of all 24 chapters. |
| Weekly checkpoint quizzes | 15% | Four quizzes, sat in Sessions 6, 12, 18 and 24; questions and full answers are in the Checkpoint Quizzes section. |
| Course project | 35% | Task Manager, Idiomatically — the Block 2 refactor. |
| Final exam | 30% | Theory 40% / practical 60%, held in the Week 13 assessment week. Paper and marking scheme are in this pack. |


The pass mark is 70%. If you fall short, Appendix F maps each rubric
dimension back to the sessions to re-study.

### Conventions in this pack

- Code is shown in `go` blocks. Anything labelled **(fragment)** is an
  excerpt for discussion, not a complete program; everything else runs
  as printed.
- Shell commands assume the Linux/macOS-style environment from GO101
  (Windows learners: WSL2), with the Go toolchain on your `PATH`.
- British English spelling is used in prose. Go keywords, package names,
  and error strings are, of course, exactly as the toolchain prints them.


## Course syllabus

GO101 taught you to write Go that compiles. GO103 teaches you to write Go
that a Go team would accept: small implicit interfaces and how they work
underneath, composition instead of inheritance, error handling as a
discipline, generics with a clear sense of when **not** to use them, package
design, and a working tour of the standard library packages a backend
developer uses daily — `io`, `bufio`, `os`, `time`, `strings`, and
`encoding/json`.

### Learning outcomes

On completing this course you can:

- **LO1** — Design small, behaviour-focused, consumer-side interfaces,
  satisfied implicitly; evaluate interface designs against Go
  conventions. (EO1)
- **LO2** — Explain how an interface value is represented internally
  (dynamic type + dynamic value, method dispatch) and debug the defects
  it causes, including the typed-nil trap. (EO1)
- **LO3** — Compose types with struct and interface embedding, predicting
  promoted and shadowed members, instead of modelling inheritance. (EO1, EO6)
- **LO4** — Implement a package error discipline: `%w` chains, sentinel
  errors, data-carrying error types, classification with `errors.Is` and
  `errors.As`. (EO1)
- **LO5** — Write generic functions and types with type parameters and
  constraints, and justify when generics, an interface, or concrete code
  is the right choice. (EO1)
- **LO6** — Structure a program into cohesive packages with small documented
  API surfaces, correct dependency direction, and no import cycles. (EO1, EO6)
- **LO7** — Apply the standard library idiomatically: `io`/`bufio` streaming,
  `os` file management, `strings` text processing, `time`, and
  `encoding/json` including custom marshalling and streaming. (EO1)
- **LO8** — Refactor a working program into idiomatic Go without changing
  its observable behaviour. (EO1, EO6)

### Sessions at a glance


| **Session** | **Title** | **Split** |
| --- | --- | --- |
| 1 | Interfaces as behaviour contracts | 40 / 80 |
| 2 | Interface values under the hood | 45 / 75 |
| 3 | Composition through struct embedding | 40 / 80 |
| 4 | Interface embedding, assertions, and type switches | 40 / 80 |
| 5 | Receivers, method sets, and interface satisfaction in practice | 40 / 80 |
| 6 | Interface design workshop (Week 1 checkpoint) | 30 / 90 |
| 7 | Errors as values | 40 / 80 |
| 8 | Wrapping and error chains: `%w`, `errors.Is`, `errors.As` | 40 / 80 |
| 9 | Sentinel errors and custom error types | 40 / 80 |
| 10 | Error-handling discipline and API boundaries | 45 / 75 |
| 11 | Error values across the standard library | 40 / 80 |
| 12 | Error-surface refactor (Week 2 checkpoint) | 30 / 90 |
| 13 | Generics I: type parameters and generic functions | 45 / 75 |
| 14 | Generics II: constraints and type sets | 45 / 75 |
| 15 | Generic types, methods, and the standard generic packages | 40 / 80 |
| 16 | When NOT to use generics | 45 / 75 |
| 17 | Package design I: naming, cohesion, API surface | 40 / 80 |
| 18 | Package design II: splitting a program (Week 3 checkpoint) | 30 / 90 |
| 19 | The `io` package: streaming as a design language | 40 / 80 |
| 20 | `bufio` and `os`: files done properly | 40 / 80 |
| 21 | `strings` and text processing | 40 / 80 |
| 22 | The `time` package | 40 / 80 |
| 23 | `encoding/json`: the backend's lingua franca | 40 / 80 |
| 24 | Integration studio and course review (Week 4 checkpoint) | 30 / 90 |


Splits are theory minutes / hands-on minutes in a ~120-minute session.
Checkpoint quizzes are sat inside Sessions 6, 12, 18, and 24.

### Prerequisites

GO101 completed at 70% or better: toolchain and modules, types, control
flow, functions, slices, maps, structs and methods, pointers, basic file
I/O — and your Block 1 task manager, which is this course's refactoring
subject. No concurrency is assumed or used anywhere in this course;
goroutines, channels, `sync`, and `context` belong to GO105.

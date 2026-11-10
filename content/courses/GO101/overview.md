Go Backend Engineering Curriculum
    GO101
    Go Language Fundamentals
    Course pack — 24 sessions, four weeks
    Toolchain: Go 1.27.3 (every `go.mod` in this pack declares `go 1.27`)
    
    Self-contained: all theory, worked examples, guided labs, exercises with
    solutions, checkpoint quizzes, the project specification and a final exam
    are in this document. Every Go program printed as a worked example or a
    solution was compiled and run with Go 1.27.3 during production, and the
    output shown is the output it produced.
  


## How to Use This Pack

This pack teaches one course — GO101, Go Language Fundamentals — the first course of the Go Backend Engineering Curriculum. It assumes you already programme in another language and teaches **how Go does things**, never what a loop or a variable is. Nothing in GO101 needs an external service, a database or a network connection: pure Go and the standard library throughout.

**Structure.** Twenty-four session chapters, four per week. Each chapter follows the same rhythm and is sized for a two-hour session (about 40 minutes of theory, 80 minutes hands-on):

1. **Theory** — the concepts, taught at mechanism level where it matters (slices, maps, pointers, memory).
2. **Worked examples** — complete runnable programs with their real output. Type them in; do not paste. The typing is where the syntax becomes reflex.
3. **Guided lab** — numbered steps with checkpoints (green boxes) stating what you should observe.
4. **Practice exercises** — tagged **core** (everyone) and **stretch** (when the core felt easy). Solutions, with their verified output, are in Appendix A.
5. **Common errors and pitfalls** — the failures this material reliably produces, including the exact compiler and panic messages for Week 4's diagnostic work.
6. **Session summary and key takeaways** (blue box).
7. **Recommended videos** — a small, verified list per session. Every video in this pack was checked at production time (title, creator, and length as published on its page); the full register is Appendix F material summarised per session. If a link has rotted since, the title and creator in the chapter are enough to find its successor.

**After the chapters:** four weekly checkpoint quizzes with worked answers (take each at the end of its week, closed-book, before reading the answers); the Semester 1 project specification with acceptance criteria and marking rubric; a final exam (theory 40 marks, practical 60, pass mark 70%) with its marking scheme; and appendices — all exercise solutions, a glossary, a cheat sheet, a command reference, a troubleshooting guide, and a "what to review if you are stuck" map keyed to the course's learning outcomes.

**The running project.** From Session 13 onwards you build one program — a task manager CLI with a link-shortener module (`taskman`) — in the open, session by session, until it is complete at Session 21 and gate-clean at Session 23. It is assessed as the course project (35% of the course mark). Keep a single working directory for it from Session 13; later sessions restructure and extend that same code.

**Assessment at a glance.** Session exercises 20%, quizzes 15%, project 35%, final exam 30%. Pass mark 70%. The exam and project rubrics are printed in full in their sections — read them before you need them.

**Conventions.** Code you must type appears in grey blocks with a language tag. Terminal output is in plain blocks labelled as output. Inline identifiers appear `like this`. British English is used throughout. Money, when it appears in examples, is integer cents — Session 4 explains why, with a failing float as the evidence.

**Windows learners.** Development happens inside WSL2 so your environment matches the Linux servers your code will target. Session 1 contains the complete short setup path (install WSL2, install Go inside Ubuntu, editor integration, where to keep your files). Do it once, in Session 1, before anything else.

**What this course deliberately does not teach.** Git and the development workflow (GO102), error design beyond the `(value, error)` habit, interfaces in depth, JSON and HTTP (GO103/GO106), concurrency (GO105), testing craft (GO104), databases (GO201). Where a later course owns a topic, the chapters say so at the seam rather than leaving a gap unexplained. The project's plain-text storage format, for example, is a GO101 design decision you make by hand precisely so that GO103's encoding machinery has something to be compared against.

### Learning outcomes and coverage

**Learning outcomes.** On completing GO101, you can:

1. **Set up and operate** a Go 1.27.3 development environment (including on Windows via WSL2), and use `go build`, `go run`, `gofmt` and `go vet` correctly in daily work. (EO1)
2. **Structure** a Go program as a module with well-named packages, and explain how the module system, `go.mod` and the package/import rules fit together. (EO1)
3. **Implement** programs using Go's basic types, zero values, constants and explicit conversions, and **predict** the result of conversion and arithmetic edge cases (truncation, overflow, integer division). (EO1)
4. **Implement** control flow the Go way — `if` with an initialiser statement, expression and type-free `switch`, and all forms of the single `for` loop — and **select** the idiomatic form for a given problem. (EO1)
5. **Design and implement** functions with multiple return values, variadic parameters, closures and `defer`, and **handle** returned error values as a default habit. (EO1)
6. **Analyse** slice behaviour at mechanism level — length, capacity, backing arrays, `append` growth and aliasing — and **debug** defects caused by shared backing arrays. (EO1)
7. **Implement** data-processing programs with maps, including the comma-ok idiom, and **diagnose** nil-map and missing-key behaviour. (EO1)
8. **Model** domain data with structs and methods, **choose** between value and pointer receivers, and **apply** pointers safely to mutate and share data without pointer arithmetic. (EO1)
9. **Explain** Go's memory model at working level — zero values, stack/heap allocation intuition, escape analysis and garbage collection — and **evaluate** value-versus-pointer trade-offs in real code. (EO1)
10. **Build** a small multi-package CLI application that persists data to a file, organised so later courses can extend it. (EO1)

**Coverage.** All ten outcomes serve EO1 (idiomatic, tested, structured Go), for which GO101 is the primary teaching course in the programme coverage matrix; the course project (LO10) is also the first concrete step on the project trajectory that EO10 assesses at programme level. The LO→EO coverage matrix:


  
    

|  | **EO1** | **EO2** | **EO3** | **EO4** | **EO5** | **EO6** | **EO7** | **EO8** | **EO9** | **EO10** |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **LO1** | ● |  |  |  |  |  |  |  |  |  |
| **LO2** | ● |  |  |  |  |  |  |  |  |  |
| **LO3** | ● |  |  |  |  |  |  |  |  |  |
| **LO4** | ● |  |  |  |  |  |  |  |  |  |
| **LO5** | ● |  |  |  |  |  |  |  |  |  |
| **LO6** | ● |  |  |  |  |  |  |  |  |  |
| **LO7** | ● |  |  |  |  |  |  |  |  |  |
| **LO8** | ● |  |  |  |  |  |  |  |  |  |
| **LO9** | ● |  |  |  |  |  |  |  |  |  |
| **LO10** | ● |  |  |  |  |  |  |  |  |  |


  


### Syllabus in brief

**Week 1 — The machine and the type system.** S1 Environment setup and the Go toolchain (incl. the WSL2 path). S2 Anatomy of a Go program: packages, imports, exported names, doc comments. S3 Modules and packages; `go.mod`; `go mod tidy`. S4 Variables, zero values, basic types. S5 Constants, conversions and operators: typed vs untyped constants, `iota`. S6 Strings, bytes, runes and formatting: bytes vs runes, `strings`, `fmt` verbs.

**Week 2 — Flow and collections.** S7 Control flow, the Go way: guard clauses, tagged/tagless switch, the three `for` forms. S8 Functions I: signatures and multiple return values; the `(value, error)` convention. S9 Functions II: variadic, closures and defer; function values. S10 Arrays and slices I: the model — the (pointer, len, cap) descriptor. S11 Slices II: append, aliasing and safe copying; the `slices` package. S12 Maps: comma-ok, nil maps, deterministic output.

**Week 3 — Structure and the system.** S13 Structs I: modelling data — the domain types (`Task`, `Link`). S14 Methods and receiver choice. S15 Pointers I: addresses and indirection: nil discipline, find-returns-pointer. S16 Pointers II and memory-model basics: stack, heap, escape analysis. S17 Collections of structs: slices and maps of domain data — slice store vs map store. S18 File I/O and command-line input: a designed plain-text format; the `flag` package.

**Week 4 — The project and the profession.** S19 Multi-package organisation and documentation: package layout, `go doc`. S20 Building the CLI I: commands and task operations — the task manager CLI. S21 Building the CLI II: the link-shortener module (base-62 codes, the counter rule). S22 Reading failures: compiler errors and runtime panics — the five-step method. S23 Consolidation lab: finish, refactor, document — code quality gates and professional habits. S24 Course review and exam preparation.

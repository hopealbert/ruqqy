// GO105 front matter: cover, contents, how to use, syllabus.

    Go Backend Engineering Curriculum — Semester 1, Block 3
    GO105\ Concurrency in Go
    Goroutines and the scheduler · Channels · `select` · the `sync` package · `context` · Pipelines, fan-out/fan-in and worker pools · `errgroup` · Data races, deadlocks and goroutine leaks · Deterministic concurrent testing and honest benchmarks
    

| **Course** | GO105 — Concurrency in Go (Slot A, parallel with GO106) |
| --- | --- |
| **Contact time** | 24 sessions × ~2 hours = 48 hours, over programme weeks 9–12 |
| **Toolchain** | Go 1.27.3, pinned in every `go.mod` as `go 1.27` |
| **External packages** | One: `golang.org/x/sync` (for `errgroup`, Session 18). Everything else is the standard library. |
| **Running project** | The task manager with a link-shortener module — this course builds its concurrency core, `taskcore` |
| **Exit outcomes** | Primary: EO2 (concurrency without races or leaks). Supporting: EO7 (in-process foundations of queues and jobs) |


    Every program in this pack was compiled and run with Go 1.27.3, is `gofmt`- and `go vet`-clean, and is shown with its real captured output — including the deliberately broken programs in the failure-mode chapters, whose race-detector reports and deadlock dumps were captured from real runs and are labelled as such wherever they appear.


## How to use this pack

This pack is the whole course. You do not need a search engine, the official documentation, or any other book to finish it: the only external material is the small set of verified videos listed at the end of some chapters, and every chapter stands on its own if a video is unavailable.

### The shape of a study day

GO105 is session 1 of your day (Slot A); GO106 is session 2. A GO105 session is about two hours: roughly 40 minutes of theory and 80 minutes with your hands on the keyboard. Each chapter tells you its own split at the top. Work the chapters in order — the sequencing is the course. Later chapters use earlier machinery without re-teaching it, and the failure-mode week (Sessions 19–22) assumes you have written every program in Weeks 1–3 yourself, not just read them.

Inside each chapter you will find, in this order: objectives and time budget; the theory, with mechanisms before usage; worked examples — complete runnable programs with line-by-line commentary and their real output; a guided lab with checkpoints; practice exercises (core and stretch — solutions are in Appendix A, and you should attempt each exercise before reading its solution); the common errors and pitfalls for the session's topic, with real compiler and runtime messages; a summary with a key-takeaways box; and, where a recording passed verification, recommended videos.

### Ground rules this course teaches by

- **No sleep-based synchronisation.** From Session 6 onward, `time.Sleep` is never accepted as a way to make concurrent code "work" — in labs, in tests, or in the project. Sleeps appear only as simulated work or in settling polls inside leak checks, and the text says so each time.
- **The race detector is not optional.** Any program in this course that shares memory is expected to run clean under `-race`. Chapters show you the detector's reports on deliberately broken code so that you learn to read them before your own code produces one.
- **Every goroutine has a named exit.** If you cannot say, for each goroutine you launch, exactly what makes it return, the design is unfinished. The project grades this explicitly.
- **Broken code is labelled.** Programs that race, deadlock or leak on purpose say `DELIBERATELY` in their first comment and in the surrounding text. Nothing broken is presented as correct, ever.

### Assessment at a glance

Session exercises 20% · Weekly checkpoint quizzes 15% (four quizzes, in the Quizzes part of this pack) · Course project `taskcore` 35% (specification in the Project part) · Final exam 30% (theory 40% / practical 60%; paper and marking scheme in the Exam part). Pass mark: 70%. If a checkpoint goes badly, Appendix F maps each topic to the chapter and section to review before you move on.

### Environment

You need Go 1.27.3 and nothing else: no database, no Docker, no network service. Every lab is a local program. Set `PATH` to your Go installation, create one scratch module per session (the chapters show the `go mod init` line where it matters), and keep the race detector close: `go run -race .` and `go test -race ./...` are the two commands this course runs most.

## Course syllabus

GO105 is a mechanisms-first study of Go's concurrency model: how the runtime scheduler multiplexes goroutines onto operating-system threads, how channels synchronise and transfer data (and ownership) between goroutines, how the `sync` package protects shared memory when communication is the wrong tool, and how `context` propagates cancellation and deadlines through a tree of work. Every primitive is introduced with the failure it prevents; every pattern is built by hand before it is named; and the second half of the course is dominated by the failure modes — data races, deadlocks, goroutine leaks — and the tooling that detects them. A judgement thread runs throughout: "share memory by communicating" is a preference, not a law, and you will measure both designs before being asked to choose between them.

**Prerequisites:** GO103 (Idiomatic Go). Assumed from GO101: modules, structs, methods, slices, maps, pointers, basic file I/O. Assumed from GO104: table-driven tests, benchmarks with `testing.B`, operating the race detector, `go vet`. Assumed from GO102: what a process, a thread and blocking I/O are at operating-system level. Not assumed: HTTP (GO106), databases (GO201), queues or gRPC (GO204).

**Learning outcomes.** On completing GO105 you can: (LO1) explain the GMP scheduler model and predict how a program's goroutines block, resume and interleave (EO2); (LO2) implement producer–consumer programs with unbuffered and buffered channels, applying the closing rules and ownership discipline, and justify each capacity (EO2); (LO3) design and build multi-stage pipelines with fan-out, fan-in and worker pools that terminate completely under cancellation (EO2, EO7); (LO4) protect shared state with Mutex/RWMutex, Once and atomics, and evaluate — with a benchmark — when shared memory beats channels and when it does not (EO2); (LO5) propagate cancellation, deadlines and timeouts with `context`, following the context discipline rules (EO2); (LO6) coordinate goroutine groups with `errgroup`, propagating the first error and bounding concurrency (EO2, EO7); (LO7) diagnose data races, deadlocks and goroutine leaks from race reports, stack dumps and goroutine profiles, and fix each at its design cause (EO2); (LO8) write deterministic tests for concurrent code that pass under `go test -race -count=10` (EO2); (LO9) measure competing concurrent designs and select one from measured contention and throughput (EO2). LO1–LO9 serve EO2; LO3 and LO6 also serve EO7.

**Outcome coverage matrix** (● = this learning outcome serves the exit outcome):


| **Learning outcome** | **EO2 — Concurrency without races or leaks** | **EO7 — gRPC, queues, background jobs** |
| --- | --- | --- |
| LO1 | ● |  |
| LO2 | ● |  |
| LO3 | ● | ● |
| LO4 | ● |  |
| LO5 | ● |  |
| LO6 | ● | ● |
| LO7 | ● |  |
| LO8 | ● |  |
| LO9 | ● |  |


**The 24 sessions.** Week 1 (Sessions 1–6): why Go concurrency looks like this; the GMP scheduler; channels I (synchronisation by communication); channels II (buffering, capacity, closing rules); channel direction, ownership and the done channel; `sync.WaitGroup` and its traps. Week 2 (Sessions 7–12): `select`; timeouts, timers and tickers; data races and the memory model; Mutex and RWMutex with the channels-vs-mutex judgement; the rest of `sync` (Once, Pool, Map, Cond); atomics. Week 3 (Sessions 13–18): `context` I (cancellation); `context` II (deadlines, causes, values discipline); pipelines I (stages and generators); pipelines II (fan-out and fan-in); worker pools and backpressure; `errgroup`. Week 4 (Sessions 19–24): deadlocks; goroutine leaks; deterministic concurrent testing; measuring concurrency; project studio I; project studio II, review and exam preparation.

**Weekly checkpoints.** CP1 (after Session 6): quiz 1 + the parallel wordcount in both coordination styles. CP2 (after Session 12): quiz 2 + the three-way registry comparison with benchmark table and rationale. CP3 (after Session 18): quiz 3 + the errgroup batch validator, hand-rolled and library versions. CP4 (Session 24): quiz 4 + the course project submission review.

**Tools and environment.** Go 1.27.3; standard library (`sync`, `sync/atomic`, `context`, `time`, `runtime`, `runtime/pprof` for the goroutine profile), the race detector, `go vet` (including `copylocks` and `lostcancel`), `GODEBUG=schedtrace` scheduler traces and SIGQUIT stack dumps as diagnostic instruments; one external package, `golang.org/x/sync`.

## Chapter 18 — Structuring the service

**Objectives.** By the end of this session you can lay out a small service conventionally; explain what the `internal` rule actually enforces, with evidence; wire dependencies explicitly in `main`; and implement configuration with a clear precedence of flags over environment over defaults.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### The layout is a convention with one rule in it

```
taskmanager/
  go.mod
  cmd/
    taskd/        main.go — the server binary
    taskd-gin/    main.go — Chapter 20's port, same module
  internal/
    tasks/        task.go, filestore.go, handlers.go, decode.go,
                  validate.go, middleware.go (+ tests)
```

`cmd/<name>` holds one `main` package per binary — thin: parse configuration, construct the pieces, wire them, run. `internal/` holds the real code. Everything else (where packages sit, what they are called) is convention and taste; `internal` is the one part with **language-level force**: the compiler forbids imports of an `internal` package from outside the tree rooted at its parent. This is not a comment or a linter preference — it is an error, and this pack has the receipt. The Gin port was first attempted as a separate module outside the project, importing the task code, and the build failed with:

```
use of internal package taskmanager/internal/tasks not allowed
```

The port moved inside the module as `cmd/taskd-gin` — the correct outcome, arrived at by enforcement rather than discipline. That is `internal` doing its job: your domain code cannot accidentally become someone else's (or some other binary's) public dependency.

Rules of thumb the layout encodes: `main` wires, packages work; dependencies flow one way (cmd → internal, never the reverse); no package-level mutable state (stores, loggers and configuration are constructed values passed in — the global-state mistakes of Chapter 2, at project scale).

#### Configuration with precedence

The service has two settings: listen address and data file. Sources, in descending precedence:

1. **Flags** — `-addr`, `-data`: explicit, per-invocation, wins over everything.
2. **Environment** — `TASKD_ADDR`, `TASKD_DATA`: the deployment's standing configuration.
3. **Defaults** — `:8080`, `tasks.json`: sane on a developer's machine.

Implemented in one small idiom — the flag's **default value** is computed from the environment:

```go
addr := flag.String("addr", envOr("TASKD_ADDR", ":8080"), "listen address")
dataFile := flag.String("data", envOr("TASKD_DATA", "tasks.json"), "task data file (JSON)")
flag.Parse()
```

Why this order: flags are the most specific human intent (someone typed them for this run); environment belongs to the deployment; defaults are the fallback that makes `go run ./cmd/taskd` just work. Twelve-factor orthodoxy prefers environment only; flags-over-env is the pragmatic superset for a binary a developer also runs by hand — whichever you choose, **one** documented precedence, implemented in exactly one place, printed at startup ("listening on … / data file …") so a misconfigured deployment announces itself in its first log lines.

#### Wiring in `main`

```go
store, err := tasks.OpenFileStore(*dataFile)
if err != nil { log.Fatalf("open store: %v", err) }
h := &tasks.Handlers{Store: store}
mux := http.NewServeMux()
h.Routes(mux)
handler := tasks.Chain(mux,
	tasks.RequestID, tasks.Logging, tasks.Recovery,
	tasks.Timeout(10*time.Second))
```

Every dependency is visible in one screenful: the store's construction can fail (Chapter 17's loud startup), the handlers receive it by injection, the routes register on an owned mux, the chain wraps it. Nothing is hidden in an `init()`, nothing is fetched from a global. When Chapter 23's black-box tests assemble the same pieces through exported seams, they will be re-running this wiring with a test store — the structure is what makes that trivial.

### Guided lab: the restructure

1. Move the project into the layout above (if your working copy grew organically, this is the tidying commit): `cmd/taskd/main.go`, `internal/tasks` for everything else. The API's behaviour must not change: re-run the full probe cycle.
2. Implement the flag/env configuration exactly as shown; verify all three layers: default run; `TASKD_ADDR=:18099 go run ./cmd/taskd`; `TASKD_ADDR=:18099 go run ./cmd/taskd -addr :18100` — the flag wins; record which port answers in each case.
3. Print the effective configuration at startup and confirm the log line matches the port that actually answers.


> ***Guided lab.***
>
> Checkpoint: probes pass post-restructure; the three-layer configuration experiment is recorded with the winning source named in each case; a deliberate corrupt data file still stops startup loudly (Chapter 17's policy surviving the move).


### Practice exercises

1. **(core)** Build the layout from scratch for a scratch service: `cmd/demo` plus `internal/greet`, with the greeting logic in the internal package and `main` only wiring. Confirm from a second scratch module that importing the internal package fails with the compiler's own message.
2. **(core)** Implement configuration precedence as a pure `resolve(flagVal, envVal, def string) string` function with a table test covering all combinations, then wire it into a scratch `main`.
3. **(core)** Extend `/health` to report the data file path and task count. Decide what it must never report (absolute paths on a shared host? internal state?) and justify your final field list in two sentences.
4. **(stretch)** Add a `-version` flag reporting the module version from `runtime/debug.ReadBuildInfo`, and record what it prints under `go run` versus a `go build` binary — and why they differ.

### Common errors and pitfalls

- **A "utils" or "common" package.** The layout's failure mode: everything shared, nothing owned. Packages are named for what they contain (`tasks`), not for their relationship to other code.
- **Configuration read in five places.** One construction point in `main`, passed down as values. A package that calls `os.Getenv` deep inside itself is untestable and surprising.
- *Fat `main`.* Business logic creeping into `cmd/` because it is "just wiring" — then duplicated when the second binary arrives (Chapter 20's port reuses `internal/tasks` wholesale; imagine it reusing copy-pasted logic instead).
- *Relying on `init()` for setup order.* Invisible, untestable, and unordered across packages. Construction in `main` is boring on purpose.

### Session summary

`cmd/` wires, `internal/` works, and the compiler enforces the boundary — this pack carries the failed-import receipt to prove it. Configuration resolves flags over environment over defaults, in one place, announced at startup. The structure is what lets tests, and later a second binary, assemble the same pieces without duplication.


> ***Key points.***
>
> 
> - One binary per `cmd/<name>`; `main` constructs and wires, nothing more.
> - `internal` is compiler-enforced: outside imports fail the build.
> - Precedence: flags > environment > defaults, implemented once, logged at startup.
> - No globals, no `init()` setup: dependencies are values passed in.
>

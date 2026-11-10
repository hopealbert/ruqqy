## Chapter 4 — Dependency direction and boundaries

**Objectives.** State the dependency rule precisely; classify every capstone package as policy or detail; find every place policy currently imports detail.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: imports must point at stability

Chapter 1 divided the service into **policy** — the business rules, which change slowly and deliberately — and **details** — drivers, frameworks, wire formats, which change often and for technical reasons. This chapter turns that into one precise, checkable rule:


> ***Key points.***
>
> 
> **The dependency rule.** Source-code dependencies point from detail toward policy, never the reverse. Policy code must not import detail code. Equivalently: the things that change slowly must not know the names of the things that change quickly.
> 


Why direction matters more than mere separation: if the order rules import `pgx`, then swapping the database driver — or upgrading it through a breaking change — edits the order rules. If instead the database adapter imports the order rules, the driver lives entirely inside the adapter and the rules never hear about it. Same two packages, opposite arrows, completely different change costs. Separation without direction is decoration.

What is a "layer" in Go? Not a framework tier and not a folder name — a **package grouping plus an import discipline**. The grouping is `domain`, `app`, `adapters`, `config` (or your own names); the discipline is the set of allowed arrows between them. The final structure this course builds has exactly these arrows:


| **Package** | **May import** | **Must never import** |
| --- | --- | --- |
| `internal/domain/...` | standard library; other domain packages | adapters, app, pgx, Gin, Redis clients |
| `internal/app` | domain; standard library | adapters, pgx, Gin, Redis clients |
| `internal/adapters/...` | app, domain; their own technology (pgx in postgres, Gin in httpapi) | each other |
| `internal/config` | standard library; the YAML library (Chapter 14) | everything else in the module |
| `cmd/orders` (main) | everything — it is the composition root | — |


Two subtleties keep the rule honest rather than ritualistic.

**First: the standard library is allowed in the domain.** A `Money` type that cannot use `time` or `fmt` is a modelling exercise, not a domain. The rule targets **volatile third-party details** — the driver whose API churns, the framework whose version you do not control. The standard library is the most stable dependency a Go program has. (Misconception 5 in the syllabus exists because this point is so often missed.)

**Second: boundaries inside one module are the default; separate modules are rare.** Splitting code into multiple Go modules creates versioning, release and replace-directive overhead that buys enforcement you mostly already have from `internal/` plus the fitness function of Chapter 20. At this scale, a team reaching for a second module is usually treating an organisational problem (ownership, review discipline) as a tooling problem.

Stable things belong at boundaries; volatile things hide behind them. The next chapters make that concrete: ports (Chapter 9) are the stable boundary declarations, adapters (Chapters 10, 12) the volatile implementations parked behind them, and the composition root (Chapter 11) is the one place permitted to know both sides.

### Worked example: the violation census

Apply the rule to the before-service. It has one package, so "policy imports detail" is everywhere by construction — but the census is still worth doing precisely, because it produces the backlog Weeks 2–4 will burn down. In the before code:

- **Handlers import the framework and drive storage directly.** `handlers.go` imports `github.com/gin-gonic/gin` and, in the same functions, runs SQL through the global pool's transactions. The function `placeOrder` parses JSON, checks stock (policy), applies a bulk discount (policy), and writes three tables (detail) — one function holding both sides of the boundary that does not exist yet.
- **Storage types shape the API.** `model.go`'s structs are simultaneously database rows and JSON responses: `unit_price` and `created_at` are storage naming leaking to clients (Chapter 5 traces this fully).
- **Configuration is read at the point of use.** The two `os.Getenv` sites found in Chapter 1 are boundary violations of a quieter kind: the environment — the ultimate detail, different on every machine — is consulted from inside storage code, so no component can be constructed in a test without arranging the process environment first.
- **Auth state is a global.** `auth.go` keeps the token map in a package variable consulted by middleware. Any test of the middleware inherits whatever the global currently holds.

And the proof that the census is about **direction**, not about banning imports: in the finished restructure, the dependency count **rises** from 351 to 374 (`go list -deps ./cmd/orders`), because the adapters now link pgx, Gin and the Redis client into one binary. Nothing was removed; everything was **aimed**. The domain's own dependency set, by contrast, collapses to the standard library — which is the number that changed in the way that matters.

### Guided lab: build the boundary-violation backlog

Work in your capstone; write `docs/boundary-backlog.md`.

+ From Chapter 1's audit, list every package and classify it: policy, detail, or mixed. Mixed packages are the interesting rows — note which rules and which details cohabit.
+ Hunt violations mechanically: for each policy or mixed package, list its imports (`go list -f "{{.Imports}}" ./...`) and flag every import of a driver, framework, or transport type. Add the non-import violations grep cannot see as imports: package-level mutable state, `os.Getenv` outside startup, SQL strings outside storage code.
+ For each violation, record: where it is, which rule it breaks, the concrete change it would make expensive (name a plausible change, not "maintainability"), and the session of this course that fixes it (Chapters 7–17 map onto them).
+ Sanity-check your backlog against Chapter 6's target architecture when you write it next session: the backlog is the work list; the target is the destination.


> ***Guided lab.***
>
> 
> Every violation row names a file, an import or global, and a specific expensive change. Rows that say "handlers are messy" go back for evidence. The backlog should be long enough to be slightly uncomfortable — that is what an honest census of a working service looks like.
> 


### Practice exercises

+ **(core)** A teammate argues the domain should also avoid importing `context` because "contexts come from HTTP requests". Evaluate the argument in a paragraph: is `context` a volatile detail or stable infrastructure, and what would purging it cost the modelling?
+ **(core)** For each import, decide **allowed** or **violation** in the course's final structure, with a one-line reason: domain/order imports `time`; app imports `orders/internal/domain/order`; httpapi imports pgx; postgres imports `app`; main imports `rediscache`; config imports `gopkg.in/yaml.v3`.
+ **(stretch)** Your service must call an external pricing API whose client SDK is notoriously unstable. Sketch where the SDK may be imported, what the rest of the service sees instead, and which chapter's mechanism you are applying.

### Common errors and pitfalls

- **Confusing separation with direction.** Two packages with an arrow pointing the wrong way are worse than one package: the boundary exists but protects nothing, and now there is mapping code too.
- **Classifying by folder name instead of by change behaviour.** A package called `domain` that imports pgx is a detail with a policy costume. Classify by what it imports and how fast its contents change.
- **Banning the standard library from the domain.** Over-purification produces domains that model nothing real, and teaches the team to route around the rule.
- **Reaching for multiple modules.** Versioning pain is a high price for enforcement that `internal/` and a fitness function already provide inside one module.

### Session summary


> ***Key points.***
>
> 
> - The dependency rule: imports point from detail toward policy; policy never imports detail. Direction, not separation, is what protects the rules from technology churn.
> - A layer in Go is a package grouping plus an import discipline — an allowed-arrows table you can check mechanically.
> - The standard library is stable infrastructure and is welcome in the domain; volatile third-party types are what the rule excludes.
> - One module is the default; `internal/` plus executable checks enforce boundaries without multi-module overhead.
> - The census product — the boundary-violation backlog — is the work list for the rest of the course.
> 


### Recommended videos

- **Clean Code — Uncle Bob / Lesson 5** — Robert C. Martin (Coding Better World Together), ≈2 h 5 min. [youtube.com/watch?v=sn0aFEMVTpA](https://www.youtube.com/watch?v=sn0aFEMVTpA) — Watch 1:34:53 for the Dependency Rule stated formally, and 1:39:10, "the database is a detail", for this chapter in the author's own terms.
- **Uncoupling • Michael Nygard • GOTO 2018** — Michael Nygard (GOTO Conferences), duration not displayed on the video page. [youtube.com/watch?v=esm-1QXtA2Q](https://www.youtube.com/watch?v=esm-1QXtA2Q) — Watch for accidental coupling: dependencies you took on without deciding to, which is what most backlog rows turn out to be.

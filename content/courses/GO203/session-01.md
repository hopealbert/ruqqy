## Chapter 1 — Why architecture is the management of change

**Objectives.** Define coupling and cohesion operationally — as things you can measure, not slogans. Measure both in your own capstone. Identify its three most change-sensitive areas, with evidence.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: architecture is a bill you pay later

A working program and a well-structured program are the same program today. They diverge on the day something changes — a price rule, a storage engine, a second transport — and the change costs an afternoon in one and three weeks in the other. Architecture is the discipline of deciding, in advance, **which changes will be cheap**. Everything else in this course — layout, ports, aggregates, fitness functions — is a mechanism serving that one idea.

Two words carry the whole analysis, and both are usually taught as vibes. Here they are as measurements.

**Coupling** is the extent to which a change in one place forces changes in others. You cannot see coupling by reading one file; you see it in three kinds of evidence:

- **The import graph.** If package A imports package B, A's code cannot change its use of B without B's cooperation, and B cannot change its exported shape without breaking A. `go list` prints this graph exactly. The import graph is the true architecture of a Go program, whatever the README claims.
- **Shared mutable state.** A package-level variable is an invisible import: every function that touches it is coupled to every other, with no import line to grep. Globals are the coupling that hides.
- **Change scatter.** Look at the last 20 commits. If a typical feature touches six packages, those packages are coupled in practice, however clean the diagram looks. History is the ground truth of coupling.

**Cohesion** is the extent to which the things inside one boundary belong together — operationally: the things that change together for the same reason live together, and a package can be described in one sentence without the word "and". A package whose honest description is "HTTP handlers and SQL and pricing rules" is three packages wearing one coat.

One more distinction organises the whole course. Some parts of a service are **policy**: the rules of the business (an order needs at least one line; stock cannot go negative). Policy changes when the business changes — slowly, deliberately. Other parts are **details**: the database driver, the HTTP framework, JSON field names. Details change when technology changes — often, and for reasons that have nothing to do with the business. Good structure keeps policy insulated from details, so a detail change does not rewrite the rules. Chapter 4 turns this into a precise rule about import direction; this chapter's job is to make you able to **see** the current state of your own code.


> ***Watch out.***
>
> 
> "It compiles and the tests pass" is not evidence of good structure. Tests prove behaviour today; structure decides the price of behaviour tomorrow. A one-package service with a global database handle passes its tests exactly as well as a layered one — until the first change that crosses the grain.
> 


### Worked example: auditing the "before" service

The reference before-service is the capstone as GO201/GO202 left it: one package (`package main`), four files. Here is its `main.go`:

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := connect(); err != nil {
		log.Fatal(err)
	}
	if err := migrateAndSeed(context.Background()); err != nil {
		log.Fatal(err)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/products", listProducts)
	authed := r.Group("/", authRequired())
	authed.POST("/orders", placeOrder)
	authed.GET("/orders/:id", getOrder)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on :" + port)
	log.Fatal(r.Run(":" + port))
}
```

And the storage layer's centrepiece, in `store.go`:

```go
// DB is a package-level pool: every function in the program reaches for
// it directly. Session 1's audit counts the places that touch it.
var DB *pgxpool.Pool

func connect() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://postgres:curriculum@localhost:5432/curriculum"
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	DB = pool
	return nil
}
```

Now the audit itself — three commands, run over this module for real:

```text
$ go list ./...
capstonebefore
$ grep -rn "DB\." --include="*.go" . | wc -l
6
$ grep -rn "os.Getenv" --include="*.go" .
./store.go:16:	url := os.Getenv("DATABASE_URL")
./main.go:24:	port := os.Getenv("PORT")
```

Read what those three numbers say:

- **One package.** `go list ./...` prints a single line. There is no import graph to draw — every function can call every other function, and the only boundary is the file the code happens to sit in.
- **Six touchpoints on a global.** Six places in the code reach for the package-level `DB`. Each is a function you cannot test without a database, and none of them declares the dependency in its signature. The dependency is real; it is just invisible to the compiler and to a reader.
- **Configuration read where it is used.** `os.Getenv` appears in `store.go` and `main.go` — the environment is consulted deep inside the program, at the moment of use, with a hard-coded fallback URL (including credentials) in the source. Chapters 13–14 exist because of these two lines.

The dependency count completes the picture:

```text
$ go list -deps . | wc -l
351
```

One package, 351 packages in its transitive dependency set (Gin, pgx and their trees). That number is not itself a defect — the restructured service in this course has 374 — but in a single-package program **all** of those dependencies are available to **every** line of code, including the pricing rules. There is no place where "the rules live" that the database driver cannot reach.

Finally, the behaviour audit. The before-service was booted against PostgreSQL and exercised:

```text
$ curl -s localhost:18099/products
[{"id":1,"sku":"MUG-001","name":"Enamel mug","price":12.5,"stock":40},{"id":3,"sku":"POT-900","name":"Steel teapot","price":42,"stock":6},{"id":2,"sku":"TEA-250","name":"Tea, 250g","price":8.75,"stock":25}]
$ curl -s -X POST localhost:18099/orders -H "Authorization: Bearer <token>" -d {"lines":[{"sku":"MUG-001","qty":2},{"sku":"TEA-250","qty":1}]}
{"id":1,"lines":[{"sku":"MUG-001","qty":2,"unit_price":12.5},{"sku":"TEA-250","qty":1,"unit_price":8.75}],"status":"placed","total":33.75}
$ curl -s -X POST localhost:18099/orders (no token)
{"error":"missing bearer token"}
$ curl -s -X POST localhost:18099/orders (9 teapots, only 6 in stock)
{"error":"insufficient stock for POT-900: have 6, need 9"}
```

It works. Prices total 33.75 correctly; stock is checked; the token is enforced. That is precisely the point of this chapter: **the defects are structural, not behavioural.** The stock rule lives inside an HTTP handler, interleaved with SQL; the response shape leaks storage naming (`unit_price`, `created_at`) to clients; the total is computed in `float64` (Chapter 7 shows what that costs). None of that shows up until you try to change something.

### Guided lab: audit your own capstone

Work in your capstone repository. Produce `docs/audit-go203.md`.

+ Run `go list ./...` and `go list -deps ./cmd/...` (or your binary's path). Record the package list and the dependency count.
+ Draw the real import graph by hand from `go list -f "{{.ImportPath}}: {{.Imports}}" ./...` output, restricted to your own module's packages. External dependencies collapse into one box per library.
+ Grep for shared state and scattered configuration: `grep -rn "^var " --include="*.go" .`, `grep -rn "os.Getenv" --include="*.go" .`, and count direct touches of any package-level handles.
+ Change scatter: take the last 20 commits (`git log --name-only -20`) and tabulate which packages each commit touched. Mark commits that touched three or more packages.
+ Write the audit note: import graph, change-scatter table, and your **top three coupling hotspots** — each with the evidence (a count, a commit pattern, a grep result), not an impression.


> ***Guided lab.***
>
> 
> Your audit note names three hotspots, and for each one you can point at the tool output that convicts it. If a hotspot's evidence is "this file feels messy", keep digging until it is a number or a commit pattern.
> 


### Practice exercises

+ **(core)** Repeat the dependency count for one Semester 1 project (the task manager with a link-shortener module). Compare its `go list -deps` count and package count with the capstone's, and write two sentences on what the difference does and does not prove.
+ **(core)** Pick one recent feature commit in the capstone and list every package it touched. For each package, write whether the touch was **essential** (the feature genuinely concerned it) or **accidental** (fallout from coupling). Accidental touches are your change-scatter cost.
+ **(stretch)** Find a change you made during GO201 or GO202 that was harder than expected. Write a short post-mortem: what did you have to touch that you did not expect to, and which structural property of the code caused it?

### Common errors and pitfalls

- **Auditing by reading instead of measuring.** An hour of `go list` output beats a day of impressions. Every claim in the audit note needs a command behind it.
- **Counting files instead of boundaries.** Ten files in one package is still one package. Coupling lives between packages and around globals, not between files.
- **Treating the dependency count as a score.** 351 vs 374 dependencies tells you almost nothing alone; **where** those dependencies are reachable from is the finding.
- **Skipping the git history.** The import graph shows potential coupling; change scatter shows realised coupling. You need both — a hotspot is where they agree.

### Session summary


> ***Key points.***
>
> 
> - Architecture is the management of future change cost; behaviour today is identical in good and bad structure.
> - Coupling is measured three ways: the import graph, shared mutable state, and change scatter in git history.
> - Cohesion means: things that change together for the same reason live together, describable in one sentence.
> - Policy (business rules) changes slowly; details (drivers, frameworks) change often. Structure exists to insulate the first from the second.
> - The reference before-service: 1 package, 351 transitive dependencies, 6 touchpoints on a global `DB`, configuration read at point of use — and fully working behaviour.
> 


### Recommended videos

- **Clean Code — Uncle Bob / Lesson 5** — Robert C. Martin (Coding Better World Together), ≈2 h 5 min. [youtube.com/watch?v=sn0aFEMVTpA](https://www.youtube.com/watch?v=sn0aFEMVTpA) — Watch 31:50 for the goal of architecture stated as change economics: the system's shape should make behaviour easy to change, not merely easy to write once.
- **Uncoupling • Michael Nygard • GOTO 2018** — Michael Nygard (GOTO Conferences), duration not displayed on the video page. [youtube.com/watch?v=esm-1QXtA2Q](https://www.youtube.com/watch?v=esm-1QXtA2Q) — Watch for the taxonomy of coupling, essential versus accidental: the distinction this chapter's audit measurements are trying to get at.

## Final exam — GO203

The exam carries 30% of the course grade: theory 40%, practical 60%. Pass mark for the course overall is 70%. The theory paper is closed-book, 60 minutes. The practical is a timed sitting (3 hours) with the module cache and documentation available; the provided test suite must stay green throughout, and the work is submitted as a repository with git history intact.

### Part A — Theory (40 marks)

#### A1. Evaluate two sketches (14 marks)

Two services are described. For each: state which structure you would choose (flat/layered, or hexagonal in the course's sense), price the choice against the service's size, lifespan and change rate, and name the first thing that would make you revisit it.

**Sketch 1.** A pricing service for a retailer: 9 HTTP endpoints, ~40 business rules that change monthly (promotions, regional pricing), one PostgreSQL database, one team of four, expected lifespan 5+ years. A second sales channel (marketplace API) is planned for next year.

**Sketch 2.** A one-off data-migration utility: reads a legacy CSV export, validates rows, writes them to the new system's database. Written by one developer, run for a weekend per client onboarding (about six times a year), ~700 lines anticipated, no HTTP.

**Marking.** 7 marks each. Full marks require: a decision (either choice can earn full marks if the reasoning is sound); at least two costed factors from the course's break-even model (detail-change prospects, rule churn, lifespan, test economics); explicit treatment of the strongest counter-argument; and a named revisit trigger. Sketch 1's decisive facts are rule churn + the planned second transport (hexagonal earns its bill); Sketch 2's are lifespan-in-use and rule thinness (flat earns its). Answers that recite pattern vocabulary without pricing score at most half.

#### A2. Boundary violations in a listing (12 marks)

The listing below is from a service claiming the course's structure. Identify **six** distinct boundary or design violations, name the rule each breaks, and state the fix. (2 marks each: 1 for the violation, 1 for the rule + fix.)

```go
package domain

import (
	"database/sql"
	"net/http"

	"github.com/jackc/pgx/v5"
)

var DB *sql.DB // set by main at startup

type Order struct {
	ID     string
	Total  float64 `json:"total"`
	Status int     // 0=draft, 1=placed, 2=cancelled
	Lines  []Line
}

func (o *Order) Place(w http.ResponseWriter) error {
	if len(o.Lines) == 0 {
		http.Error(w, "order is empty", http.StatusBadRequest)
		return ErrEmpty
	}
	row := DB.QueryRow("SELECT stock FROM products WHERE sku=$1", o.Lines[0].SKU)
	var stock int
	_ = row.Scan(&stock)
	_ = pgx.ErrNoRows // referenced so the import is used
	o.Status = 1
	return nil
}
```

**Marking — the six intended violations (any six correctly reasoned equivalents earn the marks).**
+ The domain imports `database/sql`, `net/http` and `pgx` — the dependency rule (policy imports volatile detail; Ch. 4).
+ A package-level mutable `DB` — hidden global dependency, invisible in signatures, set by an external actor (Ch. 1, 11).
+ The aggregate takes an `http.ResponseWriter` and decides a status code — transport inside the domain; status codes belong to the HTTP adapter only (Ch. 15).
+ Money as `float64` with a JSON tag on the domain type — the exactness defect of Ch. 7, and the wire shaping the domain (Ch. 10).
+ Exported fields and an `int` status — invariants bypassable by any caller; no validating construction, no lifecycle enforcement (Ch. 7–8).
+ The rule checks only `Lines[0]`'s stock and ignores the scan error — an implicit, partial rule enforced by accident; rules must be total and explicit (Ch. 5, 8).

#### A3. Short trade-off essays (14 marks; answer both)

+ **(7 marks)** "A 600-line CRUD service: hexagonal or flat — defend one." Full marks: a decision; the break-even arithmetic for **this** service (rule count, change rate, lifespan); what the chosen shape costs, stated honestly; the condition under which you would switch. Defending either side can earn full marks.
+ **(7 marks)** "Your team's fitness function forbids the domain importing the reporting package. A deadline arrives; the forbidden import is the two-hour fix, the proper fix is two days. Argue what you do, and what happens to the rule afterwards." Full marks: engages with enforcement economics (Ch. 20) — a rule silently breached is worse than a rule consciously amended; acceptable paths include a time-boxed, recorded exception with a superseding ADR and a removal date, or refusing the breach and paying the deadline cost — argued from consequences, not slogans.

### Part B — Practical (60 marks)

**The sitting.** You are given `flatservice`: a small working Go service (~450 lines, one package) implementing a library loans system — books, members, loans — with Gin handlers, inline SQL via pgx against a provided PostgreSQL schema, bearer-token auth, and a provided test suite (unit + API contract tests) that currently passes. In 3 hours:

+ Extract a domain core for the loans area: value objects as needed and a `Loan` aggregate enforcing at least: a loan has one book and one member; a book already on loan cannot be loaned again; returns transition state legally. (15 marks)
+ Declare one port, consumer-shaped, for loan/book persistence, and implement **two** adapters for it: PostgreSQL (translating the provided SQL) and an in-memory fake. Prove both with one shared contract suite you write. (20 marks)
+ Wire the service by hand in a composition root; eliminate the provided package-level state; keep HTTP behaviour — routes, JSON shapes, error envelope, status codes — byte-identical, proven by the provided API contract tests passing unmodified. (15 marks)
+ Write ADR-001 for your layout/boundary decisions (context, decision, consequences including a negative). (5 marks)
+ Keep the full suite green at every commit; the git history is submitted and read. (5 marks)

**Marking scheme.** Design (dependency direction; rules in the domain; adapters translation-only) — assessed across tasks 1–3 and weighted most heavily within each task's marks. Correctness: contract suite genuinely shared (same `Run` function against both adapters), API tests unmodified and passing, no behaviour change detectable. Tests: invariant tests for every aggregate rule in task 1; the "second loan of the same book fails" case must exist at the domain **or** application layer, not only over HTTP. Error handling: driver errors translated at the adapter boundary; nothing internal in API responses. Code quality: `gofmt`/`go vet` clean; package names state what they provide. Documentation: ADR-001 records forces and at least one real negative consequence.

**Automatic deductions.** Modifying the provided API contract tests: −15. A contract suite that differs per adapter (two suites): task 2 capped at half marks. Any remaining package-level mutable service state: −5. Domain importing Gin or pgx at submission: task 1 capped at one third.

### Remediation

Below 70% overall: re-work the weakest rubric dimension against the appendices' "what to review if you are stuck" map — structure problems return to Sessions 1–6, modelling to Sessions 7–9, wiring to Session 11, configuration/errors to Sessions 13–16 — then resubmit the affected milestone checkpoint. The capstone milestone must be met before the Week 26 defence, where the ADR set is examined directly.

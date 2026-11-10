## Weekly checkpoint quizzes

Each quiz is sat at the end of its week (Sessions 6, 12, 18, 23) and contributes to the quizzes component (15% across the four). Questions are scenario-based: each describes something that actually happens in codebases like yours. Answers and explanations follow each quiz — in the printed course these are detached for the sitting.

### Quiz 1 — Seeing structure (after Session 6)

+ A teammate says the service is "well structured" because it has folders named `handlers`, `services` and `repositories`. Which single piece of evidence most directly tests that claim?
  - A. The depth of the folder tree.
  - B. A trace of one request, cataloguing where each business rule it encounters actually lives.
  - C. The number of interfaces in the repositories folder.
  - D. Whether the README has an architecture diagram.
+ `go list ./...` on a service prints exactly one line. What follows?
  - A. The service is definitely badly structured.
  - B. There are no internal boundaries the compiler can report; whether that is a defect depends on size, change rate and shared global state.
  - C. The service cannot have coupling problems, because there are no imports between packages.
  - D. `internal/` has been misconfigured.
+ A grep shows 6 places reaching for a package-level `DB` variable. The core problem is:
  - A. Performance — globals are slow.
  - B. The dependency is invisible in every function signature, so those functions cannot be tested or reasoned about without the global's state.
  - C. `pgxpool.Pool` should not be stored in a variable.
  - D. Six is above the permitted maximum of four.
+ A package needs `pricing`'s SKU price; `pricing` wants to offer whole-order totals and imports the first package back. The compiler reports an import cycle. The best first move is:
  - A. Merge the two packages.
  - B. Move both sets of types into a new `common` package.
  - C. Ask which of the two "needs" is a convenience; move the composition (whole-order totals) up to the package that owns the concept, leaving `pricing` answering one question.
  - D. Pass the values as `any` to dodge the import.
+ Which statement about `pkg/` is correct?
  - A. The compiler restricts who can import from it.
  - B. It is required by the Go team's official layout.
  - C. It is a social signal that outsiders may import the code — a promise most services should not make.
  - D. Packages under it are exempt from the `internal/` rule.
+ The dependency rule says policy must not import detail. Which import is a violation in the course's structure?
  - A. `domain/order` imports `time`.
  - B. `adapters/postgres` imports `app`.
  - C. `domain/order` imports `github.com/jackc/pgx/v5`.
  - D. `cmd/orders` imports `adapters/rediscache`.
+ In the before-service trace, "orders of £100 or more get 5% off" was found inside an HTTP handler. The deepest problem with that placement is:
  - A. Handlers should be under 50 lines.
  - B. The rule is undiscoverable and unreusable: no other transport or reader of the "service layer" can find it, and it cannot be unit-tested without HTTP and a database.
  - C. Discounts belong in the database.
  - D. The rule uses float arithmetic (a separate defect).
+ A design proposes packages `domain`, `application`, `infrastructure`, with one interface per struct, copied from a Java reference. The course's verdict:
  - A. Correct — that is hexagonal architecture.
  - B. The dependency rule is the idea; the folder liturgy and interface-per-type are the Java-shaped shadow of it, and in Go they cost without paying.
  - C. Wrong only because the names should be shorter.
  - D. Correct if the team also adopts a DI container.

**Answers — Quiz 1.** 1-B: layers are a claim; the trace is the evidence (Ch. 5). 2-B: one package is a fact, not a verdict — flat is correct at small scale with low change (Ch. 1–2). 3-B: invisible dependencies are the coupling that hides; signatures are where dependencies must live (Ch. 1, 11). 4-C: restructure by inverting the false need; merging and junk-drawer packages hide the design feedback (Ch. 3). 5-C: `pkg/` is convention and commitment, not mechanism or mandate (Ch. 2). 6-C: the driver is a volatile detail; the standard library (A) is stable infrastructure and welcome, adapters importing `app` (B) is the correct direction, and `main` may import everything (D) (Ch. 4). 7-B: placement determines discoverability, reuse and testability (Ch. 5). 8-B (Ch. 6).

### Quiz 2 — The hexagonal core (after Session 12)

+ `0.10 + 0.20 == 0.30` evaluates to false in Go because:
  - A. Go's arithmetic is buggy.
  - B. Neither 0.10 nor 0.20 has an exact binary representation; `float64` stores approximations whose sum is 0.30000000000000004.
  - C. The comparison should use a tolerance in money code.
  - D. Constants are untyped.
+ Which design makes the SKU rule ("3–20 chars, upper-case, digits, dashes") hold everywhere with the least repeated code?
  - A. A `ValidateSKU` function every caller must remember to invoke.
  - B. An unexported-field value object whose only construction path is a validating constructor.
  - C. A database CHECK constraint.
  - D. A lint rule on string literals.
+ An `Order` in status `placed` receives `AddLine`. Correct behaviour:
  - A. Append the line; totals update automatically.
  - B. Return `ErrInvalidTransition`; mutation paths enforce the lifecycle.
  - C. Silently ignore the call.
  - D. Move the order back to draft.
+ `Lines()` returns a copy of the slice rather than the slice itself because:
  - A. Copies are faster.
  - B. Returning the internal slice hands callers a mutation path that bypasses the aggregate's methods.
  - C. Go slices cannot be returned.
  - D. JSON serialisation requires it.
+ A port interface is declared inside the `postgres` adapter package, "so the adapter owns its contract". What is wrong?
  - A. Nothing; adapters should declare ports.
  - B. Ports are declared by their **consumer**; the adapter satisfies them implicitly and need never import them.
  - C. Interfaces cannot be declared in adapter packages.
  - D. The port should live in a shared `ports` package.
+ One struct must satisfy both `OrderStore.Save(*Order)` and `ProductStore.Save(*Product)`. In Go:
  - A. It works if the methods are in different files.
  - B. Impossible — no method overloading; use two adapter faces over one shared store.
  - C. Possible with generics on the struct.
  - D. Possible if one Save is promoted from an embedded type with a different signature — it is not; same name, conflicting signatures.
+ A proposed `EmailTemplateRenderer` port has one implementation, is never faked, and no second renderer is expected. Under the course's pricing, it is:
  - A. Good future-proofing.
  - B. A premature port: indirection bought for nothing; Go's implicit interfaces let the port be introduced later at near-zero cost when a second consumer arrives.
  - C. Required for testability.
  - D. A violation of the dependency rule.
+ The cache contract suite passes against the in-memory fake but the "stored bytes are isolated from caller mutation" subtest fails against your new fake revision. The correct response:
  - A. Delete the subtest; Redis cannot have this bug.
  - B. Fix the fake to copy bytes on write and read — the suite is the specification both implementations must meet.
  - C. Mark the fake's behaviour as a known difference.
  - D. Run the suite only against Redis.
+ In the composition root, `GetProduct` receives the cache-decorated store while `PlaceOrder` receives the raw store. Why?
  - A. Oversight; both should use the cache.
  - B. Catalogue **display** may be served stale; stock **decisions** may not. The wiring is where that policy lives.
  - C. The cache cannot handle writes at all.
  - D. `PlaceOrder` predates the cache.

**Answers — Quiz 2.** 1-B (Ch. 7). 2-B: validity as a construction-time fact (Ch. 7). 3-B (Ch. 8). 4-B: methods are the only mutation paths (Ch. 8). 5-B: consumer-declared ports are the Go inversion of the Java pattern (Ch. 9). 6-B — and D's promotion idea fails for the same reason (Ch. 9). 7-B (Ch. 9, audited again in Ch. 23). 8-B: contract suites discipline fakes into honesty (Ch. 12). 9-B (Ch. 11–12).

### Quiz 3 — Boundaries that hold (after Session 18)

+ A service refuses to boot and reports four configuration problems in one message. This is:
  - A. Poor UX; it should fail on the first problem.
  - B. Fail-fast aggregated validation working as designed: the operator fixes the environment once instead of discovering problems per restart and per request.
  - C. A sign the defaults are wrong.
  - D. Only acceptable in development.
+ `ORDERS_PORT` is set in the environment, the YAML file sets a different port, and a default exists. The service binds:
  - A. The file's port — files are more explicit.
  - B. The default — safest.
  - C. The environment's port — precedence is environment > file > default, total and tested.
  - D. Whichever loads last in code order, which is fine.
+ The token secret appears in the startup log line. The structural fix (not "be careful"):
  - A. Rotate the secret.
  - B. All boot output goes through a `Redacted` rendering; the secret field is also excluded from file-population (`yaml:"-"`) and has no default.
  - C. Log at debug level instead.
  - D. Shorten the secret.
+ A handler returns `err.Error()` from a failed pgx call in its JSON response. Two distinct defects:
  - A. Verbose JSON; wrong status code.
  - B. Infrastructure detail leaks to clients (a security as well as a boundary defect), and classification is happening by accident in the wrong layer — status and message must be authored in the HTTP adapter from the error's family.
  - C. pgx errors are not valid JSON; errors should be logged first.
  - D. None — clients deserve detail.
+ The application service receives an opaque adapter failure and converts it into `ErrNotFound` "so the client gets a 404". This is wrong because:
  - A. 404 is the wrong code anyway.
  - B. Upper layers add context but never re-classify what they do not understand; invented meaning turns outages into wrong answers.
  - C. `ErrNotFound` belongs to a different package.
  - D. The service should return the error unmodified, without context.
+ A domain rejection (insufficient stock) is logged at Error level by the use case **and** again by the HTTP adapter. The correct end state:
  - A. Keep both; redundancy is safe.
  - B. Neither layer logs it as an error: expected outcomes are not Error lines, and the one place that handles errors logs real failures exactly once — the boundary.
  - C. Log it in the domain instead.
  - D. Log it three times for safety.
+ Inside one transaction, the code saves the order first and checks stock availability last. The defect, even though the transaction would roll back:
  - A. None — rollback makes ordering irrelevant.
  - B. Validate-before-mutate is the discipline: the common failure should exit before the first write; rollback is the guarantee of last resort, and partial work inside a transaction still costs locks and time.
  - C. Stock checks belong outside transactions entirely.
  - D. The order of SQL statements affects the query planner only.
+ Benchmarks show the aggregate read path and the summary-query read path within noise of each other for your list sizes. The Session 18 finding to record is:
  - A. Keep the split anyway; CQRS is best practice.
  - B. "Negligible difference" — evidence for **not** splitting (or reverting), to be carried into ADR-005 and the Session 23 audit.
  - C. Benchmark again until the split wins.
  - D. Split more reads to amortise.
+ A repository offers `Create/Get/Update/Delete` generated for every aggregate. The course's objection:
  - A. Generated code is always bad.
  - B. It duplicates what `sqlc` already provides, knows nothing of aggregates (it will persist invalid state), and adds a layer that translates nothing — repositories are per-aggregate ports with domain-named methods, or honestly absent.
  - C. CRUD methods should be hand-written instead.
  - D. Repositories must return DTOs.

**Answers — Quiz 3.** 1-B (Ch. 14). 2-C (Ch. 14). 3-B: structural controls over habits (Ch. 13–14). 4-B (Ch. 15). 5-B; D is wrong because context (`%w`) is required (Ch. 15). 6-B (Ch. 16). 7-B (Ch. 17). 8-B: measurement decides, and a negligible result is a finding (Ch. 18). 9-B (Ch. 17).

### Quiz 4 — Judgement (after Session 23)

+ A fitness function fails: `orders/internal/domain/order imports github.com/jackc/pgx/v5`. The message also names the rule and its reason. The developer's correct first action:
  - A. Add an exception to the rule table.
  - B. Understand what the domain needed from pgx and provide it without the import (a value, a port, a moved responsibility) — the rule traces to ADR-001 and exists to keep the domain replaceable-side-effect-free.
  - C. Move the fitness function to a nightly job.
  - D. Rename the import via an alias.
+ Six months later the team decides transactions should use explicit handles after all. The ADR discipline requires:
  - A. Editing ADR-003 to describe the new pattern.
  - B. A new ADR that supersedes ADR-003, whose status line is updated to point forward; the original text stands.
  - C. Deleting ADR-003 to avoid confusion.
  - D. A commit message only.
+ A 500-line internal tool, one author, one transport, changes twice a year. A graduate proposes the full hexagonal restructure "for consistency with the capstone". The audit's answer:
  - A. Consistency wins; restructure it.
  - B. The economics do not cross break-even: few rules, low change rate, short reach — flat is the correct structure here, and consistency with a different service's economics is not a reason.
  - C. Restructure only the domain layer.
  - D. Wait until it grows, then big-bang it.
+ An audit of your capstone finds every port justified except one field in the config struct that nothing reads. The audit's product is:
  - A. Embarrassment; quietly leave it.
  - B. One simplification commit removing it, with the reasoning recorded — an audit that finds nothing was a tour.
  - C. A new ADR defending the field.
  - D. A meeting.
+ "We can split the monolith into microservices later for free, since it's hexagonal." The flaw:
  - A. Hexagonal code cannot be distributed.
  - B. Internal boundaries are cheap to move precisely because they are not network boundaries; distribution adds consistency, latency and operational costs that internal structure does not pre-pay. The modular monolith is a legitimate end-state; splitting is GO204's separate decision.
  - C. Microservices are always a mistake.
  - D. The ports would need renaming.
+ Which decision earns an ADR?
  - A. Choosing a JSON library for one adapter.
  - B. Owning transactions in the application layer via a unit-of-work port — hard to reverse, surprising to newcomers, contested at the time.
  - C. Naming a local variable.
  - D. Formatting choices covered by gofmt.
+ A newcomer asks why there is no `pkg/` directory. The answer that reflects the course:
  - A. "We forgot; add one."
  - B. "`pkg/` promises strangers they may import our code. This is a deployed service, not a library; we decline the promise and the support obligation it creates."
  - C. "`pkg/` is deprecated by the Go team."
  - D. "Real projects never use it."
+ The Week 26 defence asks: "Your ADR-005 adopted the read/write split. What would change your mind?" The answer the ADR was written to enable:
  - A. "Nothing; it benchmarked faster."
  - B. The recorded forces: if the measured advantage collapses at production list sizes/latency, or the two total computations diverge despite the agreement test, the split's cost stops being repaid — the ADR names the evidence that reopens it.
  - C. "The examiners' preference."
  - D. "A newer framework."

**Answers — Quiz 4.** 1-B (Ch. 20). 2-B: immutable records, superseding decisions (Ch. 22). 3-B (Ch. 2, 23). 4-B (Ch. 23). 5-B (Ch. 23). 6-B (Ch. 22). 7-B (Ch. 2). 8-B (Ch. 18, 22).

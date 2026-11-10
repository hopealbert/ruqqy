## Chapter 6 — Clean and hexagonal architecture, translated to Go

**Objectives.** Explain ports and adapters in Go terms; map clean architecture's dependency rule onto Go packages without ceremony; state what hexagonal structure buys and what it costs.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on. **Weekly checkpoint quiz 1** closes the session.

### Theory: one idea, two names, zero ceremony

Hexagonal architecture (Alistair Cockburn's ports & adapters) and clean architecture (Robert Martin) are the same idea wearing different diagrams: Chapter 4's dependency rule, enforced by construction. The application sits in the middle. Everything it needs from the world, and everything the world needs from it, crosses a **port** — a declared boundary in the application's own vocabulary. Everything on the other side of a port is an **adapter**: code that translates between the port's vocabulary and some technology's vocabulary.

Ports come in two directions, and the direction determines who defines them:

- **Driving (primary) ports** face inward: they are the use cases the world may invoke — "place an order", "cancel an order". HTTP handlers, CLI commands and message consumers are driving **adapters**: they translate a transport into a use-case call.
- **Driven (secondary) ports** face outward: they are the capabilities the application needs — "store orders", "check stock", "read the cache". PostgreSQL, Redis and HTTP-client code are driven **adapters**: they translate a capability call into technology operations.

The Go translation is where most imported diagrams go wrong, so here it is as rules:

+ **No interface-per-class.** A port exists where a consumer needs one — usually a handful per service — not one per type as a reflex. (Chapter 9 prices this precisely.)
+ **No DTO explosion.** Domain types are plain structs. Mapping happens at adapter edges, by hand, in small functions — not in generated mapping layers between every pair of tiers.
+ **No framework annotations, no container.** Wiring is ordinary constructor calls in `main` (Chapter 11).
+ **The standard library is welcome in the domain.** `time`, `errors`, `context` — stable infrastructure, not details.
+ **Package names follow the problem.** `domain/order`, `app`, `adapters/postgres` — not a liturgy of `domain/application/infrastructure` copied from a Java book. (Misconception 2.)

What it buys: details become **replaceable in fact** — Chapter 12 proves one port against two implementations with a single test suite, which is what "replaceable" means when it is not a hope. The core becomes testable without I/O: domain and application tests run in milliseconds with no database, no server, no network. And change localises: a new transport is a new adapter, not surgery on the rules.

What it costs, honestly: mapping code at every boundary (a DTO in, a domain type across, a row out); more files and packages for a reader to hold; a harder first read for a newcomer who must learn which layer a thing lives in before they can find it. These costs are paid immediately and visibly; the benefits arrive later and statistically. That asymmetry is why the structure must be **chosen per service** — and why Chapter 23 audits this course's own choice.

One design question to settle now, because Chapters 7–12 all build on the answer: **where do ports live?** In this course, driven ports are declared by their consumer — the `app` package declares the interfaces it needs, and adapters satisfy them without importing or even naming them (Go interfaces are implicit; Chapter 9 develops this). Driving "ports" need no interfaces at all: the use cases are concrete structs in `app`, and adapters call their methods. Two sentences, and the whole architecture is specified.

### Worked example: the target architecture for order placement

This is the design document for the reference restructure — the destination Chapters 7–21 drive toward. First, the package map (the final `go list` output of the finished service, captured for real):

```text
$ go list ./...
orders/cmd/configdemo
orders/cmd/orders
orders/internal/adapters/cachecontract
orders/internal/adapters/httpapi
orders/internal/adapters/memory
orders/internal/adapters/postgres
orders/internal/adapters/rediscache
orders/internal/adapters/storecontract
orders/internal/app
orders/internal/archtest
orders/internal/config
orders/internal/domain/order
orders/internal/domain/product

$ go list -deps ./cmd/orders | wc -l
374
```

Package responsibilities, one sentence each — the Chapter 3 test applied to the whole design:


| **Package** | **Responsibility** |
| --- | --- |
| `domain/order` | Order rules: Money, SKU, Quantity, the Order aggregate and its lifecycle. |
| `domain/product` | Catalogue rules: the Product aggregate, stock reservation. |
| `app` | Use cases (PlaceOrder, CancelOrder, GetOrder, ListOrders, GetProduct) and the ports they declare. |
| `adapters/postgres` | Translates the store ports to SQL via pgx; owns the transaction (unit of work). |
| `adapters/httpapi` | Translates HTTP/JSON to use-case calls; owns status codes and the error envelope. |
| `adapters/rediscache` | Translates the Cache port to Redis; decorates product reads cache-aside. |
| `adapters/memory` | Stateful in-memory fakes of the ports, for tests. |
| `adapters/storecontract`, `adapters/cachecontract` | Shared behaviour suites every adapter of a port must pass. |
| `config` | Loads and validates all configuration; the only package that reads the environment. |
| `archtest` | Executable dependency rules over the import graph. |
| `cmd/orders` | The composition root: config → adapters → use cases → HTTP adapter → server lifecycle. |
| `cmd/configdemo` | A tiny second binary that exists to demonstrate boot-time config refusal. |


Check the design against Chapter 4's backlog for the before-service: the global `DB` disappears (storage lives behind ports, built in `main`); the two `os.Getenv` sites collapse into `config`, read once at startup; the handler's absorbed layers separate into `httpapi` (translation), `app` (orchestration) and `domain` (rules); the discount rule and float money get a home in Chapter 7–8's domain; the error leak closes at the `httpapi` boundary (Chapter 15). Every backlog row has a named destination. That cross-check — design versus backlog — is the lab's final step, and it is what separates a target architecture from a poster.

### Guided lab: design your capstone's target

Design on paper (or in Markdown) first; no code moves in this session.

+ Write the package list for your capstone's order-placement use case: every package, its one-sentence responsibility, and its owner in the policy/detail classification of Chapter 4.
+ Write the allowed-imports table for those packages (Chapter 4's table is the template). Every "must never import" cell is a fitness rule Chapter 20 will encode.
+ Name the ports order placement needs and the package that will declare each. If a port has exactly one plausible implementation forever and no test consumer, mark it with a question mark — Chapter 9 will interrogate it.
+ Cross-check against your Chapter 4 backlog: every backlog row must name the package or mechanism in this design that eliminates it. Rows with no destination mean the design is incomplete; design elements with no backlog row or use case behind them mean the design is speculative. Both findings are valuable.
+ File the result as `docs/target-architecture.md`. **Weekly checkpoint quiz 1** follows (in the Quizzes chapter of this pack).


> ***Guided lab.***
>
> 
> The target document exists, every package passes the one-sentence test, the imports table is complete, and the backlog cross-check has no orphan rows in either direction.
> 


### Practice exercises

+ **(core)** Take one use case other than order placement (refunds, or your capstone's equivalent). Produce its mini target design: packages touched, ports needed, adapters involved. Note what it shares with the order-placement design and what is genuinely new.
+ **(core)** Price the design for order placement: count the mapping functions the boundaries will require (request DTO → use-case input, domain → response DTO, domain ↔ rows). Write the number down; Chapter 23's audit will ask whether it was worth it.
+ **(stretch)** Read your target design adversarially: as a new team member, how long before you can find "where does the stock check live"? Write the three questions a newcomer would ask and whether the design answers them from package names alone.

### Common errors and pitfalls

- **Designing the whole service in this session.** The target covers order placement deeply and the rest of the service not at all. Other areas migrate later (Chapter 21) or never (Chapter 23).
- **Copying the reference package map wholesale.** Your capstone's boundaries are yours; the reference is a worked example of the **method** — responsibilities, arrows, cross-check — not a stencil.
- **Ports for everything, designed in advance.** The imports table constrains packages; it does not pre-declare interfaces for capabilities nobody consumes yet.
- **Forgetting the costs column.** A target document that lists only benefits is marketing. Write the mapping count and the newcomer cost into the document itself.

### Session summary


> ***Key points.***
>
> 
> - Hexagonal and clean architecture are one idea: the dependency rule, enforced by construction, with ports as declared boundaries and adapters as translators.
> - Driving ports are the use cases (concrete structs in `app`); driven ports are small interfaces declared by their consumer.
> - The Go translation: no interface-per-class, no DTO explosion, no container, standard library welcome in the domain, package names from the problem.
> - Buys: replaceable details (provable by contract suites), an I/O-free testable core, localised change. Costs: boundary mapping, file count, a harder first read.
> - A target architecture is validated by cross-checking it against the violation backlog — no orphan rows in either direction.
> 


### Recommended videos

- **The Hexagonal — Ports & Adapters Architecture \| Alistair Cockburn \| SAG 2025** — Alistair Cockburn (iSAQB Software Architecture Gathering), 45 min per the talk description. [youtube.com/watch?v=ChUlRa0xsWo](https://www.youtube.com/watch?v=ChUlRa0xsWo) — Watch for the inventor's own framing: the first "user" of the system is its test suite, and ports exist so that users — human or programmatic — never touch the core directly.
- **Hexagonal Architecture — Episode 2 — Ports & Adapters** — Valentina Jemuovic (Optivem), duration not displayed on the video page. [youtube.com/watch?v=bw7So5GMkyg](https://www.youtube.com/watch?app=desktop&v=bw7So5GMkyg) — Watch for the correction this chapter insists on: hexagonal prescribes dependency inversion, not a folder structure.

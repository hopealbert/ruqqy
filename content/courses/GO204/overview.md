// GO204 front matter: cover, contents, how to use, syllabus.
// main.typ calls before including this file.

  
      Go Backend Engineering Curriculum
    GO204
    Distributed Systems\ and Messaging
    Semester 2 · Block 5 · 24 sessions · 48 contact hours
    
    gRPC and Protocol Buffers · NATS and JetStream · idempotency ·
    retries and dead letters · the transactional outbox · background jobs
  
    
    Go 1.27.3 · PostgreSQL 17 · NATS (JetStream) · buf / protoc + gRPC
    
  


  
  **About this pack.** This is the complete, self-contained course pack for GO204. Everything you need is in this document: theory, worked examples whose output was captured from real runs, guided labs, exercises with full solutions, checkpoint quizzes with answers, the course project specification, and a final exam with a marking scheme. The only external material is a short list of verified videos per session — the pack stands alone without them.

  **Honesty note on verification.** Every Go worked example in this pack was compiled with Go 1.27.3, passed `gofmt` and `go vet`, and was executed; the output printed in the chapter is the output the program produced. The messaging labs were run against a real NATS server with JetStream, including the failure injections — consumers were genuinely killed mid-work, messages genuinely duplicated, a relay genuinely stopped between commit and publish. Two honest exceptions: RabbitMQ (Session 19) is an overview tour — its client code is complete and compile-checked, but no RabbitMQ broker runs in the production sandbox, so that one lab is labelled "run this on your own machine"; and Kafka (Session 20) is conceptual by programme design — no cluster is built anywhere in this course.
  


## Contents
## How to use this pack

This course runs for four weeks as the second session of each study day (slot B), in parallel with GO203. Each of the 24 sessions takes about two hours: roughly 40 minutes of theory and 80 minutes of hands-on work. Do not read ahead through the chapters like a book — work them in order, run every example, and do every lab. The course is built around a single discipline:


> ***Key points.***
>
> 
>   **Assume the network lies.** Messages will be duplicated, reordered, and delivered after you have given up on them. Calls will time out after doing their work. Processes will die mid-operation. Every pattern in this course exists because of one of those facts, and most labs prove the fact first — by breaking something — before teaching the pattern.
> 


### What you need running

- Go 1.27.3, with `go 1.27` in every `go.mod` you create.
- The Protobuf toolchain: `buf` for lint, breaking-change detection and generation (the chapters also show the equivalent `protoc` invocation; both produce identical Go code from the same `.proto` files).
- A NATS server with JetStream enabled. The labs use Docker Compose on your machine:
  `nats:2.11` with `-js` and a file store. Start it before Week 2 and leave it running.
- PostgreSQL 17 (your capstone instance from GO201) for the deduplication store and the outbox.
- `grpcurl` for probing gRPC services without writing a client.

### Conventions

- Code blocks show complete, runnable programs unless they are explicitly labelled "(fragment)".
- Every worked example ends with its real captured output in a block headed **Output**.
- 

> ***Guided lab.***
>
> Boxes like this are lab checkpoints: stop and confirm the expected result before continuing.


- Session exercises are tagged **core** (required; they carry the exercise grade) or **stretch** (optional depth). Solutions to all exercises are in Appendix A.
- Failure-injection labs are marked with a warning sign in the session title list. They are graded on the evidence you produce — results tables, traces, reconciliation counts — not on whether your system survived first contact.

### Assessment at a glance

Session exercises 20% · weekly checkpoint quizzes 15% · course project 35% · final exam 30% (theory 40%, practical 60%). Pass mark 70%. The course project is the GO204 capstone milestone: the asynchronous order pipeline and the gRPC inventory service, demonstrated under injected failures with an exact reconciliation.

## Course syllabus

**Course:** GO204 — Distributed Systems and Messaging. Semester 2, Block 5 (Weeks 18–21), slot B. Prerequisites: GO105 (Concurrency in Go) and GO201 (Databases and Data Access). Primary exit outcome: EO7 (gRPC, queues, background jobs), supporting EO10, EO2, EO4, EO6.

**Description.** How Go services communicate once a system outgrows a single process: synchronous calls with gRPC and Protocol Buffers, and asynchronous communication through message queues, using NATS (core and JetStream) for all laboratory work. Delivery guarantees are derived from mechanism rather than asserted, and the standard defences — deadlines, idempotency, deduplication, retry with backoff and jitter, dead-letter handling, and the transactional outbox — are each built by hand and then stress-tested with deliberately injected failures. RabbitMQ is surveyed at overview level and Kafka conceptually. The course closes with an explicit judgement unit on when distribution is worth its cost, and with the integration of the asynchronous order pipeline and the gRPC inventory service into the capstone e-commerce order system.

**Learning outcomes.** On completing this course you can: (1) design Protocol Buffer schemas that evolve safely and generate Go code from them; (2) implement gRPC services and clients covering unary and all three streaming shapes, with deadlines, cancellation and metadata; (3) apply the gRPC error model, classifying every error as retryable or non-retryable; (4) build publish/subscribe and queue-based messaging on NATS core and JetStream with explicit subject design, acknowledgement policy and redelivery behaviour; (5) analyse the delivery guarantees of a messaging design and predict its behaviour under duplication, reordering and partial failure; (6) implement idempotent consumers and operations using idempotency keys, a deduplication store and state-machine transitions; (7) design retry policies combining exponential backoff, full jitter and retry budgets, and operate dead-letter handling with triage and replay; (8) implement the transactional outbox pattern and explain what it does and does not guarantee; (9) evaluate monolith, modular-monolith and microservice decompositions and defend the verdict in an architecture decision record; (10) integrate the asynchronous order pipeline and gRPC inventory service into the capstone and demonstrate, under injected failures, that orders are neither lost nor double-processed.

### Learning outcomes and exit-outcome coverage

Each learning outcome below carries its exit-outcome (EO) tags from the course outline. The second table is this course's column of the programme coverage matrix (Master Plan §2): ● = primary teaching course, ○ = applied / reinforced.


| **LO** | **Outcome** | **Exit outcomes** |
| --- | --- | --- |
| LO1 | Design Protocol Buffer schemas that evolve safely — correct field numbering, reserved fields, and backward/forward compatibility rules — and generate Go code from them with `buf`/`protoc` | EO7 |
| LO2 | Implement gRPC services and clients in Go covering unary and all three streaming shapes, with deliberate use of deadlines, cancellation propagation and metadata | EO7 |
| LO3 | Apply the gRPC error model by mapping domain errors to status codes and structured details, and classify every error the system can produce as retryable or non-retryable | EO7 |
| LO4 | Build publish/subscribe and queue-based messaging on NATS core and JetStream, choosing subject design, queue groups, acknowledgement policy and redelivery behaviour explicitly rather than by default | EO7 |
| LO5 | Analyse the delivery guarantees of a messaging design — at-most-once, at-least-once, and claimed exactly-once — and predict its behaviour under duplication, reordering and partial failure before running it | EO7 |
| LO6 | Implement idempotent consumers and operations using idempotency keys, a deduplication store and state-machine transitions, so that at-least-once delivery produces exactly-once effects | EO7 · EO4 (supporting) |
| LO7 | Design retry policies combining exponential backoff, full jitter and retry budgets, and operate dead-letter handling with triage and replay for messages that cannot succeed | EO7 |
| LO8 | Implement the transactional outbox pattern to eliminate the dual-write problem between PostgreSQL and a message broker, and explain what it does and does not guarantee about ordering | EO7 · EO4 (supporting) |
| LO9 | Evaluate monolith, modular-monolith and microservice decompositions for a described system, weighing distribution costs against organisational and scaling benefits, and defend the verdict in an architecture decision record | EO6 · EO7 (supporting) |
| LO10 | Integrate an asynchronous order pipeline (outbox → NATS → idempotent consumers → background workers) and a gRPC inventory service into the capstone e-commerce system, and demonstrate under injected failures that orders are neither lost nor double-processed | EO10 · EO7 (supporting) |


| **Exit outcome** | **This course** | **Served by** |
| --- | --- | --- |
| EO7 — gRPC, queues, background jobs | ● primary | LO1–LO8; LO9 and LO10 supporting |
| EO2 — Concurrency without races or leaks | ○ applied | Consumers, streaming handlers and worker services built on GO105 patterns throughout Weeks 2–3 |
| EO4 — PostgreSQL + Redis data access | ○ applied | LO6 (the deduplication store) and LO8 (the outbox) apply GO201 transactions and constraints |
| EO6 — Clean / hexagonal architecture | ○ applied | LO9 (decomposition judgement and the capstone ADR) |
| EO10 — Production-grade capstone delivery | ○ applied | LO10 (the GO204 capstone milestone, demonstrated under injected failures) |


### The 24 sessions


| **Week 1 — Why distribution fails, and gRPC from first principles** |  |  |
| --- | --- | --- |
| 1 | Why Systems Distribute, and Why They Fail | 45/75 |
| 2 | Protocol Buffers: Schemas as Contracts | 40/80 |
| 3 | gRPC Unary Services, End to End | 40/80 |
| 4 | The gRPC Error Model | 40/80 |
| 5 | Deadlines, Timeouts and Cancellation (failure injection) | 40/80 |
| 6 | Streaming RPCs | 40/80 |
| **Week 2 — gRPC in production shape, and messaging with NATS** |  |  |
| 7 | Interceptors and Cross-Cutting Concerns | 40/80 |
| 8 | Testing, Health and Operability of gRPC Services | 35/85 |
| 9 | From RPC to Events: Why Messaging? | 45/75 |
| 10 | NATS Core: Subjects, Queue Groups and Request–Reply | 40/80 |
| 11 | JetStream: Persistence, Acknowledgements and Redelivery (failure injection) | 40/80 |
| 12 | Ordering, Duplication and Delivery Guarantees | 45/75 |
| **Week 3 — Reliability patterns: making at-least-once safe** |  |  |
| 13 | Idempotency I: Keys and the Deduplication Store (failure injection) | 40/80 |
| 14 | Idempotency II: Operations Designed to Be Repeated | 40/80 |
| 15 | Retries: Backoff, Jitter and Budgets (failure injection) | 40/80 |
| 16 | Dead Letters and Poison Messages (failure injection) | 40/80 |
| 17 | The Transactional Outbox | 40/80 |
| 18 | Background Jobs and Worker Design (failure injection) | 40/80 |
| **Week 4 — The wider landscape, judgement, and capstone integration** |  |  |
| 19 | RabbitMQ: An Overview Tour | 45/75 |
| 20 | Kafka, Conceptually | 50/70 |
| 21 | Monolith versus Microservices: The Judgement Session | 50/70 |
| 22 | Capstone Integration I: The Async Order Pipeline (failure injection) | 30/90 |
| 23 | Capstone Integration II: The gRPC Inventory Service (failure injection) | 30/90 |
| 24 | Synthesis: Guarantees, Judgement and Exam Preparation | 30/90 |

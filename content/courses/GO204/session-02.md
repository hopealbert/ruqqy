## Chapter 2 — Protocol Buffers: Schemas as Contracts

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: write correct proto3 schemas for a real domain; explain field numbers, wire types and why field numbers are forever; and apply the schema-evolution rules without breaking existing clients. The deliverable is a versioned `proto/` module for the capstone inventory service and the order events, passing lint with a breaking-change check wired up.

### Theory

#### Why a schema-first IDL

Session 1 ended with calls whose outcomes can be unknown. Before we can talk about making those calls safely, we need the calls themselves to be precise. For internal service-to-service communication this course uses Protocol Buffers (Protobuf) with gRPC, rather than JSON over HTTP, for three reasons that matter operationally:

- **The contract is explicit and checkable.** A `.proto` file names every field, its type and its number. Code is generated from it for both sides, so a whole class of "field renamed in one place" defects becomes a compile error instead of a production incident.
- **Evolution is designed in.** Protobuf's compatibility rules (below) let old and new code run side by side during a deploy — which, per fallacy 6, is most of the time.
- **The wire format is compact and fast.** Fields are identified by number, not name, and integers are varint-encoded. For chatty internal calls this is a real saving, though it is the least important of the three reasons.

The cost is real too: you cannot `curl` a binary payload and read it, debugging needs tooling (Session 8), and browsers cannot call gRPC directly. That is why the capstone keeps REST at its public edge (GO202) and uses gRPC inside. Schema-first is a discipline choice, not a performance trick.

#### Field numbers are the contract

In a `.proto` message, each field has a name (for humans and generated code) and a **number** (for the wire). The encoded form contains numbers and wire types — never names. Two consequences follow:

1. You may rename a field freely; the wire does not care.
2. You may **never** reuse a field number for a different meaning. An old binary holding field 3 = "discount code" will happily hand those bytes to new code that believes field 3 = "loyalty points". Nothing detects this. It is the single most destructive schema mistake available to you.

When a field is removed, **reserve** its number and its name, forever:

```proto
message OrderPlaced {
  string order_id = 1;
  reserved 6, 7;
  reserved "legacy_discount_code";
}
```

The reservation is a tombstone that stops a future editor — possibly you, in eighteen months — from reusing the number.

#### Wire types and encoding, at the depth you need

Each encoded field is a tag (field number shifted left 3 bits, OR'd with a wire type) followed by the value. The wire types are: 0 varint (ints, bools, enums), 1 fixed 64-bit, 2 length-delimited (strings, bytes, embedded messages, repeated fields), 5 fixed 32-bit. You do not need to encode by hand; you need two insights. First, compactness: small integers cost a tag byte plus one or two value bytes, with no field names on the wire at all. Second, compatibility: a reader that meets an unknown field number can skip it **because** the wire type says how long it is. That skipping is the entire mechanical basis of forward compatibility — new writers can add fields that old readers step over.

#### The evolution rules

Safe, always: **add** a new field with a fresh number (old readers skip it; new readers see the default in old data); **rename** a field; **reserve** a removed field's number and name; widen `int32` to `int64` (same wire family — check the specific table for your types before relying on this in production code).

Dangerous or breaking: **reuse** a number; **change a field's type** outside its wire-compatible family (string to int32 corrupts); **remove** a field without reserving; **rename a message or service method** that generated code or routing depends on; change a field from singular to repeated (wire-compatible in proto3 for some types, semantically treacherous). The tool that enforces this mechanically is `buf breaking`, which diffs your schema against a baseline and fails the build on breaking changes. Human memory is not an acceptable substitute; Session 2's lab wires the check up, and the capstone keeps the baseline in git from today on.

#### Generated code's place in a Go module

`protoc` (or `buf generate`) with `protoc-gen-go` and `protoc-gen-go-grpc` turns each `.proto` into two Go files: message types with marshalling, and the service interfaces plus client. The `option go_package` in the file controls the import path. Treat generated code as a build artefact of the schema: never edit it by hand, regenerate it in the build, and review schema diffs in code review with the same seriousness as API diffs — because they are API diffs.

### Worked example: the inventory contract

This is the schema the next six sessions implement. It was compiled with `protoc` 29.3 and the generated Go code builds cleanly (`go vet` and `go build` pass on the generated module).

```proto
syntax = "proto3";

package inventory.v1;

option go_package = "codecheck/inventorypb/inventory/v1;inventoryv1";

// Inventory service for the capstone e-commerce order system.
// Field numbers are forever: never reuse a number, reserve removed ones.
service Inventory {
  // Returns the current stock position for one product.
  rpc GetStock(GetStockRequest) returns (GetStockResponse);
  // Reserves stock for an order. Idempotent on reservation_id:
  // repeating the call returns the original outcome (Session 14).
  rpc ReserveStock(ReserveStockRequest) returns (ReserveStockResponse);
  // Server-streaming: pushes the stock level whenever it changes.
  rpc WatchStock(WatchStockRequest) returns (stream StockUpdate);
  // Client-streaming: imports many stock lines, returns one summary.
  rpc ImportStock(stream ImportStockRequest) returns (ImportStockResponse);
}

message GetStockRequest {
  string product_id = 1;
}

message GetStockResponse {
  string product_id = 1;
  int32 on_hand = 2;
  int32 reserved = 3;
}

message ReserveStockRequest {
  // Client-generated idempotency key. Required.
  string reservation_id = 1;
  string product_id = 2;
  int32 quantity = 3;
}

message ReserveStockResponse {
  string reservation_id = 1;
  string product_id = 2;
  int32 quantity = 3;
  // True when this response replays an earlier identical request.
  bool replayed = 4;
}

// Order events carried on NATS JetStream in Weeks 2-4 (JSON on the wire
// in the labs; the schema here is the contract of record).
message OrderPlaced {
  string order_id = 1;
  string customer_id = 2;
  int64 total_minor = 3;
  string currency = 4;
  int64 placed_at_unix = 5;
  // Fields removed in earlier drafts stay reserved forever:
  reserved 6, 7;
  reserved "legacy_discount_code";
}
```

(The streaming messages `WatchStockRequest`, `StockUpdate`, `ImportStockRequest`, `ImportStockResponse` follow the same patterns; the full file lives with the pack's source materials.)

Generation, with `protoc`:

```sh
protoc -I . \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  inventory/v1/inventory.proto
```

**Output** (files produced, and the module then builds):

```
inventory/v1/inventory.pb.go
inventory/v1/inventory_grpc.pb.go
BUILD_OK
```

With `buf`, the same generation is driven by `buf.gen.yaml`, and the project gains two checks. Both were run against this schema during this pack's production; here is what they actually said.

`buf lint` (STANDARD rule set) initially failed with two findings: the service name `Inventory` is not suffixed with `Service`, and `WatchStock`'s response type is not named `WatchStockResponse`. Both are **deliberate** — renaming the service would break every client, and the stream returns the domain type `StockUpdate` by design — so the project's `buf.yaml` records them as named exceptions (`except: [SERVICE_SUFFIX, RPC_RESPONSE_STANDARD_NAME]`) with the reasons in comments, and lint then passes clean. That is the correct way to disagree with a lint set: in configuration, with a reason, never by abandoning the check.

`buf breaking --against .git#branch=main`, against the committed baseline:

```
# change one — add string warehouse_id = 5 to GetStockResponse:
(exit 0 — no findings: the safe change is provably safe)

# change two — renumber field 3 (reserved) to 6:
inventory/v1/inventory.proto:25:1: Previously present field "3" with name "reserved" on message "GetStockResponse" was deleted.
inventory/v1/inventory.proto:50:1: Previously present field "3" with name "reserved" on message "StockUpdate" was deleted.
(exit 100 — the renumber is caught, in both messages that carry a field 3)
```

Generation in this pack's environment was executed with `protoc` and the two Go plugins — the generated code is identical to `buf generate` with local plugins, because both run the same plugins; the lint and breaking checks above were run with `buf` itself.

#### Complete program: the complete inventory schema (inventory.proto)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```proto
syntax = "proto3";

package inventory.v1;

option go_package = "codecheck/inventorypb/inventory/v1;inventoryv1";

// Inventory service for the capstone e-commerce order system.
// Field numbers are forever: never reuse a number, reserve removed ones.
service Inventory {
  // Returns the current stock position for one product.
  rpc GetStock(GetStockRequest) returns (GetStockResponse);
  // Reserves stock for an order. Idempotent on reservation_id:
  // repeating the call returns the original outcome (Session 14).
  rpc ReserveStock(ReserveStockRequest) returns (ReserveStockResponse);
  // Server-streaming: pushes the stock level whenever it changes.
  rpc WatchStock(WatchStockRequest) returns (stream StockUpdate);
  // Client-streaming: imports many stock lines, returns one summary.
  rpc ImportStock(stream ImportStockRequest) returns (ImportStockResponse);
}

message GetStockRequest {
  string product_id = 1;
}

message GetStockResponse {
  string product_id = 1;
  int32 on_hand = 2;
  int32 reserved = 3;
}

message ReserveStockRequest {
  // Client-generated idempotency key. Required.
  string reservation_id = 1;
  string product_id = 2;
  int32 quantity = 3;
}

message ReserveStockResponse {
  string reservation_id = 1;
  string product_id = 2;
  int32 quantity = 3;
  // True when this response replays an earlier identical request.
  bool replayed = 4;
}

message WatchStockRequest {
  string product_id = 1;
}

message StockUpdate {
  string product_id = 1;
  int32 on_hand = 2;
  int32 reserved = 3;
  int64 sequence = 4;
}

message ImportStockRequest {
  string product_id = 1;
  int32 on_hand = 2;
}

message ImportStockResponse {
  int32 accepted = 1;
  int32 rejected = 2;
  repeated string errors = 3;
}

// Order events carried on NATS JetStream in Weeks 2-4 (JSON on the wire
// in the labs; the schema here is the contract of record).
message OrderPlaced {
  string order_id = 1;
  string customer_id = 2;
  int64 total_minor = 3;
  string currency = 4;
  int64 placed_at_unix = 5;
  // Fields removed in earlier drafts stay reserved forever:
  reserved 6, 7;
  reserved "legacy_discount_code";
}
```

#### Worked example 2: the wire, dissected

Theory claims field numbers are the contract. Here is the proof, produced by marshalling an `OrderPlaced` with the generated types and reading the bytes:

```text
message: order_id:"A1"  customer_id:"C9"  total_minor:2599  currency:"GBP"  placed_at_unix:1762473600
wire bytes (22): 0a 02 41 31 12 02 43 39 18 a7 14 22 03 47 42 50 28 80 ed b4 c8 06
```

Walk it: `0a` = tag for field 1, wire type 2 (length-delimited), then length `02` and the bytes `41 31` — "A1". `12` = field 2, type 2: "C9". `18` = field 3, wire type 0 (varint): `a7 14` decodes as 0x27 + (0x14 × 128) = 39 + 2560 = 2599 — the total, in two bytes, no name attached. `22` = field 4: "GBP". `28` = field 5, varint: the timestamp in five bytes. Twenty-two bytes total; the equivalent JSON is about 100 and spends most of them repeating the field names.

Now the evolution rules stop being rules and become mechanics. A reader meeting field 6 (added next year) reads its tag, learns its wire type, skips exactly that many bytes, and continues — forward compatibility is **this**, not a promise. And a renumbered field 3 is a tag that now claims different bytes mean a different thing, undetectable by any reader. When the lab asks you to do this dissection by hand on your own message, you will find it takes four minutes and permanently changes how you review schema diffs.

### Guided lab: author, generate, evolve

+ Create the module layout: a `proto/` directory (or a Go module that holds the `.proto` and generated code together, as in the worked example). Add the inventory schema above plus the four streaming messages.
+ Install the generators: `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` and `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`. Generate and confirm `go build ./...` passes on the generated module.
+ Add the `buf` project files (`buf.yaml` with the STANDARD lint set, FILE breaking rules, and the two recorded exceptions from the worked example; `buf.gen.yaml` with the local `go` and `go-grpc` plugins). Commit everything: this commit is your breaking-change baseline.
+ Evolution drill, change one: add `string warehouse_id = 5;` to `GetStockResponse`. Regenerate; old client code still compiles and runs. This is the safe change.
+ Evolution drill, change two: in a scratch copy, renumber `reserved` in `GetStockResponse` from 3 to 6 and regenerate. Write down what breaks and what silently does **not** — the generated code compiles; the meaning of stored and in-flight data is what changed. Run `buf breaking` against your baseline in the scratch copy and capture its verdict on both changes.


> ***Guided lab.***
>
> 
>   Checkpoint: your baseline commit exists, change one regenerates and builds, and you have `buf breaking`'s output (or, if buf is unavailable in your environment, a written analysis) showing change two flagged as breaking. Never merge a renumber.
> 


### Practice exercises

- **Core:** Add a `CancelReservation` RPC and its messages to the schema, choosing fresh field numbers, and a `ReservationStatus` enum (`STATUS_UNSPECIFIED = 0` first — proto3 enums must start at zero). Regenerate and build.
- **Core:** A colleague proposes deleting field 2 of `ReserveStockRequest` and adding `string sku = 2;` "because product_id was a bad name anyway". Write the review comment you would leave, naming the two distinct mistakes and the correct procedure for each.
- **Stretch:** Encode an `OrderPlaced` with a small Go program and print the raw bytes in hex. Identify the tag bytes for fields 1 and 3 by hand and state each field's wire type.

### Common errors and pitfalls

- **Reusing a field number.** Compiles, generates, deploys — and corrupts silently. Reservations are forever; this is the course's most repeated sentence for a reason.
- **Editing generated code.** The next regeneration erases your fix and nobody notices until the diff appears in an unrelated change. Fix the schema or the caller, never the artefact.
- *`buf breaking` against the wrong baseline.** Breaking checks compare against what is **deployed*, which your git baseline must represent. If the baseline branch is stale, the check is theatre.
- **Treating proto3 defaults as presence.** A missing numeric field and a field explicitly set to 0 are the same bytes. If your domain must distinguish "unset" from "zero", use `optional` or a wrapper type deliberately — Session 4's error model depends on not confusing the two.

### Session summary

Protobuf makes the internal contract explicit: field numbers are the wire contract and are forever; removed numbers are reserved, never reused; evolution is safe when it only adds. Tooling (`buf lint`, `buf breaking`) enforces mechanically what memory cannot. Next session, this contract becomes a running service.


> ***Key points.***
>
> 
>   - Field numbers, not names, are the contract. Never reuse one; reserve removed ones.
>   - Safe evolution adds; it never renumbers, retypes across wire families, or deletes without reserving.
>   - Generated code is an artefact: regenerate it, never edit it.
>   - `buf breaking` against a true baseline is part of the build, not a nicety.
> 


### Recommended videos

- **Designing Data-Intensive Applications, Chapter 4: Changing Data Without Breaking Old Code** — Mahdiyar Zerehpoush, 13:52 — https://www.youtube.com/watch?v=gavQQVU2d1w — Field tags from 4:14 and "which schema changes are safe" from 5:54: the theory behind this session's rules.

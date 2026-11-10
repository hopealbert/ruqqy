## Chapter 4 — The gRPC Error Model

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: choose the right status code for a failure and defend the choice; attach structured error details clients can parse; and write client code that branches on codes — retry, fix, surface — rather than on message strings.

### Theory

#### Codes are the contract; messages are for humans

Every gRPC call ends with a status: `OK` or one of sixteen codes. The code is the machine-readable part of the contract. The message is a human-readable string — write it well, log it, display it, but never let client logic parse it: messages change wording between versions, codes do not. The codes you will actually use, grouped by what the client should do:

- **Fix the request, do not retry:** `InvalidArgument` (malformed or illegal input), `NotFound` (the named thing does not exist), `AlreadyExists`, `FailedPrecondition` (the request is well-formed but the system's state forbids it — insufficient stock is the textbook case), `OutOfRange`, `Unauthenticated`, `PermissionDenied`.
- **Retry as-is, later:** `Unavailable` (service or a dependency down — transient by definition), `ResourceExhausted` (back off; it may carry a retry delay), `Aborted` (a conflict the caller can resolve by re-reading and retrying).
- **Ambiguous — the Session 1 group:** `DeadlineExceeded` (your budget expired; outcome unknown), `Cancelled` (you cancelled; if the handler ignored cancellation, outcome unknown), `Unknown` (an unmapped error — a smell: someone returned a raw error).
- **Your bug:** `Internal`, `DataLoss`, `Unimplemented`.

Two mapping judgements matter most in this course. `FailedPrecondition` versus `InvalidArgument`: if replaying the identical request could succeed later (stock arrives), it is a precondition; if it can never succeed as written (quantity of zero), it is an argument error. And `Unavailable` versus `Internal`: `Unavailable` is a promise that retrying is reasonable; return `Internal` only when retrying the same call is pointless or unsafe.

#### Structured details

The status can carry typed detail messages from `google.rpc` (the `errdetails` package) that clients extract with `status.Details()`:

- `BadRequest` — field violations: which field, what is wrong. This is how validation errors survive the wire as data rather than prose.
- `ErrorInfo` — a machine-readable `reason` (a stable string constant **you** define, e.g. `INSUFFICIENT_STOCK`) plus a metadata map of typed values (available, requested).
- `RetryInfo` — a suggested delay for `ResourceExhausted`/`Unavailable`.

Details are optional sugar: a client that ignores them still gets a sensible code. Design the codes so the contract works with details stripped, then add details to make good clients smarter.

#### The client's decision table

An error model is only real when the client implements it. The pattern used throughout this course: extract the code, branch on the code, use details to refine (print the field violations; read the reason constant; honour the suggested delay), and log the message for humans. "Retry everything three times" is not an error model; it is how a `NotFound` becomes three pointless round trips and a non-idempotent `Unavailable` becomes a duplicate.

### Worked example: the inventory error model

`ReserveStock` (its idempotency guard is Session 14's subject; the error paths are today's) — note every failure leaves as a mapped status, with details where they help:

```go
// ReserveStock is idempotent on reservation_id (Session 14): the first
// call applies the effect; identical repeats replay the stored outcome;
// a repeat with different parameters is AlreadyExists.
func (s *Server) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	if s.Delay > 0 {
		select {
		case <-time.After(s.Delay):
		case <-ctx.Done():
			// Session 5: a context-aware handler stops wasting work.
			return nil, status.FromContextError(ctx.Err()).Err()
		}
	}
	if req.GetQuantity() <= 0 || req.GetReservationId() == "" {
		st := status.New(codes.InvalidArgument, "invalid reservation request")
		detailed, err := st.WithDetails(&errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{
			{Field: "quantity", Description: "must be greater than zero"},
			{Field: "reservation_id", Description: "must not be empty (idempotency key)"},
		}})
		if err == nil {
			return nil, detailed.Err()
		}
		return nil, st.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.reservations[req.GetReservationId()]; ok {
		if prev.productID == req.GetProductId() && prev.quantity == req.GetQuantity() {
			return &pb.ReserveStockResponse{
				ReservationId: req.GetReservationId(), ProductId: prev.productID,
				Quantity: prev.quantity, Replayed: true,
			}, nil
		}
		return nil, status.Errorf(codes.AlreadyExists,
			"reservation %s already exists with different parameters", req.GetReservationId())
	}
	p, ok := s.products[req.GetProductId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	if available := p.onHand - p.reserved; available < req.GetQuantity() {
		st := status.New(codes.FailedPrecondition, "insufficient stock")
		detailed, err := st.WithDetails(&errdetails.ErrorInfo{
			Reason: "INSUFFICIENT_STOCK",
			Domain: "inventory",
			Metadata: map[string]string{
				"available": fmt.Sprint(available),
				"requested": fmt.Sprint(req.GetQuantity()),
			},
		})
		if err == nil {
			return nil, detailed.Err()
		}
		return nil, st.Err()
	}
	p.reserved += req.GetQuantity()
	s.reservations[req.GetReservationId()] = reservation{productID: req.GetProductId(), quantity: req.GetQuantity()}
	s.notifyLocked(req.GetProductId(), p)
	return &pb.ReserveStockResponse{
		ReservationId: req.GetReservationId(), ProductId: req.GetProductId(),
		Quantity: req.GetQuantity(), Replayed: false,
	}, nil
}
```

Two honest observations about this code. The validation is a single combined check: when either field is wrong, the `BadRequest` carries **both** field violations — a simplification the client output below shows (the res-3 call had a present-but-invalid combination and still received both). Per-field precision would split the checks; the contract property that matters — invalid input is rejected with named fields, never applied — holds either way. And the `FailedPrecondition` message is terse ("insufficient stock") because the **numbers** travel in the `ErrorInfo` metadata, which is where a programmatic client should read them anyway.

The scenario client reacts to each error by extracting the code, printing the details it can parse, and naming its decision. Its real output for the three failure families:

```
GetStock(NOPE): code=NotFound msg="product NOPE not found" -> client action: do NOT retry (caller/data problem)
ReserveStock(res-2, SKU-2 x99): code=FailedPrecondition msg="insufficient stock" details=ErrorInfo{reason:INSUFFICIENT_STOCK metadata:map[available:2 requested:99]} -> client action: do NOT retry (caller/data problem)
ReserveStock(res-3, qty 0): code=InvalidArgument msg="invalid reservation request" details=BadRequest{quantity: must be greater than zero} details=BadRequest{reservation_id: must not be empty (idempotency key)} -> client action: do NOT retry (caller/data problem)
```

Notice the second call reserved 3 of SKU-2 earlier in the scenario, leaving 2 available — the `ErrorInfo` metadata **reports the arithmetic**, which is what makes the client's "report the shortfall" decision possible without a second round trip.

### Guided lab: the error contract

+ Write the service's error-model document: a table with one row per failure your service can produce — code, message shape, details attached, and the prescribed client action. `GetStock` and `ReserveStock` give you five rows today.
+ In the client, implement a single `handleErr` helper that takes an error and returns a decision (`retry`, `fix`, `surface`) driven only by the code, refining with details where present. Route every call in the scenario client through it.
+ Deliberate-error drill: temporarily make the server return a raw `fmt.Errorf` from `GetStock`. Observe the client receive `Unknown`, write down precisely which client decisions became impossible, and revert.
+ Validation sweep: call `ReserveStock` with each field missing/invalid in turn and confirm the `BadRequest` details name every offending field in one response, not just the first.


> ***Guided lab.***
>
> 
>   Checkpoint: your error-model table exists; the client's decision for each row is implemented in code, not just written in the table; and the Unknown drill's damage is recorded in your notes.
> 


### Practice exercises

- **Core:** The order API must tell a customer "this product is discontinued" — it exists in the catalogue, but can never be reserved again. Choose the code, the `ErrorInfo` reason constant, and the client action; justify the code against the two alternatives you rejected.
- **Core:** Add a `ResourceExhausted` path: if more than 100 reservations are outstanding for one product, refuse new ones with `RetryInfo` suggesting 2 seconds. Implement the client honouring the suggestion once.
- **Stretch:** A client in another language cannot import your `errdetails` types today. Which parts of your error contract still work for it, and what does that tell you about where the load-bearing parts of an error model live?

### Common errors and pitfalls

- **String-matching error messages in clients.** The server renames a message in a refactor and every client decision table breaks silently. Codes and reason constants are the contract; strings are commentary.
- *`InvalidArgument` for state problems.* Quantity 99 against stock 2 is not an invalid argument — it is a valid request the state refuses. The distinction decides whether the caller retries later or fixes the request; getting it wrong trains clients to do the wrong thing confidently.
- **Leaking internals in messages.** "pq: duplicate key value violates unique constraint" tells an attacker your schema and tells the client nothing actionable. Map at the boundary; log the detail server-side.
- **Details as the only carrier.** If the `reason` exists only inside `ErrorInfo` and the code is `Unknown`, clients without the details library get nothing. Code first, details as refinement.

### Session summary

An error model is a contract: codes grouped by prescribed client action, stable reason constants and typed details as refinement, messages for humans only. The inventory service now fails **informatively** — which Session 5 needs, because the ambiguous codes (`DeadlineExceeded`, `Cancelled`, `Unavailable`) are where the course's real work begins.


> ***Key points.***
>
> 
>   - Branch on codes and reason constants, never on message strings.
>   - `InvalidArgument` = can never succeed as written; `FailedPrecondition` = state forbids it now; `Unavailable` = retrying is reasonable.
>   - Details (`BadRequest`, `ErrorInfo`, `RetryInfo`) refine a contract that already works without them.
>   - A raw Go error on the wire is `Unknown` — and `Unknown` is a defect in your mapping, not a code to design around.
> 


### Recommended videos

No separate video was verified for this session. Revisit Session 3's unary walkthrough (**Golang gRPC** — Moss, 29:47 — https://www.youtube.com/watch?v=YudT0nHvkkE) and watch how its handler returns errors, then compare with this session's mapping discipline.

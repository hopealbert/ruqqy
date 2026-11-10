## Chapter 14 — context II: deadlines, causes, and values discipline

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** apply timeouts and deadlines declaratively; attach and read cancellation causes; follow the values discipline without exception


### Theory

#### Deadlines are budgets, not appointments

`WithTimeout(parent, d)` is `WithDeadline(parent, now+d)` — one mechanism, two spellings. A deadline set on a parent is a **budget for the whole subtree**: a child asking for an hour under a parent with 60 ms left gets 60 ms, because derivation intersects lifetimes rather than extending them (exercise 14.3 demonstrates). Design reading: when you pass a context down, you are handing over the remainder of a budget, and code that derives generous fresh timeouts at every layer is quietly refusing the budget discipline — its callers' deadlines stop meaning anything.

When `Done` closes, `ctx.Err()` reports the **mechanism**: `context.Canceled` (someone called cancel) or `context.DeadlineExceeded` (the clock did). Since Go 1.20, `WithCancelCause` adds the **reason**: `cancel(err)` records a cause, and `context.Cause(ctx)` retrieves it — wrapped so `errors.Is` still recognises your sentinels — from anywhere in the tree. Example 1 shows both: an upstream failure recorded as cause reads differently from a deadline, and the difference is what an operator needs at 3 a.m. Note the subtlety: `Cause` returns `ctx.Err()` itself when no cause was provided, so calling it is always safe.

#### The discipline rules, as law

These are the most-reviewed conventions in Go; the course states them as law because every one of them prevents a named production bug class:

- *Context is the first parameter, named `ctx`.* Uniformity is what makes cross-codebase review fast.
- **Never store a context in a struct.** A struct field outlives operations; a context **is** an operation's lifetime. Store the ingredients (clients, config), accept `ctx` per method.
- **Never pass a nil context.** If you have none, pass `context.TODO()` and accept the review comment.
- *Never derive from `Background` mid-tree* (Chapter 13's secession bug).
- **Values are for request-scoped metadata crossing API boundaries** — a request ID, an authenticated identity — carried with an **unexported typed key** so no other package can collide with or forge the entry. Values are never for optional parameters, configuration, loggers, or dependencies: those belong in explicit parameters and struct fields, where the compiler can see them. A function whose behaviour depends on a context value it does not document has hidden inputs, and hidden inputs are untestable inputs.
#### Worked example: Causes: why the work stopped


The first tree is cancelled **with a cause** — an upstream failure — and the program unwraps it with `errors.Is` at the top level, thirty milliseconds and one goroutine-hop away from where it happened. The second tree ends by deadline and reads as `DeadlineExceeded`. Mechanism in `Err`, reason in `Cause`: report both, and your future self on call will know whether to retry (deadline) or to go and fix the upstream (cause).

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errUpstream = errors.New("upstream service failed")

func main() {
	// WithCancelCause records WHY the work stopped; context.Cause
	// unwraps it at any depth of the tree.
	ctx, cancel := context.WithCancelCause(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond) // simulated failure arrives
		cancel(errUpstream)
	}()
	<-ctx.Done()
	fmt.Println("ctx.Err():", ctx.Err())
	fmt.Println("cause    :", context.Cause(ctx))
	fmt.Println("is upstream failure:", errors.Is(context.Cause(ctx), errUpstream))

	// A deadline reads differently from an explicit cancel, and
	// the distinction is exactly what Err exists for.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel2()
	<-ctx2.Done()
	fmt.Println("deadline ctx.Err():", ctx2.Err(),
		"| is DeadlineExceeded:", errors.Is(ctx2.Err(), context.DeadlineExceeded))
}```
Real output of a verified run:

```text
ctx.Err(): context canceled
cause    : upstream service failed
is upstream failure: true
deadline ctx.Err(): context deadline exceeded | is DeadlineExceeded: true
```
=== Worked example: Values done lawfully


The request ID crosses from the "middleware" that minted it to the handler that logs it, keyed by an unexported struct type that exists in exactly one package — collision and forgery are both impossible by construction. Note the second call: an absent value yields the zero value and the code copes, rather than a panic or a fabricated default. And note what is *not* in the context: no configuration, no logger, no retry count. Those take explicit parameters, as exercise 14.2's refactor hammers home.

```go
package main

import (
	"context"
	"fmt"
)

// The one legitimate use of context values: request-scoped
// metadata that must cross API boundaries. The key type is
// unexported, so no other package can collide with or forge it.
type requestIDKey struct{}

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// ctx is the first parameter, named ctx, passed explicitly
// per call and never stored in a struct.
func handle(ctx context.Context) {
	fmt.Println("handling request", requestID(ctx))
}

func main() {
	ctx := withRequestID(context.Background(), "req-8f42")
	handle(ctx)
	handle(context.Background()) // no ID: prints empty, no panic
	fmt.Println("second line shows an empty id above: absence is handled, not hidden")
}```
Real output of a verified run:

```text
handling request req-8f42
handling request 
second line shows an empty id above: absence is handled, not hidden
```

### Guided lab


Work in a fresh module (`go mod init lab14`).

+ Convert Chapter 13's worker tree to deadline-driven shutdown: the root gets 100 ms; every worker exits on the deadline and logs `ctx.Err()`; a monitor prints the **cause chain** at the root. Swap the deadline for a `WithCancelCause` failure at 50 ms and compare the two logs line by line.
+ The abuse clinic: write five small functions, each breaking exactly one discipline rule (stored context, nil context, Background mid-tree, string key, config-in-value). Exchange with a partner (or tomorrow's you): name the rule per function, then refactor each to lawful shape.
+ Budget audit: build a three-level call chain where each level derives a timeout **double** its parent's remaining budget, and print each level's actual `Deadline()`. Write the sentence explaining why the prints refuse to grow.


> ***Guided lab.***
>
> Step 1's two shutdowns are distinguishable from their logs alone. Step 3 shows every level's deadline capped at the root's — derivation intersects; it never extends.


### Practice exercises

**Core — Which way did it end? (Solution 14.1).** Report DeadlineExceeded and Canceled distinctly using errors.Is on ctx.Err after Done closes. Solutions are in Appendix A.

**Core — Five abuses, corrected (Solution 14.2).** Refactor a service that kept config and retries in context values and its context in a struct field: explicit parameters, per-method ctx, no stored lifetime. Solutions are in Appendix A.

**Stretch — The budget is shared (Solution 14.3).** Demonstrate that a child derived with an hour under a 60 ms parent still dies at 60 ms, reading its real Deadline to prove it. Solutions are in Appendix A.

### Common errors and pitfalls


- **String context keys.** `ctx.Value("id")` collides with any other package's `"id"` and can be forged by callers. Unexported typed keys are not ceremony; they are the access control.
- *Reading `ctx.Err()` before `Done` closes and treating nil as permanent.* `Err` is nil **until** the context ends; polling it is not a subscription — select on `Done`, then read.
- **Timeouts so large they are decorations.** A 24-hour timeout under a 30-second caller deadline does nothing except mislead the reader. Layers inherit budgets; set local timeouts only when you mean a **shorter** one.
- **Cause without Is.** Causes are wrapped; compare with `errors.Is`/`As`, never with `==`.

### Session summary


Deadlines are subtree budgets that derivation can only shrink. `Err` reports the mechanism (canceled vs deadline), `Cause` (Go 1.20+) carries the reason across the tree in an `errors.Is`-friendly wrap. The discipline rules — first parameter, never stored, never nil, never re-rooted, values only for request-scoped metadata under typed keys — are law in this programme because each prevents a bug class you have now either met or staged.


> ***Key points.***
>
> 
> 
> - Mechanism in Err, reason in Cause; report both.
> - A child cannot outlive its parent's budget, whatever timeout it asks for.
> - Context in a struct field is a lifetime stored past its welcome.
> - Values: request-scoped metadata, typed unexported keys, nothing else — ever.
> 
> 


### Recommended videos

- **Golang UK Conference 2017 — How to Correctly Use Package Context** — Jack Lindamood (32:21). Second visit, values half: compare the talk's misuse catalogue with your abuse-clinic five. https://www.youtube.com/watch?v=-_B5uQ4UGi0

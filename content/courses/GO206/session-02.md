## Chapter 2 — Structured Logging with log/slog

### Objectives and time budget

By the end of this session you can:

- Explain how `log/slog` is put together — `Logger`, `Handler`, `Record`, `Level` — and why the split matters.
- Emit structured attributes instead of formatted strings, and group related attributes.
- Set one logging standard for a service: handler choice, level policy, a fixed attribute schema.
- Redact secrets by construction, so a token cannot reach the log even by accident.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### From strings to data

A formatted log line — `fmt.Printf("order %d done in %v", id, d)` — bakes the data into a sentence. To use it later, a person (or a parser) must reverse-engineer the sentence. A structured log record keeps the data as data: a timestamp, a level, a message, and a set of key–value attributes. The rendering — one line of JSON, or a coloured console line — is a presentation choice made by the handler, not by the code that produced the event. That single move is what makes logs queryable: "show me records where `order_id` = 1042 and `level` ≥ WARN" is a filter over fields, not a prayer over phrasing (recall Chapter 1's missing word "error").

#### The four moving parts

- A *`slog.Record`* is one event: time, level, message, attributes.
- A *`slog.Logger`* is the API your code calls (`InfoContext`, `ErrorContext`, …). Loggers are cheap to derive: `With` returns a child logger that stamps extra attributes on every record — this is how `service=order-api` gets onto every line without being typed at every call site.
- A *`slog.Handler`* decides how a record is rendered and where it goes. The standard library ships `TextHandler` (key=value lines, kind to humans at a terminal) and `JSONHandler` (one JSON object per line, kind to machines and log pipelines). Because handlers are an interface, the same code can log readably on a laptop and as JSON in a container — selected by configuration, not by edits.
- A *`slog.Level`* is an ordered severity (`DEBUG` −4, `INFO` 0, `WARN` 4, `ERROR` 8). The handler's configured minimum level filters records before they cost anything to render. Levels are a discipline, not decoration; see the policy below.

Always call the `…Context` variants (`InfoContext(ctx, …)`) in service code. Today the context may carry nothing the handler uses; from Chapter 3 onwards it carries the request-scoped logger and, from Chapter 9, the trace ID — code written with context now needs no retrofit later.

#### Attributes and groups

Attributes come in two styles. The variadic `any` pairs — `log.Info("msg", "order_id", 1042)` — are convenient but can silently produce a malformed record if a key is not a string or the count is odd (you get a `!BADKEY` attribute instead of an error). The typed constructors — `slog.Int("order_id", 1042)`, `slog.String(...)`, `slog.Duration(...)`, `slog.Group(...)` — cannot be malformed and are measurably faster. The course standard is: typed constructors everywhere in service code.

`Group` nests related attributes under one key (`payment.provider`, `payment.token`), which keeps large records navigable and lets a log pipeline index or drop a whole group at once.

#### Level discipline

Levels fail in both directions. Log everything at `INFO` and the stream is noise in which the one `ERROR` drowns; log too little and the incident has no evidence. The capstone standard used from this chapter on:


| **Level** | **What earns it** |
| --- | --- |
| DEBUG | Detail a developer wants while working on this code path; off in production by default |
| INFO | Business-meaningful events on the happy path: order placed, payment authorised, job completed — one or two per operation, not one per line of code |
| WARN | Something is wrong but the operation succeeded or degraded: low stock, a retry that eventually worked, a slow dependency |
| ERROR | The operation failed and a human may need to know: order failed, job abandoned, downstream unreachable |


#### Redaction by construction

"You must remember not to log the token" is a policy that fails the first time someone is in a hurry. The robust approach makes the secret type redact itself: implement `slog.LogValuer` on the type, and every handler renders the redacted form. A secret that cannot be printed cannot leak through a careless `slog.Any`. The worked example shows this with an API token; apply the same pattern to passwords, card data and authorisation headers (the correct value for card data is usually "log nothing at all" — even a redacted marker can confirm a card was present; when in doubt, omit the attribute).

#### Comparison: what you may know from other languages

If you come from Java, `slog` resembles SLF4J's facade-plus-backend split, except the facade and two backends ship in the standard library. From Python, it is `logging` with structured attributes done properly instead of `extra=` dicts bolted on. From Node, it is closest to `pino`: JSON lines, child loggers, level filtering — the child-logger pattern in particular transfers directly.

### Worked example: the course logging standard

```go
// Chapter 2, Example 1 — the course logging standard with log/slog:
// one logger per service, attributes instead of formatted strings,
// level discipline, groups, and secret redaction via LogValuer.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"
)

// apiToken is a secret type that redacts itself wherever it is logged.
type apiToken string

func (apiToken) LogValue() slog.Value { return slog.StringValue("REDACTED") }

func main() {
	// The standard: JSON to stdout in deployed environments.
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})).With(
		slog.String("service", "order-api"),
		slog.String("version", "1.0.0"),
	)

	ctx := context.Background()

	log.InfoContext(ctx, "order placed",
		slog.Int("order_id", 1042),
		slog.String("customer", "amina"),
		slog.Int("total_pence", 2599),
		slog.Duration("elapsed", 183*time.Millisecond),
	)

	// Groups keep related attributes under one key instead of a flat sprawl.
	log.InfoContext(ctx, "payment authorised",
		slog.Group("payment",
			slog.String("provider", "sandbox-pay"),
			slog.Any("token", apiToken("tok_live_9f27SECRET")),
		),
	)

	// Level discipline: Debug exists but is filtered out at LevelInfo.
	log.DebugContext(ctx, "cache lookup detail", slog.String("key", "product:7"))
	log.WarnContext(ctx, "inventory low", slog.Int("product_id", 7), slog.Int("stock", 3))
	log.ErrorContext(ctx, "order failed",
		slog.Int("order_id", 1043),
		slog.String("err", "card declined"),
	)
}
```

Real output (timestamps from the verification run):

```text
{"time":"2026-11-09T21:40:33.661347812Z","level":"INFO","msg":"order placed","service":"order-api","version":"1.0.0","order_id":1042,"customer":"amina","total_pence":2599,"elapsed":183000000}
{"time":"2026-11-09T21:40:33.66155575Z","level":"INFO","msg":"payment authorised","service":"order-api","version":"1.0.0","payment":{"provider":"sandbox-pay","token":"REDACTED"}}
{"time":"2026-11-09T21:40:33.661613337Z","level":"WARN","msg":"inventory low","service":"order-api","version":"1.0.0","product_id":7,"stock":3}
{"time":"2026-11-09T21:40:33.661660219Z","level":"ERROR","msg":"order failed","service":"order-api","version":"1.0.0","order_id":1043,"err":"card declined"}
```

(The DEBUG call in the program never appears in the output — the handler's configured level filtered it before rendering.)

Read the output the way an operator would. Every line is self-describing: service and version are stamped by the child logger, elapsed time is a number (rendered in nanoseconds in JSON — a known `slog` behaviour; pipelines typically convert, and Chapter 6's dashboard work uses durations from metrics instead), the token appears as `REDACTED` even though the code passed the real value to `slog.Any`, and filtering this stream for `"level":"ERROR"` works mechanically — compare Chapter 1, where the failure hid behind the phrase "payment failed".


> ***Watch out.***
>
> 
> `elapsed` in nanoseconds surprises everyone once. `slog.Duration` renders as an integer count of nanoseconds in JSON. Decide at the schema level how your pipeline treats it, and apply the decision in every service — mixed units across services make cross-service queries lie.
> 


### Guided lab: migrate the order API to the standard

1. In the capstone's order API, replace every `log.Printf` / `fmt.Println` diagnostic with `slog` calls. Create the base logger in `main`, configured by environment: `JSONHandler` when running under Compose, `TextHandler` for local runs; minimum level from an environment variable.
2. Stamp the service attributes (`service`, `version`) once, on the base logger.
3. Define the attribute schema for the API and write it into the evidence pack: the fixed keys, their types, and which are high-cardinality (order ID, customer) — permitted in logs, forbidden in metric labels (Chapter 5).
4. Audit every existing log statement for secrets and personal data. Wrap token-like values in redacting types; delete statements that log card data at all.
5. Set levels by the discipline table: demote per-line progress chatter to DEBUG, promote genuine failures to ERROR.


> ***Guided lab.***
>
> 
> Feed the API three requests (one failing). You can select exactly the failing request's records by filtering the JSON stream on `level` and `order_id`, and no secret appears anywhere in the output. The schema note is filed in the evidence pack.
> 


### Practice exercises

1. **(core)** Write a program that logs the same event through `TextHandler` and `JSONHandler` and prints both. In two sentences, state when each is the right choice.
2. **(core)** Extend the worked example: add a `customer` type whose `LogValue` shows only the first letter of the email address plus the domain. Log a customer and show the result.
3. **(core)** Deliberately pass a malformed attribute pair (`log.Info("x", "dangling-key")`) and capture what the handler emits. Explain `!BADKEY` and why the course standard forbids untyped pairs in service code.
4. **(stretch)** Write a benchmark comparing a typed-constructor call against the equivalent variadic-pairs call. (Benchmark technique is GO104's; keep it simple — you will do this rigorously in Chapter 13.)
5. **(stretch)** Make the minimum level adjustable at runtime with `slog.LevelVar`: start at INFO, raise to DEBUG from an environment check, and show a DEBUG record appearing only after the change.

### Common errors and pitfalls

- **Using the global default everywhere.** `slog.Info(...)` package-level calls hide which component is speaking and cannot carry service attributes or the request scope. Inject a logger (GO203's constructor discipline) or derive one from context.
- **Formatting data into the message.** `log.Info(fmt.Sprintf("order %d failed", id))` throws away the field. Message = what happened, in stable words; attributes = the values. Messages should be few and greppable; if every message is unique, your message is a string template that belongs in attributes.
- **Logging the error and returning it too.** Then it is printed at every layer and the incident shows five ERRORs for one failure. Standard: log once, at the boundary that handles the failure; wrap and return elsewhere (GO103's discipline, applied).
- *`source` attribution in production.* `HandlerOptions{AddSource: true}` is genuinely useful in development and genuinely expensive and noisy at volume. Keep it behind the same environment switch as the handler choice.

### Session summary

Structured logging turns log lines into data: a `Logger` API, a `Handler` that renders, records that carry typed attributes and groups, levels with an explicit discipline, and redaction implemented on secret types so it cannot be forgotten. The capstone's order API now logs to a written standard with a documented schema — the foundation the next two chapters extend with correlation.


> ***Key points.***
>
> 
> - Message states what happened; attributes carry the values — always typed constructors in service code.
> - Child loggers (`With`) stamp service identity once, not at every call site.
> - Levels are a policy: DEBUG detail, INFO business events, WARN degradation, ERROR failure.
> - Secrets redact themselves via `LogValuer`; the safest secret attribute is the one never logged.
> 


### Recommended videos

See the course video index for this session's verified recordings on structured logging design and `log/slog` in depth. This chapter stands alone without them.

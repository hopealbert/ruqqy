## Chapter 21 — Porting the API to Gin

**Objectives.** By the end of this session you can use Gin's binding and validator tags deliberately; explain precisely where Gin's defaults diverge from this course's strict decoder and envelope; and complete the port so both servers satisfy the same contract — with the divergences documented rather than papered over.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Binding is decoding with opinions

`c.ShouldBindJSON(&in)` decodes the body **and** runs the `binding` tag validator in one call:

```go
type taskInput struct {
	Title string `json:"title" binding:"required"`
	Done  bool   `json:"done"`
}
```

Convenient — and looser than Chapter 10's decoder in ways that matter, all observed live against the port during this pack's verification:

1. **Unknown fields are accepted.** POSTing `{"title":"x","admin":true}` to the Gin create returned **201** — Gin's binding ignores fields the struct does not declare. The stdlib strict decoder answers the identical request **400**, naming the field. This is Chapter 10's mass-assignment lecture, demonstrated by a framework default: the convenience silently dropped the course's strictest guarantee.
2. **The 1 MiB bound is gone.** Binding reads the body without `MaxBytesReader`; the oversized-body 413 contract does not survive the port unless you re-add the bound.
3. **Validation messages change shape.** `binding:"required"` catches the empty title (the port answers 400), but the validator's error text is a Go-struct-flavoured sentence ("Key: 'taskInput.Title' Error: Field validation for 'Title' failed on the 'required' tag"), which the port must translate into the envelope's field-keyed `details` — hand-mapping the validator's output to the same `{"title":"title is required"}` shape is real work that the stdlib version got from a 20-line `validate()` it owns outright.

None of this makes Gin "bad": it makes Gin **defaulted for a different set of trade-offs** — speed of first endpoint over strictness of contract. The professional skill is seeing the defaults, pricing them, and overriding the ones your contract cannot afford: the port keeps binding for ergonomics where it is safe, and exercise 1 puts the strict decoder back inside Gin to show the contract fully restored — at which point you have measured exactly how much of the framework's convenience the contract was using.

#### Middleware, the Gin way

Gin middleware is `func(c *gin.Context)` registered with `r.Use(...)`, calling `c.Next()` to proceed down the chain and `c.Abort()` (usually with a status) to stop it. The mental model rhymes with Chapter 14 — onion order, outer sees more — with two mechanical differences: the chain is an index walked by `Next()` rather than nested handler values, and "after" logic lives after the `c.Next()` call in the same function. `gin.New()` with explicit middleware (as the port uses) versus `gin.Default()` (which pre-installs Logger and Recovery) mirrors Chapter 2's owned-mux argument: know what is in your chain by having written it.

Error handling has a Gin idiom too — `c.Error(err)` collects errors for a central middleware to render. The port does not adopt it: the project's envelope writer is shared, explicit, and already tested; adopting a second error pipeline to render the same envelope buys nothing. Record decisions like this in the findings — "we did not use X, because Y" is the texture of a real framework evaluation.

### Worked example 1: the divergence table, from live probes

| Probe | stdlib server | Gin port (defaults) |
| Create, valid | 201 + `Location` | 201 + `Location` |
| Create, unknown field `admin` | 400, names the field | **201 — field silently ignored** |
| Create, empty title | 400 `validation_failed` + details | 400 (validator), detail must be translated |
| Create, 1.1 MB valid body | 413 `body_too_large` | accepted (no bound) |
| JSON content type | `application/json` | `application/json; charset=utf-8` |
| Missing task | 404 envelope | 404 envelope (identical) |

Every row was captured against the running port in this pack's verification (the unknown-field and empty-title rows are quoted in the codecheck outputs). The table **is** the chapter: a framework's character lives in its defaults, and defaults are only visible to people who probe for them.


The port's create handler after Chapter 21's restoration appears in Appendix H alongside the stdlib implementation; the divergence table below is the chapter's core evidence.

### Guided lab: finish the port, restore the contract

1. Port the remaining endpoints (PUT, DELETE) and run the full probe battery against both servers: the Chapter 13 cycle, the Chapter 10 attack battery, the Chapter 11 error probes.
2. Restore the contract where your API cannot afford the divergence: put Chapter 10's strict decoder in front of binding for the write endpoints (decode strictly into the input struct, then validate with the project's own `validate()`), and wrap the engine with `MaxBytesReader` at the server level. Re-run the battery: the Gin column must now match the stdlib column row for row.
3. Write the findings list: each divergence, its cause, and whether you restored parity or accepted the difference (content-type charset is a legitimate accept; unknown-field acceptance was not).


> ***Guided lab.***
>
> Checkpoint: one battery, two servers, identical contract rows after restoration; findings list written. The port is complete — both binaries are Week 13-demonstrable.


### Practice exercises

1. **(core)** Put the strict decoder inside a Gin handler (as in the lab) and show the unknown-field probe flipping from 201 to 400. Keep the change minimal and note what Gin ergonomics you gave up.
2. **(core)** Render validation failures from Gin's validator into the envelope's `details` map, field-keyed to JSON names, matching the stdlib server's output byte-for-byte on the empty-title probe.
3. **(core)** Write logging + recovery middleware the Gin way for the port, and verify the Chapter 14 experiment still holds: a panic is logged as a 500 with the request ID.
4. **(stretch)** Adopt `c.Error` centralised error rendering for one endpoint and compare — in writing — with the explicit `writeError` calls: lines changed, test impact, and which you would keep.

### Common errors and pitfalls

- **Trusting binding defaults for a public write API.** Unknown fields accepted and unbounded bodies are defaults, not decisions — until you ship them, when they become yours.
- **Leaking validator text to clients.** Struct names and tag internals in an API response are the Chapter 11 leak in framework clothing. Translate to field messages.
- **Double responses.** In Gin, forgetting to `return` after rendering an error lets the handler continue and render again — the "headers already written" class of bug, Chapter 4's law in new dress.
- **Comparing frameworks by hello-world.** The differences that matter live in failure paths, defaults, and edges — exactly what this chapter's battery probes and hello-world never touches.

### Session summary

Gin's binding trades strictness for speed: unknown fields pass, bodies are unbounded, validator messages need translation. The port restores the contract where the API's promises require it and accepts cosmetic differences where they are harmless — with every divergence probed, tabled, and decided. That table, more than the code, is the deliverable Chapter 22 turns into a verdict.


> ***Key points.***
>
> 
> - Framework defaults are decisions you did not make — probe them before they ship.
> - The measured divergences: unknown fields (201 vs 400), body bound (gone vs 413), validation text, content-type charset.
> - Restore parity deliberately where the contract demands it; record accepted differences.
> 


### Recommended videos

- **Go API Tutorial — Make An API With Go** — Tech With Tim — https://www.youtube.com/watch?v=bj77B59nkTQ — about 38 minutes (POST and body binding 14:22, by-ID handlers 21:51, query parameters 29:01). Re-watch the binding section after the lab and list which of its defaults your restored port now overrides.

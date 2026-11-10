## Chapter 12 — Validation basics and the create path

**Objectives.** By the end of this session you can separate decoding (shape) from validation (meaning) cleanly; return all field problems at once in the envelope's `details`; and implement the complete create flow — decode, validate, store, 201 with `Location`.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Shape versus meaning

Chapter 10's decoder answers "is this well-formed input of the declared types?" Validation answers a different question: "is this input **acceptable**?" An empty title is perfectly valid JSON and a perfectly valid string — and a useless task. Keeping the two checks apart matters because they fail differently (a type error names one field and stops; validation collects **every** problem so the client can fix the form in one round trip) and because they live differently: decoding is generic machinery, while validation rules are the domain's own knowledge — title required, at most 200 characters — and belong where the domain lives.

Rules for validation code, learned from the project's `validate.go`:

- **Collect all problems.** The return type is a map from JSON field name to message — `map[string]string` — not a single error. Returning the first problem only forces clients into fix-one-resubmit-repeat loops.
- **Normalise before judging.** The title is trimmed before the emptiness check, so `"   "` is correctly "required". Whether the **stored** value is the trimmed one is a separate, documented decision (the project's create stores the input as sent, minus nothing; its normalise-before-validate stretch variant is exercise 4).
- **Count characters, not bytes.** The limit check uses `len([]rune(title))` — 200 **characters**. A byte count would reject a 150-character title in a non-Latin script, which is a bug that demos in English never catch.
- **Field keys are wire names.** Problems are keyed by JSON field names (`title`), not Go field names, because the map is rendered into the response verbatim.

One design decision to state plainly, because clients will ask: the create input includes a `done` field (the input type is shared with PUT), but **create ignores it — a task is always created not-done.** Creating something already completed is a contradiction the API declines to honour silently; clients set `done` via PUT. Whatever you decide in your own APIs, decide it, document it, and test it — the sin is not the choice but the surprise.

### Worked example 1: validate, then create

```go
type taskInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (in taskInput) validate() map[string]string {
	problems := make(map[string]string)
	title := strings.TrimSpace(in.Title)
	if title == "" {
		problems["title"] = "title is required"
	} else if len([]rune(title)) > maxTitleLen { // 200
		problems["title"] = "title must be at most 200 characters"
	}
	return problems
}

func validationError(problems map[string]string) *appError {
	return &appError{
		status: 400,
		code:   "validation_failed",
		msg:    "request failed validation",
		detail: problems,
	}
}
```

And the handler that composes the week's machinery — strict decode, validate, store, contract-exact response:

```go
func (h *Handlers) createTask(w http.ResponseWriter, r *http.Request) {
	var in taskInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err)
		return
	}
	if problems := in.validate(); len(problems) > 0 {
		writeError(w, validationError(problems))
		return
	}
	t, err := h.Store.Create(in.Title)
	if err != nil {
		writeError(w, internal(err))
		return
	}
	w.Header().Set("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	writeJSON(w, http.StatusCreated, t)
}
```

(The store's methods take no `context.Context` in this course — the file store's operations are fast and in-process; GO201's database store is where context-carrying store methods earn their place, and the interface seam in Chapter 16 is where that change lands.)

Captured end-to-end (project server, real run):

```sh
$ curl -s -i -X POST http://localhost:18096/tasks -d '{"title":"Water the plants"}'
HTTP/1.1 201 Created
Content-Type: application/json
Location: /tasks/2
X-Request-Id: 5ecc395aae7bd291

{"id":2,"title":"Water the plants","done":false}

$ curl -s -X POST http://localhost:18096/tasks -d '{"title":""}'
{"error":{"code":"validation_failed","message":"request failed validation","details":{"title":"title is required"}}}
```

(The `X-Request-Id` header arrives in Chapter 14; the verification run had the full chain assembled.) Note the layering in the failure outputs your probes have now produced across three chapters: unknown field → `bad_request` (shape), empty title → `validation_failed` with details (meaning), oversized → 413 (transport). A client can tell, from the code alone, which conversation it is having with your API.

### Guided lab: complete the create path

1. Add `taskInput`, `validate`, and `validationError` to the project (`validate.go`), and the create handler above (`handlers.go`).
2. Probe five creates: valid; empty title; whitespace-only title; 201-character title (generate it with `python3 -c` or `printf` repetition); valid JSON with `"done":true` — and record that the stored task has `done:false`, per the documented decision.
3. Table-test `validate` directly (pure function): empty, whitespace, exactly 200 runes, 201 runes, and a 150-rune non-ASCII title that must pass.


> ***Guided lab.***
>
> Checkpoint: probes saved; validate tests pass including the rune-count case; milestone M2 is in reach — decoding strict, envelope uniform, create path validated.


4. Answer Weekly Checkpoint Quiz 3 before the next session.

### Practice exercises

1. **(core)** Add a `priority` field (integer 1–5, optional, defaulting to 3 when absent) to a scratch input type, validating range and collecting its problem alongside title problems. Show one response carrying two field problems at once.
2. **(core)** Add a cross-field rule to a scratch type (for example: a task with `done: true` must have a non-empty `note`). Note what cross-field rules cost the "one field, one message" shape, and how your map accommodates it.
3. **(core)** Write the client-side documentation paragraph for the create endpoint: request body, the ignored `done` decision, success response, and every error code it can return. Four to six sentences, no code.
4. **(stretch)** Change validation to **normalise**: store the trimmed title. Find every place the decision is observable (create response, list output, tests) and record what changed.

### Common errors and pitfalls

- **First-problem-only validation.** One resubmission per field. Collect all; the map is the interface.
- **Byte-count length limits.** `len(s)` counts bytes. Character limits count runes. The difference is invisible until a user writes in Arabic, Chinese, or emoji.
- **Validation inside the decoder.** Shape and meaning failures need different shapes of answer. Keep the layers separate and each stays simple.
- **Unkeyed or Go-named detail keys.** The details map is wire format: JSON field names, stable wording.

### Session summary

Decoding certifies shape; validation judges meaning, collecting every field problem into the envelope's `details`. The create flow composes the week's layers — strict decode, validate, store, 201 with `Location` — and each layer's failures are distinguishable by code alone. Documented decisions (create ignores `done`) beat silent surprises.


> ***Key points.***
>
> 
> - Shape (decoder) versus meaning (validation): different questions, different code, different answers.
> - Validation returns **all** problems, keyed by JSON field name.
> - Count runes for character limits; trim before judging emptiness.
> - Create: decode → validate → store → 201 + `Location`.
>

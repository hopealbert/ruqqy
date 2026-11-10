## Chapter 10 — JSON decoding discipline

**Objectives.** By the end of this session you can implement a strict JSON body decoder — bounded, single-value, unknown-fields-rejected — and map each class of bad input to a correct, useful client error; and state what a handler must never do with a body.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### The body is hostile input

Chapter 3 established the body as a one-shot stream. This chapter adds the security posture: every byte of it is attacker-controlled. The failure classes a decoder must survive, each mapping to a distinct client error:

- **Empty body** where a document is required — a client bug, 400.
- **Malformed JSON** — truncated, or not JSON at all — 400.
- **Wrong types** — `"title": 42`, or an array where an object belongs — 400, naming the field where known.
- **Unknown fields** — `"admin": true` in a create-task body. Silently ignoring unknown fields is how mass-assignment bugs are born: the client (or an attacker) sets a field your struct happens to share a name with, or believes it set one it did not. `DisallowUnknownFields` turns this class into a 400.
- **Trailing data** — two JSON values back to back (`{} {}`), or a valid value followed by garbage. A single `Decode` call accepts the first value and ignores the rest; the strict decoder decodes once, then requires the next token to be `io.EOF`.
- **Oversized body** — bounded with `http.MaxBytesReader`, answered 413. Note the ordering subtlety the project verification exposed: size is enforced **as the body streams**, so an oversized body that is also malformed can report either error depending on where decoding fails first; an oversized **valid** document reliably reports 413.

#### The strict decoder

This is the project's decoder, verbatim from `internal/tasks/decode.go` (the `appError` type and its envelope codes are Chapter 11's subject; read them here as "a client error carrying a status"):

```go
const maxBodyBytes = 1 << 20 // 1 MiB

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return badRequest("request body is empty")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &maxErr):
			return &appError{status: http.StatusRequestEntityTooLarge,
				code: "body_too_large", msg: "request body exceeds 1 MiB"}
		case errors.As(err, &typeErr):
			if typeErr.Field == "" {
				return badRequest("request body has the wrong shape")
			}
			return badRequest(fmt.Sprintf("field %q has the wrong type", typeErr.Field))
		case errors.Is(err, io.EOF):
			return badRequest("request body is empty")
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			// The stdlib reports unknown fields as an untyped error;
			// its message names only the offending field, which is
			// safe — and useful — to show the client.
			return badRequest(err.Error())
		default:
			return badRequest("request body is not valid JSON")
		}
	}
	// Exactly one JSON value: a second Decode must hit EOF.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return badRequest("request body must contain a single JSON value")
	}
	return nil
}
```

Learn the shape: bounded reader, strict fields, typed error branches, single-value check. And learn the message policy, which is deliberate: most decoder complaints collapse into one calm sentence ("request body is not valid JSON") because the stdlib's raw wording is neither stable nor particularly helpful to clients; two branches keep specific messages — the wrong-type branch names the client's own field, and the unknown-field message passes through because it names only a field the client itself sent. Specific where it is safe and useful; generic everywhere else.

### Worked example 1: the attack battery

A standalone program runs the strict decoder against nine bodies and prints the verdict for each. Real captured output:

```
valid              -> 201 {"accepted":"ok"}
empty body         -> 400 {"rejected":"400: body is empty"}
whitespace only    -> 400 {"rejected":"400: body is empty"}
truncated          -> 400 {"rejected":"400: invalid JSON (unexpected EOF)"}
wrong type         -> 400 {"rejected":"400: field \"title\" has the wrong type"}
unknown field      -> 400 {"rejected":"400: invalid JSON (json: unknown field \"admin\")"}
two objects        -> 400 {"rejected":"400: trailing data after the JSON value"}
array not object   -> 400 {"rejected":"400: field \"\" has the wrong type"}
plain text         -> 400 {"rejected":"400: invalid JSON (invalid character 'h' looking for beginning of value)"}
```

Study two rows. "Two objects" is the row most hand-rolled decoders get wrong — a single `Decode` happily returns the first object and the handler proceeds, having silently ignored half the request. "Array not object" names field `""` in this standalone version — an ugly edge the project fixes by wording empty-field type errors as "request body has the wrong shape". Note also that the standalone decoder is deliberately **verbose** (it embeds the stdlib's complaint in its message); the project's message policy, shown above, is calmer. Same classification, different bedside manner — the statuses agree on every row.

The battery against the **project** (from its verification runs) adds the boundary cases, in the project's own envelope wording:

```sh
$ POST /tasks with {"title":"x","admin":true}
{"error":{"code":"bad_request","message":"json: unknown field \"admin\""}}

$ POST /tasks with a 1.1 MB valid JSON body
{"error":{"code":"body_too_large","message":"request body exceeds 1 MiB"}}
```

while a garbage body of the same oversize reports its JSON error first — the ordering note from the theory, observed in practice.


#### Worked example 1 — full listing (the battery program)

```go
// Chapter 10, worked example 1: the strict decodeJSON helper and its
// attack battery. The program fires a table of hostile bodies at a
// handler through httptest and prints the verdict for each — the same
// table belongs in the project's test suite.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

const maxBody = 1 << 20

// decodeJSON is the project's helper, exactly as chapter 10 builds it.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &maxErr):
			return fmt.Errorf("413: body too large")
		case errors.As(err, &typeErr):
			return fmt.Errorf("400: field %q has the wrong type", typeErr.Field)
		case errors.Is(err, io.EOF):
			return fmt.Errorf("400: body is empty")
		default:
			return fmt.Errorf("400: invalid JSON (%v)", err)
		}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("400: trailing data after the JSON value")
	}
	return nil
}

type taskInput struct {
	Title string `json:"title"`
}

func create(w http.ResponseWriter, r *http.Request) {
	var in taskInput
	if err := decodeJSON(w, r, &in); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"rejected":%q}`, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{"accepted":%q}`, in.Title)
}

func main() {
	battery := []struct{ name, body string }{
		{"valid", `{"title":"ok"}`},
		{"empty body", ``},
		{"whitespace only", "   "},
		{"truncated", `{"title":`},
		{"wrong type", `{"title":42}`},
		{"unknown field", `{"title":"x","admin":true}`},
		{"two objects", `{"title":"a"} {"title":"b"}`},
		{"array not object", `[{"title":"x"}]`},
		{"plain text", `hello`},
	}
	for _, tc := range battery {
		req := httptest.NewRequest("POST", "/tasks", strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		create(rec, req)
		fmt.Printf("%-18s -> %d %s\n", tc.name, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
```

### Guided lab: the decoder joins the project

1. Add the strict decoder to the project's `decode.go` (the version in the project's code wraps errors in the envelope type — implement it as theory shows; Chapter 11 renames the wrapper).
2. Convert create-task to decode through it. Re-run the nine-case battery against the real server with `curl`, saving outputs.
3. Add handler tests: each battery case as a table row against the real mux (Chapter 5 discipline), asserting status and error code.


> ***Guided lab.***
>
> Checkpoint: all nine battery cases behave identically through tests and through `curl` against the running server; the oversized-valid-body case returns 413.


### Practice exercises

1. **(core)** Run the chapter battery against your project decoder, including a tenth case you design: a valid JSON body of exactly one value followed only by whitespace and a newline. (It must be **accepted** — the second `Decode` hits EOF after whitespace. Confirm and explain.)
2. **(core)** Take a deliberately lenient decoder (plain `json.NewDecoder(r.Body).Decode`) and list, with probes, every battery case it mishandles.
3. **(core)** Compare decoding into a struct versus into `map[string]any` for the same payloads: what errors become undetectable, and what does the map version cost the handler code downstream?
4. **(stretch)** Fuzz the decoder: a `testing.F` target asserting the decoder never panics and always returns a stable verdict class for the same input twice. Run it for a minute and record the execution count. (Reference run in this pack's verification: 45,534 executions in 12 seconds, no failures.)

### Common errors and pitfalls

- *One `Decode`, no trailing check.* Half a request silently ignored — the classic strict-decoder omission.
- *`io.ReadAll` with no bound.* A memory exhaustion vulnerability wearing a convenience's clothes. Bound first (LimitReader or MaxBytesReader), always.
- **Ignoring unknown fields "to be liberal".** Liberal in what you accept is a fine motto for protocols and a poor one for write APIs: it hides client bugs and enables mass assignment.
- **Returning decoder errors verbatim to clients as 500s.** A malformed body is the client's fault (400); a server fault is 500. Conflating them trains clients to ignore your statuses — and trains you to miss real 500s in the noise.

### Session summary

Strict decoding is a small function with a complete policy: bound the body, decode once with unknown fields disallowed, demand EOF after the value, and classify every failure into its correct 4xx with a message that helps the client without exposing the server. The battery of hostile inputs is the specification; a decoder that passes it is done.


> ***Key points.***
>
> 
> - Bound (`MaxBytesReader` → 413), strict fields, exactly one value, typed error branches.
> - Unknown fields are rejected, never silently dropped.
> - Client-caused bad input is 400, in the envelope; never a 500, never a panic, never a partial success.
> 


### Recommended videos

No verified video is assigned to this session; the chapter stands alone. (The pack's verification rule admits only videos whose title, creator and content were confirmed on their pages; this topic's candidates did not all meet it.)

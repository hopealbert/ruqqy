## Chapter 7 — Input validation as a security boundary

**Objectives.** Validate every input class systematically; set hard limits on request size and shape. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### All input is hostile — including your own client's

The trust boundary of an API is the point where bytes become typed values. Everything on the wire side of that point is attacker-controlled: not because every user is an attacker, but because the server cannot distinguish a request crafted by hand from one sent by your own frontend. "Our app never sends that" is not a control; the API is public to anyone who can reach it, and Chapter 1's conventions mean generic tooling — including hostile tooling — speaks to it fluently. TLS changes none of this: HTTPS protects the pipe, not the payload. A beautifully encrypted malformed request is still a malformed request.

Validation therefore happens at the boundary, in layers, in this order:

1. **Transport limits first** — body size caps (`MaxBytesReader`), timeouts, content-type enforcement. These run before parsing, because parsing an unbounded body is itself the vulnerability (memory exhaustion by upload).
2. **Structural decoding** — strict JSON: one value, known fields only (`DisallowUnknownFields`), no trailing data. Type mismatches fail here.
3. **Semantic validation** — declarative rules on the decoded value: required fields, ranges, lengths, formats, cross-field consistency. The `validator` package's struct tags are the standard tool.
4. **Domain validation** — the rules only the business knows (this product exists, that coupon is live), which belong in the service layer, not the decoder.

Failures at layers 1–3 are 400s (the request violated the API's **shape**); semantic rule failures that parse cleanly are usually 422; both ride Chapter 2's envelope.

#### The traps inside "just decode it"

Three decoding traps recur in Go services. First, numbers: JSON numbers decode into `float64` through `interface{}` and silently lose integer precision — money in pence must decode into `int64` fields, never through a generic map. Second, permissive binding: decoding into the **stored** struct lets clients set fields you never meant to accept — the mass-assignment vulnerability, given its own chapter later (19); the decode-into-a-request-DTO discipline starts here. Third, duplicate and trailing data: two JSON values in one body, or a second object appended after the first, are accepted by a single `Decode` call and ignored — the worked example shows the one extra check that closes it.

### Worked example 7.1 — the boundary, in layers

```go
// Chapter 7, worked example 1: strict decoding + declarative
// validation + hard size limits on a write endpoint.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type createOrder struct {
	CustomerEmail string `json:"customer_email" validate:"required,email"`
	Items         []item `json:"items" validate:"required,min=1,max=50,dive"`
	Note          string `json:"note" validate:"max=500"`
}

type item struct {
	ProductID int64 `json:"product_id" validate:"required,gt=0"`
	Qty       int   `json:"qty" validate:"required,gte=1,lte=99"`
}

var validate = validator.New()

// decodeStrict is the boundary: capped size, exactly one JSON value,
// no unknown fields, then semantic validation.
func decodeStrict(c *gin.Context, dst any) error {
	if ct := c.ContentType(); ct != "application/json" {
		return errors.New("Content-Type must be application/json")
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must contain exactly one JSON value")
	}
	return validate.Struct(dst)
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.POST("/v1/orders", func(c *gin.Context) {
		var in createOrder
		if err := decodeStrict(c, &in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "accepted", "items": len(in.Items)})
	})
	_ = r.Run("127.0.0.1:8107")
}
```

`decodeStrict` is the chapter in one function: content-type checked before reading, size capped **during** reading, unknown fields rejected by the decoder, a second decode proving there is exactly one JSON value, and the validator running last on a fully-typed struct. The attack traffic is the point of the exercise — read what each attempt teaches:

```text
$ valid body
{"items":1,"status":"accepted"}
$ unknown field (mass-assignment attempt: role)
{"error":"json: unknown field \"role\""}
$ qty out of range (validator)
{"error":"Key: 'createOrder.Items[0].Qty' Error:Field validation for 'Qty' failed on the 'lte' tag"}
$ bad email (validator)
{"error":"Key: 'createOrder.CustomerEmail' Error:Field validation for 'CustomerEmail' failed on the 'email' tag"}
$ wrong content type
{"error":"Content-Type must be application/json"}
$ oversized body (>16 KiB cap)
{"error":"http: request body too large"}
$ two JSON values in one body
{"error":"body must contain exactly one JSON value"}
```

Note the oversized body: the rejection message is `http: request body too large` — the cap fired inside the decoder, before the note's 500-character rule was ever consulted. Layer order is visible in the errors if you read them in sequence.

### Guided lab — validation on every write endpoint

1. Extract `decodeStrict` into the capstone's HTTP package and apply it to every write endpoint (products, orders, users, carts). **Checkpoint:** a search of the codebase finds no remaining `ShouldBindJSON` on a write path.


> ***Guided lab.***
>
> Strict decoding is a property of the surface, not of individual handlers. One permissive endpoint is the boundary's actual strength.


2. Add validator tags to every request DTO: required fields, numeric ranges from the contract (quantities 1–99, limits 1–100), string lengths, email format. The contract from Chapter 5 is your source for the numbers — where they disagree, the contract wins and the code changes.
3. Set body caps per endpoint class: small JSON writes at 16 KiB (as in the example) unless a specific endpoint justifies more, in writing.
4. Write rejection tests mirroring the worked example's seven cases against the capstone's order creation: unknown field, out-of-range quantity, bad email, wrong content type, oversized body, double JSON value, malformed JSON. Each asserts 400 and the envelope shape.
5. Fuzz the decoder briefly: `go test -fuzz` with a target that feeds arbitrary bytes to `decodeStrict`'s decode step and asserts only "no panic" (Chapter 23 develops fuzzing properly).

**Deliverable:** the validation layer on all write endpoints, with the rejection test-suite passing.

### Practice exercises

1. **(core)** A file-upload endpoint legitimately needs 10 MB bodies. Adapt the layered design: which limits change, which must not, and what new layer-1 risk appears that JSON endpoints do not have?
2. **(core)** Your API accepts a `placed_between` filter with two timestamps. Which layer rejects `placed_between=banana`, which rejects an end before its start, and which status code goes with each?
3. **(core)** Explain why validating twice — once in the handler and once in the service — is not wasteful duplication when the service is also called by a background worker. Where does the **boundary** validation live, and what does the service's own validation protect?
4. **(stretch)** JSON allows duplicate keys (`{"qty":1,"qty":2}`). Determine what Go's decoder does with them, decide what your API should do, and implement detection if you judge the default unsafe for your case.

### Common errors and pitfalls

- **Validation as a handler hobby.** If it is not in the shared decode path, coverage is a rumour. New endpoints inherit the boundary only if the boundary is the default.
- **Error messages that teach attackers.** "Unknown field 'is_admin'" is useful debugging for legitimate clients and a map for hostile ones; the balance this course takes: unknown-field rejection is fine to report (the field names a client can legitimately send are public in the contract anyway), while internal validation internals (SQL constraints, file paths) never appear.
- **Caps set in the reverse proxy only.** Defence in depth aside, your tests cannot exercise a limit that lives outside the code. Set it in both places; test the code one.
- *Trusting `Content-Length`.* It is a claim, not a measurement. `MaxBytesReader` measures.

### Session summary


> ***Key points.***
>
> 
> - The boundary is where bytes become values; everything before it is hostile by definition, whatever TLS says.
> - Layers, in order: transport limits → strict decoding → declarative validation → domain rules. Order is visible in the errors.
> - Decode into request DTOs, never into stored records. One JSON value, known fields only.
> - A limit that exists only in proxy config does not exist for your tests.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 10 at 34:04–37:35 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 10 on request validation and compare its layering with this chapter's four-layer order.

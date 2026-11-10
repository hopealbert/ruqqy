## Chapter 23 — encoding/json: the backend's lingua franca

**Objectives.** By the end of this session you can: marshal and unmarshal
with struct tags as a deliberate contract; solve the zero-value
ambiguity with pointer fields; defer decoding with `json.RawMessage`;
write custom `MarshalJSON`/`UnmarshalJSON` for a domain type; and
decode strictly and in streams, handling the typed JSON errors
Chapter 11 promised.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### The field rules, and tags as contract

`json.Marshal`/`json.Unmarshal` see **exported fields only** — an
unexported field is invisible, silently, in both directions. The wire
name defaults to the field name; a struct tag overrides the contract:

```go
type Task struct {
	Title    string `json:"title"`            // renamed
	Assignee string `json:"assignee,omitempty"` // dropped when empty
	Internal string `json:"-"`                 // never crosses the wire
	Count    int    `json:"count,string"`      // number encoded as string
}
```
**(fragment)**

Tags are API in Chapter 17's full sense: renaming a tag value is a
**breaking wire change** with no compiler to warn you — the JSON files
and API consumers of the world are your call sites. `omitempty` drops
zero values (`""`, `0`, `false`, nil, empty collections) — convenient
for output size, hazardous where "explicitly zero" and "absent" mean
different things, which is the next section's whole subject.

#### Presence: the pointer solution

Unmarshal a `{}` into a struct and every field holds its zero value —
indistinguishable from an explicit `{"priority": 0}`. When presence
itself is information (PATCH semantics, optional configuration,
sparse records), the field becomes a **pointer**: `*int` is nil when
absent and points at 0 when explicitly zero. Worked Example 1 proves
both directions — including the testing subtlety its comments record:
reuse one target struct across decodes and the previous decode's
pointer **survives**, faking presence. Fresh target per decode; that
bug has a long production history. (`omitempty` on a pointer field
drops it exactly when nil — the pair of idioms fit together.)

#### Deferred and custom decoding

Two escalation paths when plain structs are not the shape of the data:

- *`json.RawMessage`* — a field typed as raw bytes captures its JSON
  unparsed; an envelope's `kind` field is decoded now, its variant
  payload later, into the right concrete type. The standard pattern
  for polymorphic payloads (events, commands, plugin data).
- **Custom marshalling** — a type implementing `MarshalJSON() ([]byte,
  error)` / `UnmarshalJSON([]byte) error` controls its own wire form
  entirely. Worked Example 2 gives the project's `Date` type the
  `2006-01-02` form instead of `time.Time`'s RFC 3339 default — one
  type-level decision that every file, API response, and test then
  inherits. (Receiver discipline applies: `UnmarshalJSON` needs the
  pointer receiver; a `MarshalJSON` on the value receiver keeps the
  type marshalable from values, pointers, and map/slice elements —
  Chapter 5's `String()` lesson in a new uniform.)

#### Streaming and strictness

`json.Encoder`/`json.Decoder` work on streams (`io.Writer`/`io.Reader`
— Chapter 19's seams) for files and bodies too large or too live for
`Marshal`/`Unmarshal` on whole buffers. The decoder's one essential
switch: `DisallowUnknownFields()` turns unknown keys into errors
(`json: unknown field "titel"`) — the typo-catcher. Library defaults
ignore unknown fields (forward compatibility); a **store** you own
should usually be strict, because the file is yours and a typo'd key
silently dropped is Chapter 11's silent-corruption pattern again.
Errors are typed as promised: `*json.SyntaxError` (with `Offset`,
Chapter 11) and `*json.UnmarshalTypeError` (field, value, expected
type) — extract with `errors.As`, never parse messages.

A note for currency: an experimental `encoding/json/v2` exists behind
a build experiment in current Go. This course teaches v1 — the
production default everywhere you will work this year — and the v2
design changes none of this chapter's concepts.

### Worked example 1 — tags, presence, and deferred decoding

```go
// Chapter 23, Example 1: tags are the JSON contract; pointers detect
// presence; RawMessage defers decoding of a variant payload.
package main

import (
	"encoding/json"
	"fmt"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	Assignee string `json:"assignee,omitempty"` // omitted when ""
	Priority *int   `json:"priority,omitempty"` // pointer: absent vs 0 differ
	Internal string `json:"-"`                  // never marshalled
}

func main() {
	three := 3
	full := Task{ID: 1, Title: "Write the GO103 pack", Assignee: "sam", Priority: &three, Internal: "secret"}
	bare := Task{ID: 2, Title: "Review pull requests"}

	out, _ := json.Marshal(full)
	fmt.Println("full:", string(out))
	out, _ = json.Marshal(bare)
	fmt.Println("bare:", string(out))

	// Presence detection on the way in.
	// A fresh target per decode: reusing one struct would keep the
	// previous decode's pointer and fake a "present" result.
	var withZero struct {
		Priority *int `json:"priority"`
	}
	_ = json.Unmarshal([]byte(`{"priority": 0}`), &withZero)
	fmt.Println("explicit zero present:", withZero.Priority != nil)

	var absent struct {
		Priority *int `json:"priority"`
	}
	_ = json.Unmarshal([]byte(`{}`), &absent)
	fmt.Println("absent field present:", absent.Priority != nil)

	// Deferred decoding: read the envelope now, the payload later.
	var env struct {
		Kind    string          `json:"kind"`
		Payload json.RawMessage `json:"payload"`
	}
	_ = json.Unmarshal([]byte(`{"kind":"task","payload":{"id":7,"title":"Book flights"}}`), &env)
	fmt.Println("envelope kind:", env.Kind, "| raw payload:", string(env.Payload))
}
```

Output:

```
full: {"id":1,"title":"Write the GO103 pack","done":false,"assignee":"sam","priority":3}
bare: {"id":2,"title":"Review pull requests","done":false}
explicit zero present: true
absent field present: false
envelope kind: task | raw payload: {"id":7,"title":"Book flights"}
```

Read the `full` line for three tag decisions at once: `internal` is
gone (the `-` held even though the field was set), `assignee` crossed
because non-empty, and `done:false` is **present** — `Done` has no
`omitempty`, a deliberate choice wherever "not done" is a fact worth
stating. The `bare` line shows the symmetrical drops. Presence then
proves itself both ways — and the envelope pattern closes the example:
two-phase decoding, kind first, payload preserved byte-exact for its
real type.

### Worked example 2 — strict streaming decode and the custom Date

```go
// Chapter 23, Example 2: streaming decode with strictness on, the
// error types Chapter 11 promised, and a custom date type whose
// MarshalJSON/UnmarshalJSON give JSON the project's date format.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Date marshals as "2006-01-02" — the project's format, not RFC 3339.
type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	t, err := time.Parse(`"2006-01-02"`, string(data))
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Due   *Date  `json:"due,omitempty"`
}

func main() {
	due := Date{time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)}
	out, _ := json.Marshal(Task{ID: 1, Title: "Write the GO103 pack", Due: &due})
	fmt.Println("marshalled:", string(out))

	// Strict decoding: an unknown field is rejected, by name.
	dec := json.NewDecoder(strings.NewReader(`{"id":2,"titel":"typo field"}`))
	dec.DisallowUnknownFields()
	var t Task
	err := dec.Decode(&t)
	fmt.Println("strict decode err:", err)

	// Type mismatches surface as *json.UnmarshalTypeError via As.
	err = json.Unmarshal([]byte(`{"id":"one","title":"x"}`), &t)
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		fmt.Printf("type error: field %s got %s, wants %s\n", typeErr.Field, typeErr.Value, typeErr.Type)
	}

	// Round-trip through the custom date.
	var back Task
	_ = json.Unmarshal(out, &back)
	fmt.Println("round-tripped due:", back.Due.Format("2006-01-02"))
}
```

Output:

```
marshalled: {"id":1,"title":"Write the GO103 pack","due":"2026-11-20"}
strict decode err: json: unknown field "titel"
type error: field id got string, wants int
round-tripped due: 2026-11-20
```

The `Date` type embeds `time.Time` (Chapter 3) and overrides its wire
form — so a task's due date is `"2026-11-20"` in every file, while in
Go it remains a full time for Chapter 22's arithmetic. The strict
decoder earns its line: `"titel"` is rejected **by name**, at decode
time, instead of materialising as a silently empty title in someone's
list next month. And the round-trip closes the loop the lab demands:
marshal out, unmarshal back, the date intact.

### Guided lab — the JSON store (third implementation)

Give the task manager JSON persistence as the third `Store`
implementation behind Session 6's interface:

1. Writes stream through a `json.Encoder`; reads decode with a
   `json.Decoder` with `DisallowUnknownFields` enabled.
2. The due-date field uses the custom `Date` type with the
   `2006-01-02` form.
3. Round-trip the entire Block 1 dataset through the new store and run
   the same behaviour checks the other two implementations pass.


> ***Guided lab.***
>
> 
>   The JSON store passes the identical golden behaviour suite; a
>   hand-typo'd key in the data file is rejected by name; and a task
>   with a due date round-trips with its date intact and formatted
>   `2006-01-02` in the file.
> 


### Practice exercises

1. **(core)** Control a type's wire form with tags: renamed fields, an
   omitted-when-empty field, and a never-marshalled field — marshal
   populated and empty instances and show both outputs.
2. **(core)** Decode strictly: a payload with one typo'd key must fail
   with the unknown-field error naming the key; the same payload
   without strictness succeeds — comment on which behaviour a store
   should choose and why.
3. **(core)** Give a `Duration` type a custom JSON form: it travels as
   its string (`"1h30m0s"`), not as a nanosecond integer; marshal and
   unmarshal it both ways.
4. **(stretch)** Decode by kind: an envelope with a `kind` field and a
   `RawMessage` payload, decoded in two phases into two different
   concrete payload types — the event pattern from this chapter's
   theory.

### Common errors and pitfalls

- **Unexported fields expected on the wire.** Invisible both ways, no
  error. If data vanishes across a round-trip, check capitalisation
  before anything else.
- *`omitempty` eating meaningful zeros.* An explicit `false`, `0`, or
  `""` that **means** something disappears. Omit-empty is an output
  policy, not a default to sprinkle.
- **Reused decode targets.** Yesterday's pointers survive into today's
  decode and fake presence (Example 1's comment). Fresh target,
  every decode.
- **Tag typos.** `json:"titel"` compiles beautifully and renames your
  field on the wire for everyone, forever. Tags are strings; only
  tests and strict round-trips guard them — another GO104 habit to
  start early.
- **Lenient decoding of your own files.** Unknown fields ignored means
  corrupt or future-format files degrade silently. Your store, your
  strictness.


> ***Watch out.***
>
> 
>   A JSON schema is a public contract the moment another program — or
>   last month's version of yours — reads the file. Changing a tag is a
>   migration, with old data in the wild: treat it with Chapter 10's
>   boundary seriousness, because the compiler will not help you here.
> 


### Summary

JSON in Go is struct fields plus tags, with pointers for presence,
`RawMessage` for deferral, custom marshalling for domain types,
streaming codecs for scale, and strictness for stores you own. The
JSON store joins memory and file behind the same interface — three
implementations, one contract: Week 1's promise, fully cashed.
Tomorrow: integration, review, and the milestone.


> ***Key points.***
>
> 
>   - Exported fields only; tags rename, omit, exclude, or string-encode
>     — and are wire API.
>   - Pointers detect presence; fresh target per decode.
>   - `RawMessage` defers; `MarshalJSON`/`UnmarshalJSON` customise a
>     type everywhere at once.
>   - Strict decoding (`DisallowUnknownFields`) for files you own;
>     typed errors via `errors.As`.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself).

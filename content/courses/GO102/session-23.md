## Chapter 23 — JSON in depth, and choosing data formats

### Objectives and time budget

*Session 23 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature labs L24, L25, L26. Core EO3 support. (The `encoding/json` library is GO103's; this session is the format itself.)*

By the end of this session you can:

- state JSON's grammar precisely — the six types, the string rules, and what the format forbids — and repair malformed documents by naming their exact fault;
- explain JSON numbers as IEEE-754 doubles and demonstrate the integer-precision cliff beyond 2^53, with its consequences for IDs;
- distinguish `null`, absent and empty as three different statements, and detect each with tooling;
- use `jq` as a power tool: filtering, mapping, reshaping and validating real API-shaped payloads;
- compare the format landscape — JSON, YAML, XML, form encoding, multipart, binary formats — and justify a choice per scenario from trade-offs.

**Deliverable:** `json-field-guide.md` — the repaired malformed deck with each fault named, the precision experiment results, and a five-scenario format-selection table.

### Theory

#### The grammar, precisely

JSON is a **format**, specified independently of JavaScript (whatever its name suggests): a document is one value — an **object** (unordered name/value pairs, names are strings), an **array** (ordered values), a **string**, a **number**, `true`, `false`, or `null`. Strings are double-quoted, with escapes (`\" \ \/ \b \f \n \r \t \uXXXX`) and a hard rule: control characters may not appear literally. Numbers are decimal with optional fraction/exponent — no hex, no leading zeros, no leading `+`, no `NaN`, no `Infinity`.

What JSON **forbids** is where the bugs live (misconception 13): no comments, no trailing commas, no single quotes, no unquoted keys, one document per payload. Every entry in the repair deck below is a JavaScript-ism or a human-ism that JSON's grammar rejects — and every strict parser rejects identically, because the grammar is small enough to have no dialects. That strictness is a **feature** for interchange: there is exactly one way to be valid, and validation is decidable by any tool in milliseconds (`jq . file`, or a Go decoder in GO103).

Two modelling notes before the tooling. Objects are **unordered**: `{"a":1,"b":2}` and `{"b":2,"a":1}` are the same value; a consumer that depends on key order is broken by design (and arrays exist precisely where order means something). Duplicate keys are the grammar's grey area — parsers typically keep the last; documents with duplicates are defective even where accepted. And **validation is more than parsing**: a document can be perfect JSON and wrong data (a string where an ID belongs, a missing required field). Parsing asks "is it JSON?"; validation asks "is it **our** JSON?" — GO103/GO202 build the second habit (types, schemas) on today's first one.

#### Numbers: the 2^53 cliff

JSON's grammar permits arbitrary-precision numerals; its **ecosystem** does not guarantee them. The dominant interpretation — JavaScript's, and the default of most decoders including Go's generic decode — is the IEEE-754 double: 53 bits of integer precision. Integers up to 2^53 − 1 = 9007199254740991 round-trip exactly; beyond that, values silently **change**: 9007199254740993 arrives as 9007199254740992. Not an error — a different number, delivered confidently.

For backend work the consequence is precise: **64-bit IDs (database sequences, snowflake IDs, timestamps in nanoseconds) exceed the cliff.** The standard defences: transmit IDs as strings (the industry norm — every major API does this), or decode with explicit number handling (Go's `UseNumber`, other languages' big-decimal types), and never let an ID pass through a float-typed field anywhere on its journey — including, as the experiment shows, inside tools you trust.

#### null, absent, empty: three statements

```json
{"id": 42, "title": "ship it", "done": true}
{"id": 9007199254740993, "title": "write tests", "done": false, "due": null}
{"id": 43, "title": "review PR", "done": false, "due": "2026-11-12"}
```

(These are the pack's fixture tasks, verbatim.) Task 2's `due` is `"2026-11-12"`; task 0's `due` is **present and null** — "we know there is no due date (yet)"; task 1 **omits** `due` — "the question does not apply / was not recorded". `null` is a statement; absence is a different statement; and `""`, `0`, `[]` and `{}` are fourth and fifth statements again (present, and empty). APIs collapse these distinctions at their peril — "clear the field" (null) vs "leave it unchanged" (absent) is the entire semantics of PATCH design (Chapter 19) — and consumers must detect each state with tools that can: a plain field read cannot separate null from absent, as the probes below prove.

#### jq: the JSON power tool

`jq` is a stream processor for JSON: a filter in, transformed JSON out — Chapter 3's pipeline philosophy, typed. The working core: `.` identity; `.field`, `.a.b`, `.[0]`, `.[]` (iterate); pipes inside jq (`|` composes filters); `select(cond)` filters arrays; `map(f)` transforms; `has("k")`, `keys`, `length`, `type`; construction (`{name: .title}`) builds new documents; `-r` prints raw strings (for feeding shell pipelines); `-e` makes the exit status reflect truthiness — validation as a scriptable check (Session 6's contract habit, again). The lab's suite takes the fixture payload apart with all of these.

#### The format landscape


| **JSON** | The API default: strict, universal tooling, human-readable enough, doubles for numbers. Weaknesses: no comments/dates/binary, verbose for huge datasets, the precision cliff. |
| --- | --- |
| **YAML** | A JSON **superset** aimed at configuration: comments, anchors, multi-line strings — paid for with significant whitespace, surprising implicit typing (the famous `no` → boolean `false` in YAML 1.1 country-code accidents), and multiple ways to write the same thing. Superb for hand-edited config (GO205 lives here), risky as an interchange format. |
| **XML** | The previous generation's enterprise standard: namespaces, attributes vs elements (a modelling fork JSON does not have), schema machinery, and verbosity everywhere. You will meet it in legacy and SOAP estates; you will rarely choose it anew. |
| `application/x-www-form-urlencoded` | Flat `key=value&…` pairs: HTML forms' native format. No nesting (by convention only), everything a string. Fine for simple form posts; a poor API format. |
| `multipart/form-data` | The upload format: parts with their own headers, binary-safe — the only sane way to send files plus fields from a browser form. |
| **Binary formats (Protobuf et al.)** | Schema-first, compact, fast, **unreadable** without the schema. Protobuf's teaching home is GO204; at format level: choose it for high-volume internal RPC where the JSON tax is measured and real, keep JSON at human-facing edges. |


The selection discipline: match format to **audience and failure modes** — who must read it (humans debugging at 2 a.m. argues JSON), who must parse it (strictness argues JSON), how much volume costs (argues binary), and what the ecosystem already speaks. "JSON by default, deviate with a measured reason" is a defensible professional default for this programme.

### Worked examples

The fixture (`api-response.json`, quoted in the theory) is the bench. Note task 0's id: 9007199254740993 — one past the cliff edge, on purpose.

#### Worked example 23.1 — The jq suite core

```sh
$ jq -r '.tasks[] | select(.done == false) | .title' api-response.json
write tests
review PR
$ jq -r '[.tasks[].title] | join(", ")' api-response.json
write tests, ship it, review PR
$ jq '.tasks[0].id' api-response.json
9007199254740993
```

Selection, projection, joining — Chapter 3's recipe in a typed world. And `jq` prints the big ID **exactly**: jq's own internal arithmetic preserves the literal where it can. The next example is about where it cannot.

#### Worked example 23.2 — The precision experiment (L25)

Decode the same document three ways:

```
jq (literal read):        9007199254740993     ← preserved
jq (.tasks[0].id + 0):    9007199254740992     ← arithmetic forces double; value changed
Go, generic decode:       float64 → 9007199254740992
Go, UseNumber + Int64:    9007199254740993 (err=<nil>)
Go, UseNumber + big.Int:  9007199254740993 (arbitrary precision)
```

One document, three fates, determined entirely by **decoder configuration**. jq's filter `+ 0` is the smoking gun: the moment a pipeline **computes** with the ID, it is a double. The Go rows are GO103's preview: generic decoding (into `any`) yields float64 and the loss; `UseNumber` preserves the numeral as text and `Int64()` recovers it exactly; and `big.Int` parses that same preserved numeral at arbitrary precision — exact at any size, at the cost of leaving the built-in number types behind — same bytes, different contract, chosen in code. Conclusion for the field guide: IDs cross JSON as **strings**, or every hop's number handling must be audited — there is no third option.

#### Worked example 23.3 — null vs absent, probed

```sh
$ jq '.tasks[1] | {has_due: has("due"), due: .due}' api-response.json
{ "has_due": false, "due": null }
$ jq '.tasks[0].due' api-response.json
null
```

The trap, demonstrated: `.due` answers `null` for **both** the absent field (task 1) and the present-null field (task 0) — indistinguishable by value. `has("due")` is the discriminator. Any consumer merging records, applying patches or validating completeness needs the `has` question, not the value question. (Go's analogue in GO103: pointer fields and `,omitempty` make the same three states representable — the format's distinctions survive into types only if you choose them to.)

#### Worked example 23.4 — The repair deck, first six

The pack's twelve broken documents, each broken exactly one way; jq's verdicts:

```
01 {"a": 1,}            parse error: Expected another key-value pair at line 1, column 9
02 {'a': 1}             parse error: Invalid numeric literal at line 1, column 5
03 {"a": 1 /* comment */}  parse error: Invalid numeric literal at line 1, column 11
04 {"a": }              parse error: Unmatched '}' at line 1, column 7
05 {"a" 1}              parse error: Expected separator between values at line 1, column 7
06 {"a": 1              parse error: Unfinished JSON term at EOF at line 1, column 7
```

Read the errors as the grammar speaking: each names the **expectation** the document violated. Error 02's is the subtle lesson — single quotes do not produce a "wrong quote" error; the parser, reading a value where `'` cannot start one, reports a numeric-literal failure. Parser errors report where the grammar broke, not what you meant — debugging malformed JSON (or any strict format) means simulating the grammar, not guessing intent.

### Guided lab

+ **jq suite (L24).** Against `api-response.json`, produce with jq alone: the titles of unfinished tasks sorted alphabetically; a reshaped document `{open: [titles…], total: N}`; per-task `{title, has_due}` summaries; and a one-liner that exits non-zero if any task lacks a `title` (validation with `-e` and a boolean filter). Save all four filters in the field guide with their outputs.
  

> ***Guided lab.***
>
> Each filter runs clean on the fixture **and** fails or behaves sanely on a mutated copy you make (delete a title; change count) — the suite tests behaviour, not luck.


+ **The precision experiment, personally (L25).** Reproduce Worked example 23.2's five lines. Then extend: write 9007199254740993 and 9223372036854775807 (int64 max) into a JSON document as numbers; round-trip through jq arithmetic and the pack's Go probe in all three of its configurations. Tabulate survivors in the field guide with the rule you derive.

+ **The repair deck (L26).** For each of the twelve documents: record jq's error, name the fault (trailing comma; single quotes; comment; missing value; missing colon; unclosed; unquoted key; leading zero; NaN literal; raw newline in string; two documents; bad literal — in the deck's own order, which you must discover, not peek), and write the corrected document, verified by `jq .` succeeding **and** by the corrected value matching the apparent intent.

+ **Format conversion losses.** Convert the fixture to YAML (any converter) and to form-encoding by hand; catalogue what each conversion lost or invented (types? the null/absent distinction? order?). One paragraph per format in the field guide.


> ***Guided lab.***
>
> json-field-guide.md contains: the twelve faults named with corrections verified; the precision table with the string-ID rule stated; four working jq filters; the five-scenario format table (next exercise) with one justified choice each.


### Practice exercises

+ **(core)** Five scenarios — choose and justify a format for each: (a) a public REST API consumed by browsers and third parties; (b) a hand-edited deployment configuration with comments; (c) a service-to-service RPC at 40k messages/second internally; (d) a browser form uploading a photo plus a caption; (e) an archived export that auditors must read in ten years. One paragraph total per scenario, trade-offs named.
+ **(core)** A payload arrives as `{"user_id": 9007199254740993}` and a downstream database shows …992. Write the incident explanation (where the change happened — or the three places it **could** have happened) and two independent fixes, one at the producer and one at the consumer.
+ **(core)** Design the JSON for a task resource such that "clear the due date" and "do not change the due date" are distinguishable in a PATCH body. Show both bodies and the field-state vocabulary you rely on.
+ **(stretch)** YAML's implicit typing: produce three YAML scalars that parse to surprising non-string values under YAML 1.1 rules, and state the quoting habit that defuses the class. Why does this matter for CI configuration specifically?
+ **(stretch)** JSON Schema at awareness level: sketch (in JSON) a schema for the fixture's task object — required fields, the id as string with a pattern, `due` as `["string","null"]`. What class of wrongness does it catch that parsing cannot?

### Common errors and pitfalls

- **"It's basically JavaScript objects."** The deck is the rebuttal: comments, trailing commas, single quotes and `NaN` are JavaScript, not JSON. Producers emitting JS-literal text create payloads strict consumers reject — intermittently, because lenient parsers differ.
- **Big integers through floats.** The loss is silent and **changes identity**: two distinct IDs can collide into one double. String IDs are not a style preference; they are the ecosystem's settlement of this fact.
- **Reading absence as null (or vice versa).** `.due` cannot tell them apart; `has` can. Patch semantics, merges and validation all stand on the distinction.
- **Validating by eyeball.** A 400-line payload "looks fine". Parsers are free and instant: `jq .` (or `-e` in scripts) is the only acceptable eyeball.
- **Reaching for YAML as an API format** because it is prettier in config files. Interchange wants the strictest grammar in the room — and YAML 1.1's superset behaviour means your JSON is valid YAML but your YAML is a minefield.

### Session summary

JSON is a small, strict, language-independent grammar: six types, no comments, no trailing commas, one document. Its numbers are doubles in most hands, with an integer cliff at 2^53 that dictates string IDs; its three empty-states (null, absent, empty) carry distinct meanings that tooling can distinguish if you ask the right question (`has`, not value). `jq` turns the format into a pipeline citizen — filter, reshape, validate — and the neighbouring formats each win somewhere specific: YAML for hand-edited config, form/multipart for browsers' native jobs, binary schemas for measured volume. Choose deliberately, default to JSON.


> ***Key points.***
>
> 
> - Strict grammar: double quotes, no comments, no trailing commas, no NaN. Validate with a parser, never an eyeball.
> - Numbers are doubles: integers are exact only to 2^53 − 1. IDs travel as strings.
> - null ≠ absent ≠ empty. Detect with `has` / presence tests, not by reading the value.
> - jq: `.field`, `.[]`, `select`, `map`, `has`, `-r` for pipelines, `-e` for scriptable validation.
> 


### Recommended videos

- **The Ultimate JQ Tutorial: Everything You Need to Know to Parse JSON Like a Pro** — Earthly (≈25 min). https://www.youtube.com/watch?v=m9dhrq9iRHA — Arrays and constructors at 02:20–11:16, then maps and selects at 18:09–22:49 — the two halves of this chapter's jq suite, demonstrated live.

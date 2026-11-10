## Chapter 21 — strings and text processing

**Objectives.** By the end of this session you can: work the `strings`
toolkit fluently (split, trim, join, fields, prefixes, replacement);
explain strings as immutable byte sequences and the rune/byte
distinction that follows; build strings with `strings.Builder` and say
**why** loop concatenation allocates; and parse/format numbers with
`strconv`, including extracting its typed errors.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Strings are bytes that usually hold UTF-8

A Go string is an immutable sequence of bytes. By **convention** — not
enforcement — those bytes are UTF-8 text. Two consequences organise
the whole chapter:

- **Indexing is by byte.** `s[i]` is a byte, `len(s)` is a byte count,
  slicing cuts bytes (and can cut a multi-byte character in half).
- **Ranging is by rune.** `for _, r := range s` decodes UTF-8 into
  runes (`rune` = Unicode code point), with byte positions available
  from the first range variable. When the work is characters, range;
  when the work is bytes (protocol formats, ASCII delimiters), index
  — and know which you are doing. Worked Example 1 slugifies a title
  containing `é` and an em dash: the é is dropped **by policy** (not
  a–z), correctly, one rune at a time — and Exercise 3 shows where
  byte-thinking would shred the text instead.

The workhorse functions, grouped by job: **split and join** (`Split`,
`SplitN`, `Join`, `Fields` — whitespace-aware and allocation-savvy),
**test** (`Contains`, `HasPrefix`, `HasSuffix`, `Count`, `Index`),
**clean** (`TrimSpace` and the `Trim*` family, `ToLower`/`ToUpper`,
`ReplaceAll`), and **cut** (`Cut`, `CutPrefix` — first-occurrence splits
that report whether they found anything, the modern replacement for
index arithmetic). `strings.NewReader` adapts a string to `io.Reader`
(Chapter 19's seam) — the cheapest fake input in testing.

#### Builder: why `+=` in a loop is a real cost

Strings are immutable, so `s += piece` allocates a **new** string and
copies everything accumulated so far — a loop of n pieces costs O(n²)
copies. `strings.Builder` accumulates in a growable byte buffer
(amortised, like a slice's append growth) and materialises the string
once at `String()`. `Grow(n)` pre-sizes when you know the scale. The
"profile-by-eye" skill the lab drills: reason about allocation from
the code's shape (`len`/`cap` prints make it visible) before reaching
for a profiler. Know also when `bytes` is the right representation
instead: mutable byte work, binary formats, heavy in-place editing —
text that is **data being processed** rather than *values being passed
around*.

#### strconv: the supporting act with typed errors

`strconv` parses and formats numbers and booleans: `Atoi`/`Itoa` for
the common int path, `ParseInt`/`ParseFloat`/`ParseBool` with explicit
bases and bit sizes, `FormatInt`/`FormatFloat` for the way out,
`Quote`/`Unquote` for Go-syntax string literals. Its errors are typed:
`*strconv.NumError` carries the function name and the offending input
— extractable with `errors.As`, as Worked Example 2 does. A parse
failure classified by type, with the bad input preserved, beats a
generic "invalid number" every time a user pasted "seven" into a
numeric field.

### Worked example 1 — the slug toolkit (the project's own)

```go
// Chapter 21, Example 1: the link-shortener's slug toolkit — the same
// Slugify the running project's domain package uses.
package main

import (
	"fmt"
	"strings"
)

// Slugify lowercases, joins words with single hyphens, and drops every
// other character. A strings.Builder accumulates the result; the naive
// slug += string(r) version would allocate a fresh string per rune.
func Slugify(title string) string {
	var b strings.Builder
	lastHyphen := true // suppresses a leading hyphen
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		case !lastHyphen:
			b.WriteByte('-')
			lastHyphen = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

func main() {
	for _, title := range []string{
		"Go Documentation",
		"  Spaces  & Symbols!! ",
		"HTTP/2 in Practice — 2026",
		"Café Menu",
	} {
		fmt.Printf("%q -> %q\n", title, Slugify(title))
	}

	// Builder mechanics: capacity grows like a slice's.
	var b strings.Builder
	b.Grow(11)
	b.WriteString("hello")
	b.WriteByte(' ')
	fmt.Fprintf(&b, "%s", "world")
	fmt.Println("built:", b.String(), "| len:", b.Len())
}
```

Output:

```
"Go Documentation" -> "go-documentation"
"  Spaces  & Symbols!! " -> "spaces-symbols"
"HTTP/2 in Practice — 2026" -> "http-2-in-practice-2026"
"Café Menu" -> "caf-menu"
built: hello world | len: 11
```

The `lastHyphen` flag is a one-variable state machine: it collapses
any run of non-slug characters into a single separator and suppresses
the leading one. `"Café Menu"` becomes `caf-menu` — read that as a
**policy visible in code**: this slugifier keeps a–z0–9 only. A product
that wanted transliteration (`café` → `cafe`) would change the policy
in one place; the design point is that the decision is explicit,
tested, and lives in the domain package — the very function the
reference implementation ships. Note also `fmt.Fprintf(&b, ...)`:
a `Builder` is an `io.Writer` (Chapter 19 again), so formatted writes
compose with everything else you know.

### Worked example 2 — one import line, the whole toolkit

```go
// Chapter 21, Example 2: the everyday strings/strconv toolkit applied
// to one import line: "  7 ,  Write the GO103 pack , high ".
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	line := "  7 ,  Write the GO103 pack , high "

	fields := strings.Split(line, ",")
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	fmt.Println("fields:", fields)

	id, err := strconv.Atoi(fields[0])
	fmt.Println("parsed id:", id, "| err:", err)

	_, err = strconv.Atoi("seven")
	fmt.Println("bad id err:", err)
	var numErr *strconv.NumError
	if errors.As(err, &numErr) { // Chapter 8's tool, doing its job
		fmt.Println("NumError detail: func", numErr.Func, "input", strconv.Quote(numErr.Num))
	}

	fmt.Println("shout:", strings.ToUpper(fields[2]))
	fmt.Println("has prefix W:", strings.HasPrefix(fields[1], "W"))
	fmt.Println("words:", strings.Fields("  the  quick\tbrown\nfox "))
	fmt.Println("joined:", strings.Join([]string{"tasks", "2026", "nov"}, "/"))
	fmt.Println("replaced:", strings.ReplaceAll("a-b-c", "-", "_"))
	fmt.Println("formatted:", strconv.FormatInt(255, 16), strconv.FormatFloat(3.5, 'f', 1, 64))
}
```

Output:

```
fields: [7 Write the GO103 pack high]
parsed id: 7 | err: <nil>
bad id err: strconv.Atoi: parsing "seven": invalid syntax
NumError detail: func Atoi input "seven"
shout: HIGH
has prefix W: true
words: [the quick brown fox]
joined: tasks/2026/nov
replaced: a_b_c
formatted: ff 3.5
```

The detail worth slowing down for is `strings.Fields`: it splits on
**any run of whitespace** (spaces, tabs, newlines mixed) and never
returns empty strings — compare `Split(line, " ")`, which preserves
empties and knows nothing of tabs. Half of everyday text bugs are a
`Split`/`Fields` confusion; the other half are forgetting `TrimSpace`
on hand-typed input, as the import line's padding demonstrates.

### Guided lab — slug generator and validator

1. Build the link-shortener module's slug generator and validator with
   `strings` and `Builder`: normalise titles into slugs; reject
   titles that produce an empty or invalid slug with the project's
   `ValidationError` (Chapter 9) so failures flow through the error
   vocabulary.
2. Profile by eye: write the naive concatenation-loop version of the
   builder, print `len`/`cap`-style growth evidence for both, and
   reason in two sentences about which allocates more and why — no
   benchmark harness required.


> ***Guided lab.***
>
> 
>   The slug toolkit is integrated into the link-shortener module;
>   invalid input fails as a `ValidationError` a caller can classify;
>   and the Builder version's allocation story is demonstrated, not
>   asserted.
> 


### Practice exercises

1. **(core)** Add a length cap to a slugifier: truncate to at most N
   characters, cutting on a hyphen boundary where possible so the slug
   never ends mid-word or with a dangling separator.
2. **(core)** Parse `key=value` configuration lines with `strings.Cut` —
   it splits on the **first** `=` only, which is exactly what values
   containing `=` require; report lines without `=` as validation
   failures.
3. **(core)** Reverse a string rune-aware: convert to `[]rune`, reverse,
   convert back. Demonstrate on a string with multi-byte characters,
   and comment on what byte reversal would have produced.
4. **(stretch)** Title-case by hand (`strings.Title` is deprecated):
   split into fields and upper-case each word's first **rune**,
   handling multi-byte first letters correctly.

### Common errors and pitfalls

- **Byte-indexing text.** `s[0]` as "the first character" holds only for
  ASCII. The first time real user text arrives (names, titles), the
  assumption bills you. Range for characters; index for bytes; say
  which in a comment when it is not obvious.
- *`Split` where `Fields` was meant.* Empty strings in the output and
  tabs left unsplit — the import-line family of bugs.
- **Concatenation in a hot loop.** Quadratic copying is invisible in
  small tests and unmistakable in production. Builders (or `Join`)
  are the default shape for accumulation.
- *Treating `Atoi`'s error as decoration.* "seven" happens. Parse
  errors are user-facing events in any importer; classify them
  (`*strconv.NumError`) and report the offending input.


> ***Watch out.***
>
> 
>   Slugs are identifiers in URLs — their policy (character set, casing,
>   separator, length) is a **product** decision with compatibility
>   consequences the day links are shared. Freeze the policy in the
>   domain package, version it like an API (Chapter 17), and never let
>   it drift per-call-site.
> 


### Summary

Strings are immutable bytes, UTF-8 by convention: index by byte,
range by rune. The `strings` workhorses plus `strings.Builder`'s
amortised growth cover nearly all text work, and `strconv` finishes
the job with typed, extractable errors. The slug toolkit — policy as
a small pure function, failures in the project vocabulary — is the
pattern to imitate for every text component you build from here.


> ***Key points.***
>
> 
>   - `len` counts bytes; `range` decodes runes. Know which you need.
>   - `Fields` for whitespace-runs, `Split`/`SplitN` for exact
>     delimiters, `Cut` for first-occurrence splits with a found flag.
>   - Accumulate with `Builder` (or `Join`), never `+=` in a loop.
>   - `*strconv.NumError` via `errors.As`: the bad input, preserved.
> 


### Recommended videos

- **Lexical Scanning in Go — Rob Pike** — Rob Pike (Google Tech Talk,
  2011), ≈51 min.
  https://www.youtube.com/watch?v=HxaD_trXwRE — A lexer built as a chain
  of small state functions over the input: this chapter's string and
  byte handling, organised as a design.

- **The Go Blog / "Strings, bytes, runes and characters in Go"** remains
  the canonical companion reading. One careful pass over it repays the
  whole programme.

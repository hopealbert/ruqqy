## Chapter 6 — Strings, bytes, runes and formatting

**Objectives.** Work with strings as UTF-8 data: bytes versus runes, indexing versus ranging, the everyday `strings` operations; format output precisely with `fmt` verbs. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### A string is bytes

In Go a `string` is an immutable sequence of bytes, conventionally holding UTF-8 text. Everything in this session follows from those two words:

- `len(s)` counts **bytes**, not characters.
- Indexing `s[i]` yields a **byte** (`uint8`), not a character.
- Slicing `s[a:b]` cuts at byte offsets and can split a multi-byte character in half, producing invalid UTF-8.
- Strings are **immutable**: "modifying" a string means building a new one.

Characters beyond ASCII take more than one byte in UTF-8: `é` takes 2, `🌍` takes 4. Code that counts, truncates or centres text must decide whether it means bytes or characters — and for display, it almost always means characters.

#### Runes: the character view

A `rune` is one Unicode code point. `for i, r := range s` decodes the string rune by rune: `i` is the **byte offset** where the rune starts, `r` is the rune. Converting `[]rune(s)` materialises the characters as a slice when you genuinely need random access by character. The `range` form is the default tool; reach for `[]rune` when the algorithm truly indexes characters.

The `strings` package holds the everyday operations — `Contains`, `HasPrefix`, `Split`, `Join`, `Fields`, `TrimSpace`, `ToUpper`, `ReplaceAll`, `Count`, `Index` — all byte-oriented, all fast, none of them allocating more than their result. `Fields` deserves a highlight: it splits on any run of whitespace, which makes it the right tool for tokenising command input later.

For building strings piece by piece, `strings.Builder` accumulates without the quadratic copying of repeated `+` concatenation in a loop.

#### The fmt verbs you will actually use

`Printf` format verbs are checked by `go vet` against the argument types — a mismatch is caught before run time, another Go toolchain kindness. The working set:

- `%v` the value in a default format; `%+v` adds struct field names; `%#v` shows Go-syntax representation.
- `%T` the type. `%q` a quoted string (or a rune as a quoted character). `%s` a string.
- `%d` integers; `%f` floats, with precision `%.2f`; `%t` booleans.
- `%%` a literal percent sign.

Verbs do not round-trip by magic: `%.1f` of 0.75 prints `0.8` (round-half-to-even at the digit), padding uses width numbers (`%10s` right-aligns in 10). `Sprintf` returns the formatted string instead of printing it — the bridge from formatting to data.

### Worked examples

#### Example 6.1 — One string, two truths

```go
// Example 6.1 — a string is bytes; range decodes it into runes.
package main

import "fmt"

func main() {
	s := "héllo 🌍"

	fmt.Println("len (bytes):", len(s))
	fmt.Println("byte indexes and values:")
	for i := 0; i < len(s); i++ {
		fmt.Printf("  s[%d] = %d (0x%02x)\n", i, s[i], s[i])
	}

	fmt.Println("range (byte offset, rune):")
	n := 0
	for i, r := range s {
		fmt.Printf("  offset %d: %q (U+%04X)\n", i, r, r)
		n++
	}
	fmt.Println("runes:", n)
}
```

Output (hex columns, so nothing depends on your terminal rendering the glyphs):

```text
len (bytes): 11
byte indexes and values:
  s[0] = 104 (0x68)
  s[1] = 195 (0xc3)
  s[2] = 169 (0xa9)
  s[3] = 108 (0x6c)
  s[4] = 108 (0x6c)
  s[5] = 111 (0x6f)
  s[6] = 32 (0x20)
  s[7] = 240 (0xf0)
  s[8] = 159 (0x9f)
  s[9] = 140 (0x8c)
  s[10] = 141 (0x8d)
range (byte offset, rune):
  offset 0: 'h' (U+0068)
  offset 1: 'é' (U+00E9)
  offset 3: 'l' (U+006C)
  offset 4: 'l' (U+006C)
  offset 5: 'o' (U+006F)
  offset 6: ' ' (U+0020)
  offset 7: '🌍' (U+1F30D)
runes: 7
```

Eleven bytes, seven characters. The byte offsets in the range output (0, 1, 3, 4, 5, 6, 7) are the giveaway: `é` occupies offsets 1–2, so the next rune starts at 3. Memorise the shape of this example; half of all string bugs are this example misunderstood.

#### Example 6.2 — The working verbs

```go
// Example 6.2 — the fmt verbs you will use daily, with vet watching.
package main

import "fmt"

func main() {
	fmt.Printf("name: %s, id: %d\n", "deploy", 7)
	fmt.Printf("quoted: %q\n", "deploy")
	fmt.Printf("type: %T\n", 3.5)
	fmt.Printf("float: %.2f | %.1f\n", 0.75, 0.75)
	fmt.Printf("bool: %t, percent: 100%%\n", true)

	msg := fmt.Sprintf("[%s] #%d done", "task", 12)
	fmt.Println("Sprintf ->", msg)
}
```

Output:

```text
name: deploy, id: 7
quoted: "deploy"
type: float64
float: 0.75 | 0.8
bool: true, percent: 100%
Sprintf -> [task] #12 done
```

Note `%.1f` printing `0.8` for 0.75: formatting rounds for display; the stored value never changes.

### Guided lab

1. Write a string-dissection utility: given a hard-coded string with accented and non-Latin characters, print bytes, runes, and the `[]rune` length. 

> ***Guided lab.***
>
> Expected: three numbers that differ exactly as Example 6.1 predicts.


2. Take a whitespace-mangled line (`"  add   write   report  "`) and reduce it to clean tokens with `strings.Fields`, then rejoin with single spaces via `strings.Join`. This exact pair is the CLI's input normaliser later.
3. Produce a five-line aligned report with `Printf` widths: `%-12s %3d %s` (left-aligned name, right-aligned count, status). Misalign one verb deliberately and let `go vet` find it — run `go vet ./...` and read its complaint. 

> ***Guided lab.***
>
> Expected: vet names the verb/argument mismatch precisely.


### Practice exercises

- **Exercise 6.1 (core).** Print a string's bytes, runes and `[]rune` length, and — without indexing bytes — its rune count via `utf8.RuneCountInString`; all three rune answers must agree.
- **Exercise 6.2 (core).** Normalise messy whitespace in a command line with `Fields` + `Join`, and print token count.
- **Exercise 6.3 (core).** Build a one-line label `"[deploy] #7"` with `Sprintf`, once using positional verbs, once using explicit argument indexes.
- **Exercise 6.4 (stretch).** Count runes per position class: letters, digits, other — iterating runes and classifying with simple range checks (the `unicode` package gets its full treatment in GO103).

Solutions are in the appendix (Appendix A, Chapter 6).

### Common errors and pitfalls

- *`len` for display width.* Bytes are not characters; a column aligned by `len` misaligns the moment a non-ASCII character appears. Count runes when you mean characters.
- **Truncating by bytes.** `s[:10]` can slice a rune in half and emit invalid UTF-8 that renders as replacement characters downstream. Truncate on rune boundaries.
- *Comparing or indexing by character position with `s[i]`.* `s[i]` is a byte. If you wanted the fifth character, decode.
- *Concatenating in a hot loop with `+`.* Each `+` allocates a new string. For accumulation, `strings.Builder`.
- **Ignoring vet's Printf warnings.** A `%d` fed a string prints `%!d(string=...)` at run time — embarrassing and preventable; vet already told you.

### Session summary

Strings are immutable UTF-8 byte sequences: length and indexing are byte operations, `range` decodes runes, and the `strings` package covers daily manipulation. Formatting is verb-based, precision-controlled and vet-checked.


> ***Key points.***
>
> 
> - `len` = bytes. Range = runes with byte offsets. `[]rune` when you must index characters.
> - Never slice inside a multi-byte rune.
> - `%v %T %q %s %d %.2f %t` is 95% of real formatting; `go vet` checks verb against argument.
> - `Sprintf` formats into a string; `strings.Builder` accumulates without quadratic copying.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 30:43 (printf / formatting output) demos the verb set live.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the primitives chapter at 0:57:05 covers strings among the basic types; compare its byte/rune discussion with Example 6.1.

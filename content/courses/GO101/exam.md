## Final Exam — GO101

Time allowed: 3 hours. Total 100 marks: Theory 40, Practical 60. Course pass requires 70% overall across all assessment components; the exam itself is 30% of the course mark. Closed book. A Go 1.27.3 toolchain and editor are provided for Part B; no network access. Write theory answers in the answer booklet; submit Part B as a module directory.

### Part A — Theory (40 marks)

Answer all questions. Marks reward mechanism-level precision: state what happens **and why**.

**A1. Types and zero values (8 marks).**
(a) Give the zero values of `int`, `float64`, `string`, `bool`, `[]int`, `map[string]int`, `*Task`. (4)
(b) `x := 'a'` — what is `x`'s type as `%T` reports it, and its value? (2)
(c) Why does `const c int8 = 128` fail at compile time while a `uint8` variable holding 255 plus 1 fails never — it wraps? State the rule for constants versus run-time values. (2)

**A2. Constants and conversions (6 marks).**
(a) Write a `Status` enumeration with `iota` whose values are 1, 2, 3 (not 0, 1, 2), and say in one sentence how you displaced the start. (3)
(b) With `price := 9.99`, what does `int(price)` print, and what is the operation called? Why does `int(9.99)` written with the literal not compile? (3)

**A3. Strings (6 marks).**
`s := "héllo 🌍"` — (a) `len(s)`? (2) (b) How many runes? (2) (c) A colleague truncates with `s[:6]` "to keep the first part" — what, if anything, goes wrong? Answer by computing the byte layout, not from a slogan. (2)

**A4. Functions and errors (8 marks).**
(a) State the `(value, error)` convention's three rules. (3)
(b) `defer fmt.Println(x)` executes its print at return, but with which `x`? What changes if a closure is deferred instead? (3)
(c) When is a naked return acceptable in this programme's style, and when not? (2)

**A5. Slices and maps (8 marks).**
(a) A slice descriptor contains what three things? (3)
(b) `base := make([]int, 2, 4)`; `a := append(base, 3)`; `base = append(base, 99)` — what does `a` print, and why? (3)
(c) Name the one map operation that panics on a nil map, and the idiom that distinguishes an absent key from a present zero value. (2)

**A6. Structure (4 marks).**
(a) A mutating method on a value receiver compiles and runs but has no effect on the caller. Explain, in two sentences. (2)
(b) Why must a map store's printing sort its keys? (2)

### Part B — Practical (60 marks)

Build, in a fresh module `exam`, a program `stockctl`: a tiny stock counter with file persistence. Skeleton first; a small correct program outscores an ambitious broken one.

**Specification.**
- Types: `Item{SKU string; Name string; Qty int}` in package `model` (or a defensible equivalent), with a `String()` method printing `<sku> <name> x<qty>`.
- Storage: a store holding items keyed by SKU (choose slice or map; your README line must justify the choice in one sentence). Persist to a file given by `-file` (default `stock.txt`), one item per line: `item\t<sku>\t<qty>\t<name>`. Missing file = empty store. Malformed line = load error naming the file, exit 1.
- Commands (dispatch via a table of function values): `add <sku> <qty> <name...>` (creates or increases stock), `take <sku> <qty>` (decreases; error `taskman-style`: `stockctl: insufficient stock for <sku>` when it would go negative; error when the SKU is unknown), `list` (all items sorted by SKU, one `String()` per line; `(no items)` when empty), `get <sku>` (one item or an error).
- Errors: handlers return errors; `main` prints `stockctl: <err>` to stderr; exit 1 for failures, 2 for malformed invocations (no/unknown command, wrong arity, non-numeric qty).
- Save after successful mutations only.

**Marking scheme.**
- Compiles and builds cleanly; `gofmt -l` empty, `go vet` silent (8).
- Types and `String()` as specified; store initialised safely (no nil-map panic possible) (8).
- `add` correct in both create and increase paths; qty parsing validated (10).
- `take` correct, with both error cases behaving as specified (12).
- `list` sorted by SKU deterministically; `get` correct (8).
- Persistence round-trip exact (add, exit, restart, list identical); malformed-line behaviour as specified (8).
- Dispatch table used; exit codes and stderr discipline as specified (6).

### Marking notes for Part A (assessor copy)

- A1(a): 0, 0, "", false, nil, nil, nil — half a mark each, plus 1 for all seven. (b) `int32`, 97. (c) Constants are arbitrary-precision compile-time values, range-checked against the declared type; run-time integer overflow is defined wrap-around.
- A2(a): `_ = iota` discarded first line (or `iota + 1` expression). (b) 9; truncation toward zero. The literal form is rejected because a constant conversion discarding a fraction silently is a compile error by design.
- A3: (a) 11. (b) 7. (c) Byte layout: h = byte 0; é = bytes 1–2; l, l, o = bytes 3, 4, 5; space = byte 6; 🌍 = bytes 7–10. So `s[:6]` is exactly `héllo` and **valid** — nothing breaks in this instance. Full marks require that computation and the correct conclusion: byte-slicing is safe only when the cut lands on a rune boundary, which the colleague did not check (a cut at byte 2 would split é and emit invalid UTF-8). Answers that merely recite "slicing splits runes" without computing earn at most 1.
- A4(a): result first/error last; zero value beside non-nil error; check immediately and return early. (b) The value at the defer statement; a deferred closure reads the variable's final value. (c) Named results in short functions as documentation; explicit returns in long ones.
- A5(a): pointer to backing array, length, capacity. (b) `[1 2 99]` — the in-capacity append wrote into the shared array slot that `a` sees as its third element. (c) Writing (assignment); the comma-ok idiom.
- A6(a): The receiver is a copy; mutations die with the copy when the method returns. (b) Map iteration order is deliberately random, so unsorted printing is non-deterministic for users and tests.

### After the exam

Compare your Part B against the project rubric's dimensions (Session 23's checklist) rather than against any single reference text: shape, boundaries, determinism and gates are what carry into GO102, where this program's descendants gain version control, a real workflow, and — in GO103 — the error design and interfaces this course deliberately postponed.

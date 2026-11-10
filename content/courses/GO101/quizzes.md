## Checkpoint Quizzes

Four quizzes, one per week, each worth 3.75% of the course mark (15% in total). Take each at the end of its week, closed-book, in about 20 minutes, then mark yourself against the answers that follow it — the explanations are part of the learning, and each answer names the session to revisit if you missed the question.

### Quiz 1 — Week 1: Machine and Types (Sessions 1–6)

1. What does `go mod tidy` do, and when do you run it?
2. A file declares `pendingCount` and another package tries to call it. What happens, and what is the rule?
3. State the zero values of `int`, `string`, `bool` and a pointer type.
4. Why is `0.1 + 0.2 == 0.3` true as a constant expression but false with `float64` variables?
5. `s := "héllo"` — what is `len(s)`, and how many runes does `s` contain?
6. Which `fmt` verb prints a value's type, and which prints a string quoted?

#### Quiz 1 — Answers

1. `go mod tidy` reconciles `go.mod` (and `go.sum`) with the imports your code actually has — adding missing requirements, removing unused ones. Run it whenever imports or dependencies change (Session 3).
2. It fails to compile: lowercase names are **unexported**, visible only inside their own package. Exporting is capitalising the first letter — and adding a doc comment (Session 2).
3. `0`, `""`, `false`, `nil` (Session 4).
4. Untyped constants are computed at arbitrary precision by the compiler, so the constant sum is exactly 0.3. Variables are binary `float64` values: 0.1 and 0.2 are approximations whose sum is 0.30000000000000004 (Sessions 4–5).
5. `len` is 6 **bytes** (é takes two in UTF-8); the string has 5 runes (Session 6).
6. `%T` prints the type; `%q` prints a quoted string (Session 6).

### Quiz 2 — Week 2: Flow and Collections (Sessions 7–12)

1. What are the three forms of `for` in Go?
2. In `switch`, what happens after a case matches — does execution fall through?
3. A function returns `(int, error)`. What must the returned `int` be when the error is non-nil, by convention?
4. `defer fmt.Println(x)` runs when the function returns. If `x` changes after the defer statement, which value prints, and why?
5. `xs := make([]int, 2, 4)`; `ys := append(xs, 9)`. What are len/cap of `ys`, and can a write through `ys` be seen through a longer view of `xs`'s array?
6. `var m map[string]int` — which of these are safe: reading `m["x"]`, ranging `m`, writing `m["x"] = 1`?

#### Quiz 2 — Answers

1. Counter form (`for i := 0; ...`), condition form (`for cond`), and range form (`for i, v := range xs`, including range over an integer) (Session 7).
2. No. Each case ends when it ends; `fallthrough` must be written explicitly and is rare (Session 7).
3. The type's zero value. Callers trust "error non-nil means the other values are meaningless" (Session 8).
4. The value at the moment the defer **statement** executed — deferred arguments are evaluated immediately; only the call is postponed (Session 9).
5. `ys`: len 3, cap 4. The append used spare capacity, so it wrote into the shared backing array: yes, visible through any view covering index 2 (Sessions 10–11).
6. Reading and ranging are safe (zero value, zero iterations). Writing **panics**: `assignment to entry in nil map`. Initialise with `make` first (Session 12).

### Quiz 3 — Week 3: Structure and System (Sessions 13–18)

1. When is a struct comparable with `==`?
2. A method `func (c Counter) Inc() { c.N++ }` compiles but never changes the caller's counter. Why, and what is the fix?
3. In a find function over `[]Task`, why return `&tasks[i]` rather than the address of the range variable?
4. A function returns `&local`. Is that safe in Go, and what does the compiler do about the local's storage?
5. A map-backed store prints its contents in random order each run. Give the standard fix.
6. What does `os.IsNotExist(err)` let a loader distinguish, and why does the distinction matter?

#### Quiz 3 — Answers

1. When every field is itself comparable; a slice, map or function field anywhere inside destroys comparability (Session 13).
2. The receiver is a value: the method mutates a copy that dies on return. Fix: pointer receiver `func (c *Counter) Inc()` (Session 14).
3. The range variable is a per-iteration copy; its address points at the copy, and mutations through it are lost. Indexing addresses the element itself (Sessions 10, 15).
4. Yes — safe and idiomatic. Escape analysis moves the local to the heap ("moved to heap"), so it outlives the frame; there is no dangling pointer (Session 16).
5. Collect the keys, sort them, and iterate the sorted keys (or iterate a known ordered key list). Never range a map into output (Sessions 12, 17).
6. "No file yet" (a normal first run → start with an empty store) from real failures like permissions, which must be reported rather than silently treated as emptiness — otherwise the next save overwrites good data (Session 18).

### Quiz 4 — Week 4: Project and Profession (Sessions 19–24)

1. In the project layout, which packages may `model` import?
2. IDs must never be reused after a deletion. What allocates them, and what must happen to it when data is loaded?
3. Why does `resolve` save the data file when `list` does not?
4. A panic trace shows your function three frames down. Which frame do you read first for the failure location, and what does the panic's first line give you?
5. Name the five quality gates in order.
6. Shortening the same URL twice returns what, and the first five minted codes are what?

#### Quiz 4 — Answers

1. None. `model` is the vocabulary; `store` and `shorten` import it, `main` imports all three, and no arrow points back (Session 19).
2. A monotonic counter in the store/shortener (`next++` per Add). On load it must be restored ahead of the largest loaded ID/code — for links, `DecodeLink` raises it past every decoded code (Sessions 20–21).
3. `resolve` mutates: it increments the link's visit counter, so its result must persist. `list` is a pure read and never writes the file (Session 20).
4. The topmost frame **in your code** gives file and line of the failure; the panic's first line gives the reason (for example `index out of range [5] with length 3`) (Session 22).
5. `gofmt -l` (silence), `go vet ./...` (silence), build plus acceptance run, `go doc` documentation pass, README present and literally followable (Session 23).
6. The same code (deduplication). The first five codes are `1`, `2`, `3`, `4`, `5` — the counter in base 62 (Session 21).

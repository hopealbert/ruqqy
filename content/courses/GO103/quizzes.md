## Checkpoint Quizzes

Four quizzes, one per week, sat in Sessions 6, 12, 18, and 24. Each
draws only on its own week's material. Answer honestly under timed,
closed-notes conditions; the answers and explanations follow each quiz
and are for checking afterwards. Together the quizzes carry 15% of the
course grade.

### Checkpoint Quiz 1 — Interfaces and composition (Sessions 1–6)

**Q1.** A function `save(s Store)` is called with a value of type
`MemoryStore`, whose `Save` method has a pointer receiver. The call
fails to compile. State the rule that explains the failure.

**Q2.** What does an interface value hold, and what makes it `== nil`?

**Q3.** `type Task struct { Base }` and both `Task` and `Base` define
`Label() string`. For a `Task` value `t`, what does `t.Label()` call,
what does `t.Base.Label()` call, and does `Base` ever "see" `Task`'s
version? Explain in two sentences.

**Q4.** A colleague proposes declaring an interface in the storage
package, listing every method the storage type has, so "all consumers
can use it". Name two distinct problems with this proposal.

**Q5.** In `v, ok := x.(Task)`, what is `v` when the assertion fails, and
why is this form preferred over `v := x.(Task)` at input boundaries?

**Q6 (code reading).** 

```go
type Boom struct{ Msg string }
func (e *Boom) Error() string { return e.Msg }
func fail() *Boom { return nil }
var err error = fail()
fmt.Println(err == nil)
```

What prints, and why?

**Q7.** State the convention for constructor return types and parameter
types ("accept …, return …") and one reason for each half.

**Q8.** A struct embeds two types that both promote a method `String()`.
What happens when the outer type's value has `String()` called on it,
and what are the two honest resolutions?

#### Quiz 1 — answers and explanations

**A1.** Interface satisfaction is checked against the *method set of the
value passed*. A plain `MemoryStore` value's method set excludes
pointer-receiver methods, so it does not satisfy `Store`; passing
`&MemoryStore{}` (whose method set includes both) compiles. (Ch. 5.)

**A2.** A pair: a dynamic type and a dynamic value. It equals `nil` only
when **both** are unset — a typed nil pointer sets the type half and is
therefore not nil. (Ch. 2.)

**A3.** `t.Label()` calls `Task`'s (shadowing at shallower depth);
`t.Base.Label()` calls `Base`'s. No: `Base`'s methods always run with
a `Base` receiver and know nothing of the container — shadowing is not
overriding. (Ch. 3.)

**A4.** Any two of: (i) wrong home — interfaces are declared by
consumers, who each need a **subset**; (ii) fatness — listing every
method forces stubs on implementers and fakes; (iii) coupling — the
"contract" changes whenever the implementation does, so it abstracts
nothing. (Ch. 1, 6.)

**A5.** `v` is `Task`'s zero value and `ok` is false. The single-value
form panics on a wrong dynamic type; at boundaries the value's type is
not under your control, so the non-panicking form is the correct one.
(Ch. 4.)

**A6.** `false`. `fail()` returns a nil `*Boom`; assigning it to `error`
sets the interface's type word, so the pair is non-empty. The fix is
declaring `fail` to return `error`. (Ch. 2.)

**A7.** Accept interfaces, return concrete types (structs). Accepting
interfaces frees callers to pass anything satisfying the need,
including fakes; returning concrete types preserves the full API for
callers and avoids hiding types behind assertions. (Ch. 1.)

**A8.** The selector is ambiguous and the program does not compile. The
resolutions: define an explicit method on the outer type stating the
policy (delegate or combine), or select through the embedded field
names (`t.Audit.Describe()`). The compiler never ranks them for you.
(Ch. 3.)

### Checkpoint Quiz 2 — Error handling (Sessions 7–12)

**Q1.** A function logs an error and then returns it to its caller, who
logs it again. Name the rule broken and the correct division of labour.

**Q2.** `fmt.Errorf("load: %v", err)` and `fmt.Errorf("load: %w", err)`
print identically. State two ways the resulting values differ.

**Q3.** Why is `err == ErrNotFound` the wrong test once wrapping exists,
and what replaces it?

**Q4.** A validation function must report three independent field
problems as one error value, classifiable per problem. Name the
mechanism and say what `errors.Is` does with the result.

**Q5.** Where does `recover` belong, and where must it never be used as
a mechanism?

**Q6 (code reading).** A caller receives an error whose printed message
is `import tasks: input too large (limit 100 bytes)`. The import
function wrapped a package sentinel `ErrTooLarge` with `fmt.Errorf(
"...: %w ...")`. Give the expression the caller uses to detect this
condition, and say why inspecting the message text would be the wrong
tool.

**Q7.** A library wraps and returns the raw error of an internal storage
engine it may later replace. What contract problem has it created, and
what should happen at its boundary instead?

**Q8.** In an `io.Reader` loop, the final call returns `n = 5,
err = io.EOF`. What must the loop do, in what order, and why?

#### Quiz 2 — answers and explanations

**A1.** Handle-once. Handling means deciding/recovering/reporting at one
level; returning means **not** handling. Log **or** return — the level that
can decide does the reporting. (Ch. 10.)

**A2.** The `%w` value contains the original error, reachable via
`Unwrap` — so `errors.Is`/`errors.As` can find it; the `%v` value is
text only: its chain is severed and classification fails. (Ch. 8.)

**A3.** `==` compares the outermost value only, which after wrapping is
the wrapper, not the sentinel. `errors.Is(err, ErrNotFound)` walks the
chain comparing at every node (honouring `Is` methods). (Ch. 8, 9.)

**A4.** `errors.Join`. `Is` searches **every** member's chain (the joined
error unwraps to a slice), so each problem's sentinel still matches.
(Ch. 9.)

**A5.** At process/API boundaries, converting a bug's blast radius into
an error or controlled shutdown. Never inside ordinary logic as
control flow — input and expected failures are error values. (Ch. 10.)

**A6.** `errors.Is(err, ErrTooLarge)` (with the importing package's
sentinel). Message text is wording: it changes when messages improve,
differs across platforms, and carries no identity; classification is
by value identity, not by reading. (Ch. 8, 9, 12.)

**A7.** It has published the engine's error as part of its own contract:
callers will classify on it, so replacing the engine becomes a
breaking change. At the boundary, translate — fold recognised internal
causes into the library's own documented sentinels/types. (Ch. 10.)

**A8.** Process the 5 bytes **first**, then treat `io.EOF` as normal
termination. The `Reader` contract allows data and EOF in one call;
checking the error first loses the final chunk. (Ch. 11.)

### Checkpoint Quiz 3 — Generics and packages (Sessions 13–18)

**Q1.** `func Min[T cmp.Ordered](xs []T) T` — why is `cmp.Ordered` the
right constraint here rather than a numeric union like `~int |
~float64`?

**Q2.** A constraint is written `interface{ int | float64 }` and a call
with `type Score int` is rejected with "(possibly missing ~ …)".
Explain what `~` changes about the admitted set.

**Q3.** True or false, with a reason: a method on `Stack[T]` may
introduce its own type parameter `U` to implement a mapping operation.

**Q4.** A colleague proposes `Repository[T any, ID comparable]` for a
codebase containing exactly one entity type, with a second "planned".
Give the framework verdict and the question that decides it.

**Q5.** `store.TaskStore` and `slug.SlugService` share a naming smell.
Name it, and give the corrected forms.

**Q6 (code reading).** Packages `a` and `b` import each other. The build
fails. State what this almost always means and the three repairs, in
the order to try them.

**Q7.** What does placing a package under `internal/` change, and who
enforces it?

**Q8.** When is `slices.Contains` preferable to a hand-written generic
`Contains` of your own — which is to say, usually, when?

#### Quiz 3 — answers and explanations

**A1.** `Min` uses only ordering; `cmp.Ordered` promises exactly that
and admits strings and all ordered types, while a numeric union would
demand arithmetic shape the body never uses and exclude legitimate
types. Narrowest sufficient contract. (Ch. 14.)

**A2.** A bare `int` in a type set admits only `int` itself. `~int`
admits `int` *and every defined type whose underlying type is `int`*
— `Score`, `Money`, and the rest of a domain's numeric types. (Ch. 14.)

**A3.** False. Methods may use only the type's declared parameters; new
parameters in a method are illegal (method sets must stay closed and
satisfaction decidable). The workaround is a package-level function
taking the `Stack[T]` as an argument. (Ch. 15.)

**A4.** Reject for now: concrete code. Q3 of the framework — one type
today, none actually scheduled; generalise later from two real cases
if the second arrives sharing the exact algorithm. (Ch. 16.)

**A5.** Stutter — the exported name repeats the package name without
adding meaning. Corrected: `store.Store`, `slug.Slugify` (or
`slug.Make`): package supplies the context, name supplies the
difference. (Ch. 17.)

**A6.** A type or interface is in the wrong package (or one package is
doing two jobs). Repairs: (1) move the shared symbol down to the lower
layer; (2) move/declare the interface so the dependency inverts;
(3) merge the packages. (Ch. 18.)

**A7.** Only code in the tree rooted at `internal/`'s parent may import
the package. The compiler enforces it — the refusal is a build error,
not a convention. (Ch. 17.)

**A8.** Essentially always, in production code: the standard package is
maintained, edge-case-tested, and idiomatic on sight. Hand-written
versions remain learning artefacts unless a behaviour genuinely
differs. (Ch. 15.)

### Checkpoint Quiz 4 — Standard library tour (Sessions 19–23)

**Q1.** A function needs to add byte-counting to an export without
changing the exporter. Name the adapter and the seam that makes it
possible.

**Q2.** A `bufio.Scanner` loop ends "successfully" but the import is
missing its last, very long line. Give the two facts that explain the
failure.

**Q3.** What does the temp-then-rename save idiom guarantee that a direct
write does not, and what placement rule does the temp file obey?

**Q4.** `t.Format("YYYY-MM-DD")` compiles and runs. What does it print
for any date, and why?

**Q5.** An optional JSON field must distinguish "absent" from
"explicitly 0". State the field-type change and the decode discipline
that keeps the distinction honest.

**Q6 (code reading).**

```go
dec := json.NewDecoder(f)
var tasks []Task
err := dec.Decode(&tasks)
```

The store's file format is owned by this program. Name the decoder
setting that should be enabled and the failure it converts from silent
to loud.

**Q7.** Why is `io.ReadAll` acceptable on a config file but not on an
import endpoint's body, and what two-line pattern fixes the second
case?

**Q8.** A task is due today; at 09:00 the program calls it overdue
because its stored due timestamp is midnight. Name the normalisation
that fixes the **policy**, in one sentence.

#### Quiz 4 — answers and explanations

**A1.** `io.TeeReader` wrapped around the source, with a counting
`io.Writer` as the side channel; the seam is `io.Reader`/`io.Writer`
— instrumentation composes around the exporter, which stays unchanged.
(Ch. 19.)

**A2.** Scanner's default token limit (64 KiB) ended scanning with
`bufio.ErrTooLong`, and the code never checked `Scanner.Err()` after
the loop — so "stopped because too long" looked exactly like "ended
cleanly". Raise the ceiling with `Buffer` and always check `Err()`.
(Ch. 20.)

**A3.** Atomicity: readers see the old complete file or the new complete
one, never a torn write; a crash leaves the old file (and an orphan
temp). The temp file must live in the **same directory** (same
filesystem) as the target, or rename stops being atomic. (Ch. 20.)

**A4.** It prints the literal text `YYYY-MM-DD` for every date: none of
those letters are reference-time elements, so `Format` substitutes
nothing and reports no error. Layouts are built from `Mon Jan 2
15:04:05 2006`, e.g. `2006-01-02`. (Ch. 22.)

**A5.** Make the field a pointer (`*int`): nil = absent, non-nil = present
(even at 0). Discipline: a **fresh decode target per decode** — a reused
struct keeps the previous decode's pointer and fakes presence. (Ch. 23.)

**A6.** `dec.DisallowUnknownFields()`. Without it, a typo'd or drifted
key is silently ignored and the data it carried vanishes; with it, the
field is rejected by name at decode time. (Ch. 23.)

**A7.** Acceptability is about **boundedness**: a config file's size is
the operator's own; a request/import body is someone else's to
inflate. Fix: read through `io.LimitReader(r, limit+1)` and treat the
extra byte as proof of overflow (a wrapped sentinel). (Ch. 19.)

**A8.** Normalise both dates to start-of-day before comparing — overdue
is a calendar-day question, not a timestamp question. (Ch. 22.)

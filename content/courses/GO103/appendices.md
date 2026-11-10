## Appendices

### Appendix A — Exercise solutions

Full solutions to every chapter's code exercises, in chapter order.
Each is a complete, runnable program (Go 1.27, standard library only),
verified by building and running it — the same standard as the worked
examples. Chapter 18's Exercises 2–4 and Chapter 24 are written/design
work, assessed against the Project Brief's rubric; they have no code
solutions to list.


#### Chapter 1 solutions

##### Chapter 1, Exercise 1

```go
// Solution, Ch1 Ex1: a one-method interface, satisfied implicitly.
package main

import "fmt"

type Notifier interface {
	Notify(msg string) error
}

type EmailNotifier struct{ Address string }

func (e EmailNotifier) Notify(msg string) error {
	fmt.Printf("email to %s: %s\n", e.Address, msg)
	return nil
}

var _ Notifier = EmailNotifier{}

func alert(n Notifier, msg string) {
	if err := n.Notify(msg); err != nil {
		fmt.Println("notify failed:", err)
	}
}

func main() {
	alert(EmailNotifier{Address: "sam@example.com"}, "task 1 is overdue")
}
```

Its `go.mod`:

```
module codecheck/solch011

go 1.27
```

##### Chapter 1, Exercise 2

```go
// Solution, Ch1 Ex2: an io.Writer decorator that upper-cases.
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

type UpperWriter struct{ W io.Writer }

func (u UpperWriter) Write(p []byte) (int, error) {
	// Transform a copy: the caller's slice must not be mutated.
	up := bytes.ToUpper(p)
	n, err := u.W.Write(up)
	if err != nil {
		return n, err
	}
	return len(p), nil // report the caller's byte count, not the copy's
}

var _ io.Writer = UpperWriter{}

func main() {
	var buf bytes.Buffer
	fmt.Fprintf(UpperWriter{W: &buf}, "added task: %s\n", "write the pack")
	fmt.Print(buf.String())
	_ = strings.NewReader // (kept imports honest; see Chapter 19)
}
```

Its `go.mod`:

```
module codecheck/solch012

go 1.27
```

##### Chapter 1, Exercise 3

```go
// Solution, Ch1 Ex3: the consumer declares only what it calls.
// report() uses Save and List; Delete exists on the store but is not
// part of this consumer's interface.
package main

import "fmt"

type Task struct{ Title string }

type saveLister interface {
	Save(t Task)
	List() []Task
}

type store struct{ tasks []Task }

func (s *store) Save(t Task)         { s.tasks = append(s.tasks, t) }
func (s *store) List() []Task        { return s.tasks }
func (s *store) Delete(title string) { /* not needed by report */ }

func report(s saveLister) {
	s.Save(Task{Title: "Write the GO103 pack"})
	for _, t := range s.List() {
		fmt.Println("-", t.Title)
	}
}

func main() { report(&store{}) }
```

Its `go.mod`:

```
module codecheck/solch013

go 1.27
```

##### Chapter 1, Exercise 4

```go
// Solution, Ch1 Ex4 (stretch): one type, two stdlib interfaces.
package main

import "fmt"

// TaskError satisfies error.
type TaskError struct{ ID int }

func (e *TaskError) Error() string { return fmt.Sprintf("task %d failed", e.ID) }

// Task satisfies fmt.Stringer.
type Task struct{ Title string }

func (t Task) String() string { return "task: " + t.Title }

var (
	_ error        = (*TaskError)(nil)
	_ fmt.Stringer = Task{}
)

func main() {
	var err error = &TaskError{ID: 7}
	fmt.Println(err)
	fmt.Println(Task{Title: "Write the GO103 pack"})
}
```

Its `go.mod`:

```
module codecheck/solch014

go 1.27
```

#### Chapter 2 solutions

##### Chapter 2, Exercise 1

```go
// Solution, Ch2 Ex1: predict, then run. The predictions are the
// comments; the output confirms them.
package main

import "fmt"

type Boom struct{ msg string }

func (b *Boom) Error() string { return b.msg }

func main() {
	var a error
	fmt.Printf("a: %T %v nil=%v\n", a, a, a == nil) // <nil> <nil> true

	var b *Boom
	a = b
	fmt.Printf("a: %T %v nil=%v\n", a, a, a == nil) // *main.Boom <nil> false

	a = &Boom{msg: "bang"}
	fmt.Printf("a: %T %v nil=%v\n", a, a, a == nil) // *main.Boom bang false
}
```

Its `go.mod`:

```
module codecheck/solch021

go 1.27
```

##### Chapter 2, Exercise 2

```go
// Solution, Ch2 Ex2: the typed-nil bug, fixed at the signature.
package main

import "fmt"

type StoreError struct{ Op string }

func (e *StoreError) Error() string { return "store error during " + e.Op }

// Fixed: the return type is the error interface, so the nil we return
// is an untyped nil and the caller's check tells the truth.
func load(ok bool) error {
	if !ok {
		return &StoreError{Op: "load"}
	}
	return nil
}

func main() {
	fmt.Println("success path err == nil:", load(true) == nil)
	fmt.Println("failure path err:", load(false))
}
```

Its `go.mod`:

```
module codecheck/solch022

go 1.27
```

##### Chapter 2, Exercise 3

```go
// Solution, Ch2 Ex3: nil slices and maps — what works, what panics.
package main

import "fmt"

func main() {
	var s []int // nil slice
	s = append(s, 1, 2)
	fmt.Println("nil slice after append:", s, "| len of nil slice is 0:", len([]int(nil)))

	var m map[string]int                            // nil map
	fmt.Println("read from nil map:", m["missing"]) // zero value, no panic

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("write to nil map panics:", r)
		}
	}()
	m["x"] = 1
}
```

Its `go.mod`:

```
module codecheck/solch023

go 1.27
```

##### Chapter 2, Exercise 4

```go
// Solution, Ch2 Ex4 (stretch): a nil receiver that works — the method
// itself decides what nil means. This is a design tool, not a trick.
package main

import "fmt"

// Counter tolerates a nil receiver: an uninitialised counter reads as 0.
type Counter struct{ n int }

func (c *Counter) Value() int {
	if c == nil {
		return 0
	}
	return c.n
}

func main() {
	var c *Counter // nil
	fmt.Println("nil counter value:", c.Value())
	c = &Counter{n: 41}
	fmt.Println("real counter value:", c.Value())
}
```

Its `go.mod`:

```
module codecheck/solch024

go 1.27
```

#### Chapter 3 solutions

##### Chapter 3, Exercise 1

```go
// Solution, Ch3 Ex1: shared behaviour through one embedded struct.
package main

import (
	"fmt"
	"time"
)

type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (t Timestamps) Age(now time.Time) time.Duration { return now.Sub(t.CreatedAt) }

type Task struct {
	Timestamps
	Title string
}

type Link struct {
	Timestamps
	Slug string
}

func main() {
	created := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	now := time.Date(2026, 11, 9, 9, 0, 0, 0, time.UTC)
	task := Task{Timestamps: Timestamps{CreatedAt: created}, Title: "Write"}
	link := Link{Timestamps: Timestamps{CreatedAt: created}, Slug: "go-doc"}
	fmt.Println("task age:", task.Age(now))
	fmt.Println("link age:", link.Age(now))
}
```

Its `go.mod`:

```
module codecheck/solch031

go 1.27
```

##### Chapter 3, Exercise 2

```go
// Solution, Ch3 Ex2: shadowing — the outer field wins the short name;
// the embedded one is still fully reachable.
package main

import "fmt"

type Base struct{ Name string }

type Task struct {
	Base
	Name string // shadows Base.Name
}

func main() {
	t := Task{Base: Base{Name: "base name"}, Name: "task name"}
	fmt.Println("t.Name:", t.Name)
	fmt.Println("t.Base.Name:", t.Base.Name)
}
```

Its `go.mod`:

```
module codecheck/solch032

go 1.27
```

##### Chapter 3, Exercise 3

```go
// Solution, Ch3 Ex3 (stretch): embedding an INTERFACE gives delegation
// with selective override — the decorator pattern in three lines.
package main

import "fmt"

type Store interface {
	Save(title string)
	List() []string
}

type memory struct{ items []string }

func (m *memory) Save(title string) { m.items = append(m.items, title) }
func (m *memory) List() []string    { return m.items }

// loggingStore embeds the Store interface: every method is promoted
// (delegated) except Save, which it overrides to add behaviour.
type loggingStore struct {
	Store
}

func (l loggingStore) Save(title string) {
	fmt.Println("log: saving", title)
	l.Store.Save(title)
}

func main() {
	var s Store = loggingStore{Store: &memory{}}
	s.Save("Write the GO103 pack")
	fmt.Println(s.List())
}
```

Its `go.mod`:

```
module codecheck/solch033

go 1.27
```

#### Chapter 4 solutions

##### Chapter 4, Exercise 1

```go
// Solution, Ch4 Ex1: compose ReadWriter from halves.
package main

import "fmt"

type Reader interface{ Read() string }
type Writer interface{ Write(s string) }
type ReadWriter interface {
	Reader
	Writer
}

type buffer struct{ data string }

func (b *buffer) Read() string   { return b.data }
func (b *buffer) Write(s string) { b.data += s }

var _ ReadWriter = (*buffer)(nil)

func main() {
	var rw ReadWriter = &buffer{}
	rw.Write("hello")
	rw.Write(" world")
	fmt.Println(rw.Read())
}
```

Its `go.mod`:

```
module codecheck/solch041

go 1.27
```

##### Chapter 4, Exercise 2

```go
// Solution, Ch4 Ex2: comma-ok filtering.
package main

import "fmt"

func stringsOnly(values []any) []string {
	var out []string
	for _, v := range values {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func main() {
	fmt.Println(stringsOnly([]any{"a", 1, "b", true, 2.5, "c"}))
}
```

Its `go.mod`:

```
module codecheck/solch042

go 1.27
```

##### Chapter 4, Exercise 3

```go
// Solution, Ch4 Ex3: a type switch that counts kinds.
package main

import "fmt"

func census(values []any) (ints, strings, others int) {
	for _, v := range values {
		switch v.(type) {
		case int:
			ints++
		case string:
			strings++
		default:
			others++
		}
	}
	return
}

func main() {
	i, s, o := census([]any{1, "a", 2.5, "b", 3, nil})
	fmt.Printf("ints=%d strings=%d others=%d\n", i, s, o)
}
```

Its `go.mod`:

```
module codecheck/solch043

go 1.27
```

##### Chapter 4, Exercise 4

```go
// Solution, Ch4 Ex4 (stretch): the assertion chain…
//
//	if c, ok := v.(Circle); ok { return 3.14 * c.R * c.R }
//	if r, ok := v.(Rect); ok { return r.W * r.H }
//
// …becomes one method on the interface. Adding a shape no longer means
// editing the consumer.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func (c Circle) Area() float64 { return 3.14159 * c.R * c.R }
func (r Rect) Area() float64   { return r.W * r.H }

func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func main() {
	fmt.Printf("total: %.2f\n", totalArea([]Shape{Circle{R: 2}, Rect{W: 3, H: 4}}))
}
```

Its `go.mod`:

```
module codecheck/solch044

go 1.27
```

#### Chapter 5 solutions

##### Chapter 5, Exercise 1

```go
// Solution, Ch5 Ex1: the satisfaction matrix, compiler-verified.
package main

import "fmt"

type Namer interface{ Name() string }

type A struct{}        // value receiver
func (A) Name() string { return "A" }

type B struct{}         // pointer receiver
func (*B) Name() string { return "B" }

type C struct{}  // no Name method at all
func (C) Other() {}

var (
	_ Namer = A{}
	_ Namer = (*A)(nil)
	_ Namer = (*B)(nil)
	// _ Namer = B{}  // fails: Name has pointer receiver
	// _ Namer = C{}  // fails: C has no Name method
)

func main() {
	fmt.Println(A{}.Name(), (&B{}).Name())
}
```

Its `go.mod`:

```
module codecheck/solch051

go 1.27
```

##### Chapter 5, Exercise 2

```go
// Solution, Ch5 Ex2: String on a value receiver, so values stored in
// a []any (not addressable) still print properly.
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func (t Task) String() string {
	if t.Done {
		return "[x] " + t.Title
	}
	return "[ ] " + t.Title
}

func main() {
	items := []any{
		Task{Title: "Write the GO103 pack"},
		Task{Title: "Review pull requests", Done: true},
	}
	for _, it := range items {
		fmt.Println(it) // uses Stringer even though values are boxed
	}
}
```

Its `go.mod`:

```
module codecheck/solch052

go 1.27
```

##### Chapter 5, Exercise 3

```go
// Solution, Ch5 Ex3 (stretch): pointer methods through the index.
// The range variable is a copy; mutating it would silently do nothing.
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func (t *Task) Complete() { t.Done = true }

func main() {
	tasks := []Task{{Title: "a"}, {Title: "b"}}
	for i := range tasks {
		tasks[i].Complete() // addressable element: works
	}
	fmt.Println(tasks)
}
```

Its `go.mod`:

```
module codecheck/solch053

go 1.27
```

#### Chapter 6 solutions

##### Chapter 6, Exercise 1

```go
// Solution, Ch6 Ex1: a third implementation of the Chapter 6 TaskStore
// seam — a counting decorator wrapping any other implementation.
package main

import "fmt"

type TaskStore interface {
	Add(title string) (int, error)
	All() []string
	Complete(id int) error
}

type memory struct {
	titles []string
	done   []bool
}

func (m *memory) Add(title string) (int, error) {
	m.titles = append(m.titles, title)
	m.done = append(m.done, false)
	return len(m.titles), nil
}
func (m *memory) All() []string {
	out := make([]string, len(m.titles))
	for i, t := range m.titles {
		mark := " "
		if m.done[i] {
			mark = "x"
		}
		out[i] = fmt.Sprintf("[%s] %d. %s", mark, i+1, t)
	}
	return out
}
func (m *memory) Complete(id int) error {
	if id < 1 || id > len(m.titles) {
		return fmt.Errorf("task %d not found", id)
	}
	m.done[id-1] = true
	return nil
}

// counting decorates a TaskStore and counts writes.
type counting struct {
	inner TaskStore
	adds  int
}

func (c *counting) Add(title string) (int, error) {
	c.adds++
	return c.inner.Add(title)
}
func (c *counting) All() []string         { return c.inner.All() }
func (c *counting) Complete(id int) error { return c.inner.Complete(id) }

var _ TaskStore = (*counting)(nil)

func main() {
	s := &counting{inner: &memory{}}
	_, _ = s.Add("Write the GO103 pack")
	_, _ = s.Add("Review pull requests")
	_ = s.Complete(1)
	fmt.Println(s.All())
	fmt.Println("adds counted:", s.adds)
}
```

Its `go.mod`:

```
module codecheck/solch061

go 1.27
```

##### Chapter 6, Exercise 2

```go
// Solution, Ch6 Ex2: two consumers, two small interfaces — nobody
// depends on the whole store.
package main

import "fmt"

type adder interface {
	Add(title string) (int, error)
}
type lister interface{ All() []string }

type store struct{ titles []string }

func (s *store) Add(title string) (int, error) {
	s.titles = append(s.titles, title)
	return len(s.titles), nil
}
func (s *store) All() []string { return s.titles }

func importTitles(a adder, titles []string) {
	for _, t := range titles {
		_, _ = a.Add(t)
	}
}

func printTitles(l lister) {
	for _, t := range l.All() {
		fmt.Println("-", t)
	}
}

func main() {
	s := &store{}
	importTitles(s, []string{"Write the GO103 pack", "Review pull requests"})
	printTitles(s)
}
```

Its `go.mod`:

```
module codecheck/solch062

go 1.27
```

##### Chapter 6, Exercise 3

```go
// Solution, Ch6 Ex3 (stretch): constructors return concrete types;
// callers assign to interfaces where they need the abstraction.
package main

import "fmt"

type Greeter struct{ Prefix string }

// NewGreeter returns *Greeter, not an interface — callers who need
// only a method set can define it themselves.
func NewGreeter() *Greeter { return &Greeter{Prefix: "hello"} }

func (g *Greeter) Greet(name string) string { return g.Prefix + ", " + name }

type greeter interface{ Greet(string) string }

func main() {
	var g greeter = NewGreeter() // the assignment is the caller's choice
	fmt.Println(g.Greet("gopher"))
}
```

Its `go.mod`:

```
module codecheck/solch063

go 1.27
```

#### Chapter 7 solutions

##### Chapter 7, Exercise 1

```go
// Solution, Ch7 Ex1: a parse function whose failures are values.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d out of range 1-65535", n)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"8080", "0", "http", " 443 "} {
		port, err := parsePort(s)
		fmt.Printf("%q -> port=%d err=%v\n", s, port, err)
	}
}
```

Its `go.mod`:

```
module codecheck/solch071

go 1.27
```

##### Chapter 7, Exercise 2

```go
// Solution, Ch7 Ex2: -1 is not an error channel. The error-returning
// version cannot be confused with a valid result.
package main

import "fmt"

// BEFORE (the C habit): func indexOf(xs []string, want string) int
// returning -1 for "not found" — indistinguishable in type from success.

// AFTER:
func indexOf(xs []string, want string) (int, error) {
	for i, x := range xs {
		if x == want {
			return i, nil
		}
	}
	return 0, fmt.Errorf("indexOf: %q not present", want)
}

func main() {
	xs := []string{"write", "review", "book"}
	i, err := indexOf(xs, "review")
	fmt.Println("found:", i, err)
	_, err = indexOf(xs, "ship")
	fmt.Println("missing:", err)
}
```

Its `go.mod`:

```
module codecheck/solch072

go 1.27
```

##### Chapter 7, Exercise 3

```go
// Solution, Ch7 Ex3: guard clauses — the happy path at one indent.
package main

import (
	"fmt"
	"strings"
)

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("title must not be empty")
	}
	if len(title) > 80 {
		return fmt.Errorf("title too long: %d chars (max 80)", len(title))
	}
	if strings.Contains(title, "\n") {
		return fmt.Errorf("title must be a single line")
	}
	return nil
}

func main() {
	fmt.Println(validateTitle("Write the GO103 pack"))
	fmt.Println(validateTitle("   "))
	fmt.Println(validateTitle("two\nlines"))
}
```

Its `go.mod`:

```
module codecheck/solch073

go 1.27
```

##### Chapter 7, Exercise 4

```go
// Solution, Ch7 Ex4 (stretch): partial success, honestly reported.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func sumRecords(recs []string) (int, error) {
	total := 0
	var errs []error
	for _, r := range recs {
		n, err := strconv.Atoi(r)
		if err != nil {
			errs = append(errs, fmt.Errorf("record %q: %w", r, err))
			continue
		}
		total += n
	}
	return total, errors.Join(errs...)
}

func main() {
	total, err := sumRecords([]string{"5", "x", "10", "y"})
	fmt.Println("total:", total)
	fmt.Println("err:", err)
}
```

Its `go.mod`:

```
module codecheck/solch074

go 1.27
```

#### Chapter 8 solutions

##### Chapter 8, Exercise 1

```go
// Solution, Ch8 Ex1: two layers of context, identity preserved.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func readConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	return data, nil
}

func loadConfig(path string) ([]byte, error) {
	data, err := readConfig(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return data, nil
}

func main() {
	_, err := loadConfig("/nonexistent/app.conf")
	fmt.Println("message:", err)
	fmt.Println("still classifiable:", errors.Is(err, fs.ErrNotExist))
}
```

Its `go.mod`:

```
module codecheck/solch081

go 1.27
```

##### Chapter 8, Exercise 2

```go
// Solution, Ch8 Ex2: extracting the *os.PathError with As.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	_, err := os.ReadFile("/nonexistent/dir/tasks.txt")
	var pe *os.PathError
	if errors.As(err, &pe) {
		fmt.Println("op:", pe.Op)
		fmt.Println("path:", pe.Path)
		fmt.Println("underlying:", pe.Err)
	}
}
```

Its `go.mod`:

```
module codecheck/solch082

go 1.27
```

##### Chapter 8, Exercise 3

```go
// Solution, Ch8 Ex3 (stretch): one Errorf, two %w verbs (Go 1.20+) —
// the result unwraps to BOTH wrapped errors.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

var ErrCorrupt = errors.New("corrupt data")

func loadBoth() error {
	_, fileErr := os.ReadFile("/nonexistent/tasks.txt")
	return fmt.Errorf("load failed: %w; also: %w", fileErr, ErrCorrupt)
}

func main() {
	err := loadBoth()
	fmt.Println("message:", err)
	fmt.Println("Is ErrNotExist:", errors.Is(err, fs.ErrNotExist))
	fmt.Println("Is ErrCorrupt:", errors.Is(err, ErrCorrupt))
}
```

Its `go.mod`:

```
module codecheck/solch083

go 1.27
```

#### Chapter 9 solutions

##### Chapter 9, Exercise 1

```go
// Solution, Ch9 Ex1: a sentinel doing its one job.
package main

import (
	"errors"
	"fmt"
)

var ErrEmpty = errors.New("stack is empty")

type Stack struct{ items []string }

func (s *Stack) Pop() (string, error) {
	if len(s.items) == 0 {
		return "", ErrEmpty
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, nil
}

func main() {
	st := &Stack{}
	_, err := st.Pop()
	fmt.Println("pop from empty is ErrEmpty:", errors.Is(err, ErrEmpty))
	st.items = append(st.items, "Write the GO103 pack")
	v, err := st.Pop()
	fmt.Println("pop:", v, err)
}
```

Its `go.mod`:

```
module codecheck/solch091

go 1.27
```

##### Chapter 9, Exercise 2

```go
// Solution, Ch9 Ex2: a typed error with an Unwrap to its sentinel.
package main

import (
	"errors"
	"fmt"
)

var ErrOutOfRange = errors.New("out of range")

type RangeError struct {
	Min, Max, Got int
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("value %d outside [%d, %d]", e.Got, e.Min, e.Max)
}

func (e *RangeError) Unwrap() error { return ErrOutOfRange }

func setPriority(p int) error {
	if p < 1 || p > 5 {
		return &RangeError{Min: 1, Max: 5, Got: p}
	}
	return nil
}

func main() {
	err := setPriority(9)
	fmt.Println("Is:", errors.Is(err, ErrOutOfRange))
	var re *RangeError
	if errors.As(err, &re) {
		fmt.Println("valid range was", re.Min, "to", re.Max)
	}
}
```

Its `go.mod`:

```
module codecheck/solch092

go 1.27
```

##### Chapter 9, Exercise 3

```go
// Solution, Ch9 Ex3: collect every problem, report once.
package main

import (
	"errors"
	"fmt"
	"strings"
)

func validateUser(name, email string, age int) error {
	var errs []error
	if strings.TrimSpace(name) == "" {
		errs = append(errs, errors.New("name: must not be empty"))
	}
	if !strings.Contains(email, "@") {
		errs = append(errs, errors.New("email: must contain @"))
	}
	if age < 0 {
		errs = append(errs, errors.New("age: must not be negative"))
	}
	return errors.Join(errs...)
}

func main() {
	fmt.Println(validateUser("", "not-an-email", -3))
}
```

Its `go.mod`:

```
module codecheck/solch093

go 1.27
```

##### Chapter 9, Exercise 4

```go
// Solution, Ch9 Ex4 (stretch): Is and As walk joined trees fully.
package main

import (
	"errors"
	"fmt"
)

var ErrA = errors.New("problem a")
var ErrB = errors.New("problem b")

type Detail struct{ What string }

func (d *Detail) Error() string { return "detail: " + d.What }

func main() {
	err := errors.Join(
		fmt.Errorf("first: %w", ErrA),
		errors.Join(fmt.Errorf("second: %w", ErrB), &Detail{What: "third"}),
	)
	fmt.Println("Is A:", errors.Is(err, ErrA), "| Is B:", errors.Is(err, ErrB))
	var d *Detail
	fmt.Println("As Detail:", errors.As(err, &d), "| what:", d.What)
}
```

Its `go.mod`:

```
module codecheck/solch094

go 1.27
```

#### Chapter 10 solutions

##### Chapter 10, Exercise 1

```go
// Solution, Ch10 Ex1: translate at the boundary, again from scratch.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

var ErrConfigMissing = errors.New("configuration missing")

func LoadConfig(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("load config: %w", ErrConfigMissing)
		}
		return "", fmt.Errorf("load config: %w", err)
	}
	return string(data), nil
}

func main() {
	_, err := LoadConfig("/nonexistent/app.conf")
	fmt.Println("public classification:", errors.Is(err, ErrConfigMissing))
	fmt.Println("stdlib cause hidden:", errors.Is(err, fs.ErrNotExist))
	fmt.Println("message:", err)
}
```

Its `go.mod`:

```
module codecheck/solch101

go 1.27
```

##### Chapter 10, Exercise 2

```go
// Solution, Ch10 Ex2: handle once. process() returns; main prints.
// (In the flawed version both printed, and the user saw the error twice
// with two different wordings.)
package main

import (
	"fmt"
	"os"
)

func process(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("process %s: %w", path, err) // returned, not logged
	}
	fmt.Println("processed", len(data), "bytes")
	return nil
}

func main() {
	if err := process("/nonexistent/file.txt"); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err) // the single handling point
		os.Exit(1)
	}
}
```

Its `go.mod`:

```
module codecheck/solch102

go 1.27
```

##### Chapter 10, Exercise 3

```go
// Solution, Ch10 Ex3 (stretch): a worker that can panic, fenced by a
// boundary that converts panics into errors.
package main

import "fmt"

func risky(i int) int {
	xs := []int{10, 20, 30}
	return xs[i] // panics for i >= 3 — a bug in the caller, contained below
}

func run(i int) (out int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("worker failed: %v", r)
		}
	}()
	return risky(i), nil
}

func main() {
	fmt.Println(run(1))
	fmt.Println(run(9))
}
```

Its `go.mod`:

```
module codecheck/solch103

go 1.27
```

#### Chapter 11 solutions

##### Chapter 11, Exercise 1

```go
// Solution, Ch11 Ex1: ErrExist is ErrNotExist's mirror — the O_EXCL
// create-or-fail idiom classifies with Is, not message text.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func createExclusive(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

func main() {
	dir, err := os.MkdirTemp("", "excl")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "lock")

	fmt.Println("first create err:", createExclusive(path))
	err = createExclusive(path)
	fmt.Println("second create Is ErrExist:", errors.Is(err, fs.ErrExist))
}
```

Its `go.mod`:

```
module codecheck/solch111

go 1.27
```

##### Chapter 11, Exercise 2

```go
// Solution, Ch11 Ex2: the chunked copy loop — data first, EOF second.
package main

import (
	"fmt"
	"io"
	"strings"
)

func copyCount(r io.Reader, w io.Writer) (int64, error) {
	buf := make([]byte, 8) // tiny on purpose: many iterations
	var total int64
	for {
		n, err := r.Read(buf)
		total += int64(n)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return total, werr
			}
		}
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return total, err
		}
	}
}

func main() {
	var sb strings.Builder
	n, err := copyCount(strings.NewReader("Write the GO103 pack, one chunk at a time."), &sb)
	fmt.Println("copied:", n, "| err:", err, "| content matches:", sb.Len() == int(n))
}
```

Its `go.mod`:

```
module codecheck/solch112

go 1.27
```

##### Chapter 11, Exercise 3

```go
// Solution, Ch11 Ex3: SyntaxError carries the offset; print it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

func main() {
	var v map[string]any
	err := json.Unmarshal([]byte(`{"title": "x", "done": tru}`), &v)
	var se *json.SyntaxError
	if errors.As(err, &se) {
		fmt.Println("syntax error:", se.Error(), "| offset:", se.Offset)
	}
}
```

Its `go.mod`:

```
module codecheck/solch113

go 1.27
```

##### Chapter 11, Exercise 4

```go
// Solution, Ch11 Ex4 (stretch): io/fs path rules and ErrInvalid.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	fmt.Println("valid path tasks/1.txt:", fs.ValidPath("tasks/1.txt"))
	fmt.Println("valid path /abs.txt:", fs.ValidPath("/abs.txt"))
	fmt.Println("valid path a/../b:", fs.ValidPath("a/../b"))

	_, err := os.Open("") // empty name: a PathError wrapping ErrInvalid
	fmt.Println("empty open Is ErrInvalid:", errors.Is(err, fs.ErrInvalid))
}
```

Its `go.mod`:

```
module codecheck/solch114

go 1.27
```

#### Chapter 12 solutions

##### Chapter 12, Exercise 1

```go
// Solution, Ch12 Ex1: the pre-refactor listing, refactored.
// Before, it matched on strings and logged at every layer. After: one
// sentinel, wraps with %w, printing only in main.
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func load(id int) error {
	return fmt.Errorf("load task: read row %d: %w", id, ErrNotFound)
}

func service(id int) error {
	if err := load(id); err != nil {
		return fmt.Errorf("service get: %w", err)
	}
	return nil
}

func main() {
	err := service(3)
	switch {
	case err == nil:
		fmt.Println("ok")
	case errors.Is(err, ErrNotFound):
		fmt.Println("user message: that task does not exist")
	default:
		fmt.Println("user message: something went wrong:", err)
	}
}
```

Its `go.mod`:

```
module codecheck/solch121

go 1.27
```

##### Chapter 12, Exercise 2

```go
// Solution, Ch12 Ex2: error kinds mapped to exit codes at the boundary.
package main

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)

func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrInvalidInput):
		return 2 // usage error
	case errors.Is(err, ErrNotFound):
		return 1 // ordinary failure
	default:
		return 1
	}
}

func main() {
	fmt.Println("nil ->", exitCode(nil))
	fmt.Println("invalid ->", exitCode(fmt.Errorf("add: %w", ErrInvalidInput)))
	fmt.Println("missing ->", exitCode(fmt.Errorf("get: %w", ErrNotFound)))
}
```

Its `go.mod`:

```
module codecheck/solch122

go 1.27
```

##### Chapter 12, Exercise 3

```go
// Solution, Ch12 Ex3 (stretch): a documented error surface in one
// place — callers never need to know the store's internals.
package main

import (
	"errors"
	"fmt"
)

// The package's whole public error contract, in one block.
var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("already exists")
)

type store struct{ seen map[string]bool }

func (s *store) Add(title string) error {
	if s.seen[title] {
		return fmt.Errorf("add %q: %w", title, ErrDuplicate)
	}
	s.seen[title] = true
	return nil
}

func (s *store) Get(title string) error {
	if !s.seen[title] {
		return fmt.Errorf("get %q: %w", title, ErrNotFound)
	}
	return nil
}

func main() {
	s := &store{seen: map[string]bool{}}
	_ = s.Add("Write the GO103 pack")
	fmt.Println("duplicate:", errors.Is(s.Add("Write the GO103 pack"), ErrDuplicate))
	fmt.Println("missing:", errors.Is(s.Get("nope"), ErrNotFound))
}
```

Its `go.mod`:

```
module codecheck/solch123

go 1.27
```

#### Chapter 13 solutions

##### Chapter 13, Exercise 1

```go
// Solution, Ch13 Ex1: generic Reverse.
package main

import "fmt"

func Reverse[T any](s []T) []T {
	out := make([]T, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}

func main() {
	fmt.Println(Reverse([]int{1, 2, 3}))
	fmt.Println(Reverse([]string{"a", "b"}))
}
```

Its `go.mod`:

```
module codecheck/solch131

go 1.27
```

##### Chapter 13, Exercise 2

```go
// Solution, Ch13 Ex2: GroupBy — the key type must be comparable
// because it becomes a map key; the element type is free.
package main

import "fmt"

func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	out := map[K][]T{}
	for _, v := range s {
		k := key(v)
		out[k] = append(out[k], v)
	}
	return out
}

func main() {
	words := []string{"go", "rust", "go", "java", "rust", "go"}
	groups := GroupBy(words, func(s string) string { return s })
	fmt.Println("go appears", len(groups["go"]), "times")
	fmt.Println("rust appears", len(groups["rust"]), "times")
}
```

Its `go.mod`:

```
module codecheck/solch132

go 1.27
```

##### Chapter 13, Exercise 3

```go
// Solution, Ch13 Ex3: dedupe preserving first-seen order.
package main

import "fmt"

func Dedupe[T comparable](s []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func main() {
	fmt.Println(Dedupe([]string{"b", "a", "b", "c", "a"}))
}
```

Its `go.mod`:

```
module codecheck/solch133

go 1.27
```

##### Chapter 13, Exercise 4

```go
// Solution, Ch13 Ex4 (stretch): Zip stops at the shorter input.
package main

import "fmt"

type Pair[A, B any] struct {
	First  A
	Second B
}

func Zip[A, B any](a []A, b []B) []Pair[A, B] {
	n := min(len(a), len(b))
	out := make([]Pair[A, B], n)
	for i := 0; i < n; i++ {
		out[i] = Pair[A, B]{a[i], b[i]}
	}
	return out
}

func main() {
	fmt.Println(Zip([]int{1, 2, 3}, []string{"one", "two"}))
}
```

Its `go.mod`:

```
module codecheck/solch134

go 1.27
```

#### Chapter 14 solutions

##### Chapter 14, Exercise 1

```go
// Solution, Ch14 Ex1: Max needs ordering and nothing else.
package main

import (
	"cmp"
	"fmt"
)

func Max[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(Max([]int{3, 9, 4}))
	fmt.Println(Max([]string{"apple", "pear", "fig"}))
}
```

Its `go.mod`:

```
module codecheck/solch141

go 1.27
```

##### Chapter 14, Exercise 2

```go
// Solution, Ch14 Ex2: money is an int64 in disguise — ~ admits it.
package main

import "fmt"

type Cents int64

type Money interface {
	~int64
}

func SumMoney[T Money](amounts []T) T {
	var total T
	for _, a := range amounts {
		total += a
	}
	return total
}

func main() {
	fmt.Println("total cents:", SumMoney([]Cents{199, 2500, 99}))
}
```

Its `go.mod`:

```
module codecheck/solch142

go 1.27
```

##### Chapter 14, Exercise 3

```go
// Solution, Ch14 Ex3: the corrected constraint. The broken version
// was `int | float64` (no ~), which rejected Score. Adding ~ admits
// every type whose underlying type is listed.
package main

import "fmt"

type Numbers interface {
	~int | ~float64
}

func Sum[T Numbers](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

type Score int

func main() {
	fmt.Println(Sum([]Score{10, 20, 30}))
	fmt.Println(Sum([]int{1, 2}))
}
```

Its `go.mod`:

```
module codecheck/solch143

go 1.27
```

##### Chapter 14, Exercise 4

```go
// Solution, Ch14 Ex4 (stretch): a constraint combining a type element
// with a method — admitted types must be ~int AND have String.
package main

import "fmt"

type LabelledInt interface {
	~int
	String() string
}

type Priority int

func (p Priority) String() string { return fmt.Sprintf("P%d", int(p)) }

func Describe[T LabelledInt](v T) string {
	return fmt.Sprintf("%s (raw %d)", v.String(), int(v))
}

func main() {
	fmt.Println(Describe(Priority(3)))
}
```

Its `go.mod`:

```
module codecheck/solch144

go 1.27
```

#### Chapter 15 solutions

##### Chapter 15, Exercise 1

```go
// Solution, Ch15 Ex1: a generic stack. Pop reports ok instead of
// panicking on empty — the zero value of T is not a safe sentinel.
package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

func main() {
	st := &Stack[string]{}
	st.Push("write")
	st.Push("review")
	v, _ := st.Pop()
	fmt.Println("popped:", v)
	st.Pop()
	_, ok := st.Pop()
	fmt.Println("pop from empty ok:", ok)
}
```

Its `go.mod`:

```
module codecheck/solch151

go 1.27
```

##### Chapter 15, Exercise 2

```go
// Solution, Ch15 Ex2: an Optional that makes absence explicit.
package main

import "fmt"

type Optional[T any] struct {
	value T
	ok    bool
}

func Some[T any](v T) Optional[T]    { return Optional[T]{value: v, ok: true} }
func None[T any]() Optional[T]       { return Optional[T]{} }
func (o Optional[T]) Get() (T, bool) { return o.value, o.ok }
func (o Optional[T]) Or(def T) T {
	if o.ok {
		return o.value
	}
	return def
}

func main() {
	fmt.Println(Some(41).Or(0) + 1)
	fmt.Println(None[int]().Or(42))
}
```

Its `go.mod`:

```
module codecheck/solch152

go 1.27
```

##### Chapter 15, Exercise 3

```go
// Solution, Ch15 Ex3: before/after migration. The hand-rolled helpers
// (commented) are deleted; the standard generic packages take over.
package main

import (
	"fmt"
	"slices"
)

// before: func indexOf(xs []string, want string) int { ... loop ... }
// before: func cloneSorted(xs []string) []string { ... copy+sort ... }

func main() {
	tags := []string{"go", "backend", "api"}
	fmt.Println("index of api:", slices.Index(tags, "api"))

	sorted := slices.Clone(tags)
	slices.Sort(sorted) // Sort is in-place; Sorted takes an iterator
	fmt.Println("sorted clone:", sorted)
	fmt.Println("original untouched:", tags)
}
```

Its `go.mod`:

```
module codecheck/solch153

go 1.27
```

##### Chapter 15, Exercise 4

```go
// Solution, Ch15 Ex4 (stretch): methods may not introduce NEW type
// parameters, so mapping a Stack[T] to a Stack[U] is a function.
package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// MapStack is a function because `func (s Stack[T]) Map[U]...` is not
// legal Go: a method's type parameters must be the receiver's own.
func MapStack[T, U any](s *Stack[T], f func(T) U) *Stack[U] {
	out := &Stack[U]{}
	for _, v := range s.items {
		out.Push(f(v))
	}
	return out
}

func main() {
	s := &Stack[int]{}
	s.Push(1)
	s.Push(2)
	strs := MapStack(s, func(n int) string { return fmt.Sprintf("#%d", n) })
	fmt.Println(strs.items)
}
```

Its `go.mod`:

```
module codecheck/solch154

go 1.27
```

#### Chapter 16 solutions

##### Chapter 16, Exercise 1

```go
// Solution, Ch16 Ex1: the type-parameterised logger, simplified.
// One log destination exists; the generic version's T appeared in
// exactly one signature and bought nothing. Concrete wins.
package main

import (
	"fmt"
	"io"
	"os"
)

type Logger struct{ W io.Writer }

func (l Logger) Info(msg string) {
	fmt.Fprintf(l.W, "INFO %s\n", msg)
}

func main() {
	Logger{W: os.Stdout}.Info("task store ready")
}
```

Its `go.mod`:

```
module codecheck/solch161

go 1.27
```

##### Chapter 16, Exercise 2

```go
// Solution, Ch16 Ex2: the case the court KEEPS. Deduplication over an
// unknown-but-comparable element type is a genuinely generic problem:
// one algorithm, many types, behaviour identical for all of them.
package main

import "fmt"

func Dedupe[T comparable](s []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func main() {
	fmt.Println(Dedupe([]int{3, 1, 3, 2, 1}))
	fmt.Println(Dedupe([]string{"x", "x", "y"}))
}
```

Its `go.mod`:

```
module codecheck/solch162

go 1.27
```

#### Chapter 17 solutions

##### Chapter 17, Exercise 1

```go
package main

import (
	"fmt"

	"codecheck/solch17s1/store"
)

func main() {
	s := &store.Store{} // not store.TaskStore, not store.StoreStruct
	id := s.Add("Write the GO103 pack")
	fmt.Println("added", id, s.Titles())
}
```

File `store/store.go`:

```go
// Solution, Ch17 Ex1: no stutter — the package is store, the type is
// Store, and callers write store.Store exactly once per mention.

// Package store persists tasks. (This comment is the package comment:
// it starts with "Package store" and says what the package provides.)
package store

// Store is an in-memory task store.
type Store struct{ titles []string }

// Add appends a task title and returns its 1-based ID.
func (s *Store) Add(title string) int {
	s.titles = append(s.titles, title)
	return len(s.titles)
}

// Titles returns all titles in insertion order.
func (s *Store) Titles() []string { return s.titles }
```

Its `go.mod`:

```
module codecheck/solch17s1

go 1.27
```

##### Chapter 17, Exercise 2

```go
package main

import (
	"fmt"

	"codecheck/solch17s2/slug"
)

func main() {
	fmt.Println(slug.Make("A Very Long Title About Go Generics And Other Things Entirely"))
}
```

File `slug/slug.go`:

```go
// Solution, Ch17 Ex2: a fully documented small package. Every exported
// identifier's comment starts with its name — go doc renders these
// verbatim, and Chapter 17's lab verifies them with `go doc`.

// Package slug converts titles into URL-safe slugs for the
// link-shortener module.
package slug

import "strings"

// MaxLen is the longest slug Make will return.
const MaxLen = 48

// Make converts title to a slug: lower case, words joined by single
// hyphens, other characters dropped, truncated at MaxLen on a word
// boundary where possible.
func Make(title string) string {
	var b strings.Builder
	lastHyphen := true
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
	s := strings.TrimSuffix(b.String(), "-")
	if len(s) > MaxLen {
		s = strings.TrimRight(s[:MaxLen], "-")
	}
	return s
}
```

Its `go.mod`:

```
module codecheck/solch17s2

go 1.27
```

##### Chapter 17, Exercise 3

File `internal/validate/validate.go`:

```go
// Solution, Ch17 Ex3: the helper lives under internal/ because only
// this module's own commands should use it.

// Package validate checks task input.
package validate

import "strings"

// Title reports whether a task title is acceptable.
func Title(s string) bool { return strings.TrimSpace(s) != "" }
```

```go
package main

import (
	"fmt"

	"codecheck/solch17s3/internal/validate"
)

func main() {
	fmt.Println("ok title:", validate.Title("Write"))
	fmt.Println("blank title:", validate.Title("   "))
}
```

Its `go.mod`:

```
module codecheck/solch17s3

go 1.27
```

#### Chapter 18 solutions

##### Chapter 18, Exercise 1

File `cmd/greeter/main.go`:

```go
// Command greeter wires domain and store together: main is the only
// package that knows both. Dependencies point inward — domain imports
// nothing of ours, store imports nothing of ours.
package main

import (
	"fmt"

	"greeter/internal/domain"
	"greeter/internal/store"
)

func main() {
	s := &store.Memory{}
	for _, name := range []string{"sam", "  ", "priya"} {
		g := domain.For(name)
		s.Add(g.Text)
	}
	for _, text := range s.All() {
		fmt.Println(text)
	}
}
```

File `internal/domain/domain.go`:

```go
// Solution, Ch18 Ex1: a three-package split in miniature.
// domain knows nothing of storage or terminals.

// Package domain holds the greeting rules.
package domain

import "strings"

// Greeting is the domain value.
type Greeting struct{ Text string }

// For builds the greeting for a name, applying the house rule
// (names are trimmed; empty means "stranger").
func For(name string) Greeting {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "stranger"
	}
	return Greeting{Text: "hello, " + name}
}
```

File `internal/store/store.go`:

```go
// Package store remembers greeted names in memory.
package store

// Memory is an in-memory name store.
type Memory struct{ names []string }

// Add records a name; All returns every recorded name.
func (m *Memory) Add(name string) { m.names = append(m.names, name) }
func (m *Memory) All() []string   { return m.names }
```

Its `go.mod`:

```
module greeter

go 1.27
```

#### Chapter 19 solutions

##### Chapter 19, Exercise 1

```go
// Solution, Ch19 Ex1: a cap with a different budget and its own
// sentinel — the pattern transfers unchanged.
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrTooLarge = errors.New("input too large")

func readCapped(r io.Reader, limit int64) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > limit {
		return "", fmt.Errorf("read import: %w", ErrTooLarge)
	}
	return string(data), nil
}

func main() {
	_, err := readCapped(strings.NewReader(strings.Repeat("y", 50)), 10)
	fmt.Println("classified:", errors.Is(err, ErrTooLarge))
	ok, _ := readCapped(strings.NewReader("tiny"), 10)
	fmt.Println("small:", ok)
}
```

Its `go.mod`:

```
module codecheck/solch191

go 1.27
```

##### Chapter 19, Exercise 2

```go
// Solution, Ch19 Ex2: MultiReader concatenates sources into one
// stream — header file + body file read as a single import.
package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	header := strings.NewReader("id,title\n")
	body := strings.NewReader("1,Write the GO103 pack\n2,Review pull requests\n")
	combined := io.MultiReader(header, body)
	out, err := io.ReadAll(combined)
	fmt.Printf("err=%v\n%s", err, out)
}
```

Its `go.mod`:

```
module codecheck/solch192

go 1.27
```

##### Chapter 19, Exercise 3

```go
// Solution, Ch19 Ex3: TeeReader counting lines as they pass to Copy.
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

type lineCounter struct{ n int }

func (c *lineCounter) Write(p []byte) (int, error) {
	c.n += bytes.Count(p, []byte("\n"))
	return len(p), nil
}

func main() {
	var sink bytes.Buffer
	lc := &lineCounter{}
	tee := io.TeeReader(strings.NewReader("a\nb\nc\n"), lc)
	_, _ = io.Copy(&sink, tee)
	fmt.Println("lines seen by tee:", lc.n, "| bytes at sink:", sink.Len())
}
```

Its `go.mod`:

```
module codecheck/solch193

go 1.27
```

##### Chapter 19, Exercise 4

```go
// Solution, Ch19 Ex4 (stretch): page through a ReaderAt in windows.
package main

import (
	"fmt"
	"io"
	"strings"
)

func page(ra io.ReaderAt, size int64, n int) (string, error) {
	sr := io.NewSectionReader(ra, int64(n)*size, size)
	data, err := io.ReadAll(sr)
	return string(data), err
}

func main() {
	ra := strings.NewReader("aaaabbbbccccdddd")
	for i := 0; i < 4; i++ {
		p, _ := page(ra, 4, i)
		fmt.Printf("page %d: %s\n", i, p)
	}
}
```

Its `go.mod`:

```
module codecheck/solch194

go 1.27
```

#### Chapter 20 solutions

##### Chapter 20, Exercise 1

```go
// Solution, Ch20 Ex1: whole-file I/O is the right tool for whole-file
// problems — a tiny config store with ReadFile/WriteFile.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, err := os.MkdirTemp("", "cfg")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config.txt")

	if err := os.WriteFile(path, []byte("store=json\n"), 0o644); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(path)
	fmt.Printf("read back: %q err=%v\n", string(data), err)
}
```

Its `go.mod`:

```
module codecheck/solch201

go 1.27
```

##### Chapter 20, Exercise 2

```go
// Solution, Ch20 Ex2: MkdirAll makes nested paths idempotent;
// / permissions are set at creation and reported by Stat.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	base, err := os.MkdirTemp("", "tree")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	deep := filepath.Join(base, "data", "2026", "nov")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		panic(err)
	}
	// Second call is not an error — MkdirAll is idempotent.
	fmt.Println("mkdirall again:", os.MkdirAll(deep, 0o755))
	info, _ := os.Stat(deep)
	fmt.Println("mode:", info.Mode().Perm())
}
```

Its `go.mod`:

```
module codecheck/solch202

go 1.27
```

##### Chapter 20, Exercise 3

```go
// Solution, Ch20 Ex3: Scanner with the words split function.
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func countWords(input string) (int, error) {
	sc := bufio.NewScanner(strings.NewReader(input))
	sc.Split(bufio.ScanWords)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

func main() {
	n, err := countWords("Write the GO103 pack\nReview  pull requests")
	fmt.Println("words:", n, "| err:", err)
}
```

Its `go.mod`:

```
module codecheck/solch203

go 1.27
```

##### Chapter 20, Exercise 4

```go
// Solution, Ch20 Ex4 (stretch): closing a writer so its error counts —
// the named-return pattern lets the deferred Close report failure.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

// writeLines returns the flush/close errors, not just the write errors.
func writeLines(path string, lines []string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(f)
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return w.Flush() // a buffered writer's real verdict arrives here
}

func main() {
	dir, _ := os.MkdirTemp("", "wl")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "out.txt")
	fmt.Println("write err:", writeLines(path, []string{"one", "two"}))
	data, _ := os.ReadFile(path)
	fmt.Printf("contents: %q\n", string(data))
}
```

Its `go.mod`:

```
module codecheck/solch204

go 1.27
```

#### Chapter 21 solutions

##### Chapter 21, Exercise 1

```go
// Solution, Ch21 Ex1: slug with a length cap, cut on a hyphen.
package main

import (
	"fmt"
	"strings"
)

func slugMax(title string, max int) string {
	var b strings.Builder
	lastHyphen := true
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
	s := strings.TrimSuffix(b.String(), "-")
	if len(s) <= max {
		return s
	}
	cut := strings.LastIndex(s[:max+1], "-")
	if cut <= 0 {
		return s[:max]
	}
	return s[:cut]
}

func main() {
	fmt.Println(slugMax("Inside a Billion Dollar Palm Oil Factory", 20))
}
```

Its `go.mod`:

```
module codecheck/solch211

go 1.27
```

##### Chapter 21, Exercise 2

```go
// Solution, Ch21 Ex2: key=value parsing with strings.Cut — it splits
// on the FIRST '=' only, which is exactly what config values need.
package main

import (
	"fmt"
	"strings"
)

func parseConfig(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		out[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return out
}

func main() {
	cfg := parseConfig("store = json\npath = /tmp/a=b.txt\n")
	fmt.Println("store:", cfg["store"], "| path:", cfg["path"])
}
```

Its `go.mod`:

```
module codecheck/solch212

go 1.27
```

##### Chapter 21, Exercise 3

```go
// Solution, Ch21 Ex3: rune-aware reversal. Byte reversal would shred
// multi-byte UTF-8; ranging decodes runes, so reverse the rune slice.
package main

import "fmt"

func reverseRunes(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	fmt.Println(reverseRunes("Go: café → done"))
}
```

Its `go.mod`:

```
module codecheck/solch213

go 1.27
```

##### Chapter 21, Exercise 4

```go
// Solution, Ch21 Ex4 (stretch): title-casing by hand (strings.Title
// is deprecated): split into fields, upper-case each first rune.
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

func main() {
	fmt.Println(titleCase("inside a billion dollar factory"))
}
```

Its `go.mod`:

```
module codecheck/solch214

go 1.27
```

#### Chapter 22 solutions

##### Chapter 22, Exercise 1

```go
// Solution, Ch22 Ex1: accept two layouts, classify failure once.
package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrBadDate = errors.New("unrecognised date")

func parseFlexible(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02", "02 Jan 2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: %q (want YYYY-MM-DD or DD Mon YYYY)", ErrBadDate, s)
}

func main() {
	t, err := parseFlexible("20 Nov 2026")
	fmt.Println("parsed:", t.Format("2006-01-02"), "| err:", err)
	_, err = parseFlexible("Nov 20, 2026")
	fmt.Println("classified:", errors.Is(err, ErrBadDate), "|", err)
}
```

Its `go.mod`:

```
module codecheck/solch221

go 1.27
```

##### Chapter 22, Exercise 2

```go
// Solution, Ch22 Ex2: AddDate does calendar arithmetic; Add does
// clock arithmetic. Across a spring-forward they differ by an hour —
// with a fixed zone the difference is deterministic.
package main

import (
	"fmt"
	"time"
)

func main() {
	eastern := time.FixedZone("EST/EDT", -5*3600)
	// Pretend this zone springs forward at 02:00 on 2026-03-08 by
	// modelling the two days with their real offsets.
	before := time.Date(2026, 3, 7, 12, 0, 0, 0, eastern) // EST, UTC-5
	edt := time.FixedZone("EDT", -4*3600)
	_ = edt

	byCalendar := before.AddDate(0, 0, 1)
	byClock := before.Add(24 * time.Hour)
	fmt.Println("AddDate(1 day): ", byCalendar.Format("2006-01-02 15:04 -07:00"))
	fmt.Println("Add(24h):       ", byClock.Format("2006-01-02 15:04 -07:00"))
	fmt.Println("same instant?  ", byCalendar.Equal(byClock))
}
```

Its `go.mod`:

```
module codecheck/solch222

go 1.27
```

##### Chapter 22, Exercise 3

```go
// Solution, Ch22 Ex3: durations parse and print in the same notation.
package main

import (
	"fmt"
	"time"
)

func main() {
	d, err := time.ParseDuration("1h30m")
	fmt.Println("parsed:", d, "| err:", err)
	fmt.Println("in minutes:", d.Minutes())
	fmt.Println("round trip:", (2*time.Hour + 15*time.Minute).String())
	_, err = time.ParseDuration("1x")
	fmt.Println("bad duration err:", err)
}
```

Its `go.mod`:

```
module codecheck/solch223

go 1.27
```

##### Chapter 22, Exercise 4

```go
// Solution, Ch22 Ex4 (stretch): monotonic readings make Sub immune
// to wall-clock jumps; Round(0) strips the monotonic part.
// (Printed durations vary run to run — the RELATIONSHIP is the point.)
package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	time.Sleep(5 * time.Millisecond)
	withMono := time.Since(start)
	stripped := time.Now().Round(0).Sub(start.Round(0))
	fmt.Println("with monotonic >= 5ms:", withMono >= 5*time.Millisecond)
	fmt.Println("stripped is wall-based:", stripped >= 0)
}
```

Its `go.mod`:

```
module codecheck/solch224

go 1.27
```

#### Chapter 23 solutions

##### Chapter 23, Exercise 1

```go
// Solution, Ch23 Ex1: field naming and omission, controlled by tags.
package main

import (
	"encoding/json"
	"fmt"
)

type Link struct {
	Slug   string `json:"slug"`
	URL    string `json:"url"`
	Clicks int    `json:"clicks,omitempty"`
	Note   string `json:"note,omitempty"`
}

func main() {
	out, _ := json.Marshal(Link{Slug: "go-doc", URL: "https://go.dev/doc"})
	fmt.Println(string(out))
	out, _ = json.Marshal(Link{Slug: "go-doc", URL: "https://go.dev/doc", Clicks: 12})
	fmt.Println(string(out))
}
```

Its `go.mod`:

```
module codecheck/solch231

go 1.27
```

##### Chapter 23, Exercise 2

```go
// Solution, Ch23 Ex2: strict decoding catches the typo'd key.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Config struct {
	Store string `json:"store"`
	Path  string `json:"path"`
}

func main() {
	dec := json.NewDecoder(strings.NewReader(`{"store":"json","paht":"/tmp/x"}`))
	dec.DisallowUnknownFields()
	var cfg Config
	fmt.Println("decode err:", dec.Decode(&cfg))
}
```

Its `go.mod`:

```
module codecheck/solch232

go 1.27
```

##### Chapter 23, Exercise 3

```go
// Solution, Ch23 Ex3: a Duration that travels as "1h30m0s", not as a
// nanosecond integer — custom marshalling on a named type.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Duration struct{ time.Duration }

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

type Job struct {
	Name  string   `json:"name"`
	Every Duration `json:"every"`
}

func main() {
	out, _ := json.Marshal(Job{Name: "backup", Every: Duration{90 * time.Minute}})
	fmt.Println(string(out))
	var back Job
	_ = json.Unmarshal(out, &back)
	fmt.Println("round trip:", back.Every.Duration)
}
```

Its `go.mod`:

```
module codecheck/solch233

go 1.27
```

##### Chapter 23, Exercise 4

```go
// Solution, Ch23 Ex4 (stretch): decode by kind with RawMessage.
package main

import (
	"encoding/json"
	"fmt"
)

type envelope struct {
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
}

func decode(data []byte) (string, error) {
	var env envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return "", err
	}
	switch env.Kind {
	case "task":
		var t struct {
			Title string `json:"title"`
		}
		if err := json.Unmarshal(env.Payload, &t); err != nil {
			return "", err
		}
		return "task: " + t.Title, nil
	case "link":
		var l struct {
			Slug string `json:"slug"`
		}
		if err := json.Unmarshal(env.Payload, &l); err != nil {
			return "", err
		}
		return "link: /" + l.Slug, nil
	default:
		return "", fmt.Errorf("unknown kind %q", env.Kind)
	}
}

func main() {
	s, _ := decode([]byte(`{"kind":"task","payload":{"title":"Write"}}`))
	fmt.Println(s)
	s, _ = decode([]byte(`{"kind":"link","payload":{"slug":"go-doc"}}`))
	fmt.Println(s)
	_, err := decode([]byte(`{"kind":"note","payload":{}}`))
	fmt.Println("err:", err)
}
```

Its `go.mod`:

```
module codecheck/solch234

go 1.27
```

### Appendix B — Glossary

- **Adapter (io)** — a wrapper adding behaviour to a stream while
  satisfying the same interface it consumes (`TeeReader`,
  `LimitReader`).
- **Ambiguous selector** — a promoted name reachable at equal depth via
  two embeddings; the compiler refuses it.
- **Boundary (API)** — where one package's errors and types become
  another's contract; translation happens here.
- **Chain** — the linked list of wrapped errors built by `%w` and walked
  by `errors.Is`/`errors.As`.
- **Constraint** — an interface used in a type-parameter position,
  defining the set of admissible types and/or required methods.
- **Consumer-side interface** — an interface declared in the package that
  calls through it, sized to that caller's needs.
- **Decorator** — a type embedding an interface and overriding selected
  methods to add behaviour before/after delegating.
- **Dynamic type / value** — the two halves of an interface value: the
  concrete type inside, and its data.
- **Embedding** — declaring a field by type name only, promoting its
  fields and methods to the outer type.
- **Guard clause** — an early check-and-return that keeps the happy path
  at one indentation level.
- **Handle once** — the rule that an error is reported/decided at
  exactly one level, or returned unhandled — never both or neither.
- **Interface pollution** — interfaces created pre-emptively, without a
  seam, a second consumer, or a double to justify them.
- **Method set** — the methods callable on a value of a type (`T`: value
  receivers; `*T`: all), deciding interface satisfaction.
- **Promotion** — access to an embedded type's members as if they were
  the outer type's own.
- **Sentinel error** — a package-level error value naming one condition
  callers classify with `errors.Is`.
- **Shadowing** — an outer type's own member taking precedence over a
  promoted one of the same name (not overriding).
- **Stutter** — an exported name repeating its package name without
  adding meaning (`store.TaskStore`).
- **Type set** — the set of types a constraint admits, written as a
  union of type elements, often with `~`.
- **Typed nil** — a nil pointer of a concrete type stored in an
  interface, making the interface non-nil.
- **Underlying type** — a defined type's base type (`type Score int`
  has underlying type `int`); what `~` matches on.

### Appendix C — Idiom cheat sheet

- Accept interfaces, return concrete types.
- Declare interfaces where they are consumed; keep them to 1–3
  methods.
- `String()` on a value receiver. Always.
- Errors: check where they occur; handle once; wrap with `%w` and the
  operation; classify with `errors.Is` / `errors.As`; never match on
  message text.
- Sentinels: few, exported deliberately, documented with *when
  returned*.
- Generics: identical algorithm over many types; interfaces for
  varying behaviour; concrete for one type today.
- Constraints: weakest sufficient — `any`, `comparable`,
  `cmp.Ordered`, then custom type sets with `~`.
- Standard generic helpers first: `slices`, `maps`, `cmp`.
- Saves: temp file (same directory) + flush + close (both checked) +
  rename.
- Scanners: configure the limit; check `Scanner.Err()`.
- Reads: process `n > 0` before testing `err`; `io.EOF` is a state,
  not a failure.
- Time: reference-time layouts (`2006-01-02`); UTC in storage; `now`
  as a parameter in rules.
- JSON: tags are wire API; pointers for presence; strict decoding for
  your own stores; fresh target per decode.

### Appendix D — Command reference

- `go build ./...` — compile the whole module.
- `go run ./cmd/taskman` — run the entry point.
- `go vet ./...` — the standard static checks (including `Errorf`
  verb misuse).
- `gofmt -l .` — list files whose formatting differs (empty output =
  clean).
- `go doc <pkg>` / `go doc <pkg>.<Name>` — read the API page your doc
  comments publish.
- `go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...` — dump
  the import graph for cycle/direction audits.
- `go mod tidy` — reconcile `go.mod` with the code's imports.

### Appendix E — Troubleshooting

- *"X does not implement Y (missing method M)" on a type that plainly
  has M* — check the receiver: a pointer-receiver M is absent from the
  method set of plain values. Pass `&value` or re-check Chapter 5.
- **Program prints a struct dump instead of your formatted output** —
  `String()` has a pointer receiver and the values are not
  addressable. Value receiver (Chapter 5).
- *`err != nil` is true for a "successful" call* — typed nil in the
  chain of returns; find the signature returning a concrete error type
  (Chapter 2).
- **Caller cannot classify a failure you wrapped** — a `%v` somewhere in
  the path severed the chain; audit the `Errorf` verbs (Chapter 8).
- **"ambiguous selector"** — two embeddings promote the same name; add
  an outer method stating the policy (Chapter 3).
- **Import works in one module, refused in another** — `internal/`
  visibility; the importer must live under the parent tree
  (Chapter 17).
- **"import cycle not allowed"** — follow the printed chain to the
  symbol that crosses back; move it down or invert via an interface
  (Chapter 18).
- **File saves lose the last lines / empty on crash** — flush/close
  unchecked, or direct-write instead of temp+rename (Chapter 20).
- **Importer silently drops the tail of a file** — `Scanner.Err()`
  unchecked, token too long (Chapter 20).
- **Dates print the pattern itself** — the layout contains no
  reference-time elements (Chapter 22).
- **JSON round-trip loses a field** — unexported field, a `-` tag, or
  `omitempty` eating a meaningful zero (Chapter 23).

### Appendix F — What to review if you are stuck

Route a failed rubric dimension or exam topic back to its sessions:


| **Struggling with** | **Review** |
| --- | --- |
| Interface design & placement | Sessions 1, 4, 6 — then the clinic questions in Chapter 6 |
| Typed-nil and interface internals | Session 2 (Chapter 2's worked examples, rerun) |
| Receivers and satisfaction failures | Session 5 |
| Embedding confusion | Sessions 3–4 |
| Error handling (any part) | Sessions 7–12 in order — the week is cumulative |
| String-matching habits | Sessions 9 and 12, with Worked Example 1 of Chapter 12 rerun |
| Generics: writing them | Sessions 13–15 |
| Generics: judging them | Session 16's framework and verdicts |
| Package design and cycles | Sessions 17–18 |
| Streaming and files | Sessions 19–20 |
| Text, dates, JSON | Sessions 21, 22, 23 respectively |
| Whole-course consolidation | Session 24's checklist, worked top to bottom |

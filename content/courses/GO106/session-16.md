## Chapter 16 — File-based persistence I: the JSON store

**Objectives.** By the end of this session you can define a small persistence interface from the handlers' needs; implement an in-memory store behind it; and wire handlers to the interface so implementations swap without handler changes.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Design the seam from the call sites

An interface in Go is defined by its **consumer**. The handlers need exactly five operations, so the interface has exactly five methods — no speculative `Search`, no `Count`, no options struct "for later":

```go
// ErrNotFound is the sentinel a store returns when an ID does not
// exist. Handlers translate it to a 404 with errors.Is, never by
// string matching.
var ErrNotFound = errors.New("task not found")

// TaskStore is the seam between the HTTP layer and persistence.
// GO201 replaces the file implementation behind this interface with
// PostgreSQL; no handler changes.
type TaskStore interface {
	List(done *bool, limit, offset int) []Task
	Get(id int64) (Task, error)
	Create(title string) (Task, error)
	Update(id int64, title string, done bool) (Task, error)
	Delete(id int64) error
}
```

And the domain type it moves around — the same struct whose tags are the wire format (Chapter 6), now with its creation timestamp:

```go
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}
```

Three properties make this seam load-bearing for the rest of the programme. First, **handlers never name a concrete store**: the `Handlers` struct holds a `TaskStore`, so tests inject a fake (Chapter 5's payoff — the project's handler tests run against a hand-written fake with canned errors) and Chapter 17's file store slots in without a single handler edit. Second, **not-found is a sentinel error**, translated by handlers with `errors.Is` — string-matching error text is how 404s quietly become 500s during refactors. Third, **the seam is the GO201 contract**: the database course replaces the implementation behind exactly this interface, which is why this course can forbid databases without painting itself into a corner.

#### The first implementation: memory

The in-memory store is a mutex-guarded slice with a monotonically increasing ID counter. Two rules carry over from GO105 and matter immediately: every method takes the lock (handlers call concurrently — Chapter 1), and methods return **copies** of tasks, never pointers into the slice, so a caller mutating a returned task cannot corrupt stored state (exercise 3 demonstrates the aliasing bug this prevents). IDs are never reused, even after deletion — a deleted task's ID stays retired, so a stale client reference can never silently land on a different task.

Pagination and filtering live in the store's `List` (they are parameters of the interface) because the store owns the data layout; the handler passes Chapter 9's parsed `done`/`limit`/`offset` through untouched. Notice `done *bool` — the presence distinction from Chapter 9 survives all the way down the stack.

### Worked example 1: a mini store behind the seam

A standalone program defines a small `Store` interface (list/create over strings), an in-memory-plus-file implementation, and HTTP handlers written against the interface only. Real captured behaviour:

```sh
$ curl -s http://localhost:18092/items
null

$ curl -s -i -X POST http://localhost:18092/items -d '{"name":"milk"}'
HTTP/1.1 201 Created
Content-Length: 0

$ curl -s http://localhost:18092/items
["milk"]
```

The initial `null` is deliberate: this example skips the Chapter 6 nil-guard so you can see the raw store behaviour and the contrast with the project's guarded `{"tasks":[]}` response. The lesson is in the handlers' signatures: they mention the interface type only, and swapping the implementation is a one-line change in `main` — which the guided lab now does for real. The full program is short; type it and run the three probes before the lab.


#### Worked example 1 — full listing

```go
// Chapter 16, worked example 1: the store seam in miniature. The
// handler depends on the Store interface only; main wires in the
// file implementation. Swapping implementations is a one-line change
// in main — the handler cannot tell (and GO201 will prove it with
// PostgreSQL behind the same shape of seam).
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

// Store is the seam. Handlers see only this.
type Store interface {
	All() []string
	Add(item string)
}

// FileStore persists items as a JSON array in one file.
type FileStore struct {
	mu    sync.Mutex
	path  string
	items []string
}

func OpenFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.items); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return s, nil
}

func (s *FileStore) All() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.items...)
}

func (s *FileStore) Add(item string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, item)
	data, _ := json.Marshal(s.items)
	_ = os.WriteFile(s.path, data, 0o644) // chapter 17 makes this write atomic
}

func handler(store Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(store.All())
	})
	mux.HandleFunc("POST /items/{item}", func(w http.ResponseWriter, r *http.Request) {
		store.Add(r.PathValue("item"))
		w.WriteHeader(http.StatusCreated)
	})
	return mux
}

func main() {
	store, err := OpenFileStore("items.json")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening on :18092, data file items.json")
	log.Fatal(http.ListenAndServe(":18092", handler(store)))
}
```

### Guided lab: the project's seam

1. Create `internal/tasks/task.go` with `Task`, `ErrNotFound`, and `TaskStore` exactly as above.
2. Implement `memStore` (in `filestore.go`'s future home or a scratch file): mutex, slice, `nextID`, copies out. Wire `Handlers{Store: memStore}` in `main` — the API's behaviour must be identical to last week's probes.
3. Add the fake: a `fakeStore` in `handlers_test.go` implementing the same interface with programmable results; convert at least two existing handler tests to use it, including one that forces a store error and asserts the 500 envelope.


> ***Guided lab.***
>
> Checkpoint: full probe cycle passes against the memory store; handler tests run against the fake with zero HTTP-layer changes; `errors.Is(err, ErrNotFound)` is the only not-found test anywhere in the handlers.


### Practice exercises

1. **(core)** Add `Delete` to a scratch one-resource store-and-handler pair behind an interface, proving the pattern generalises beyond tasks.
2. **(core)** Write the restart-proof thought experiment as a test sketch: which properties must a store satisfy for "create, restart, read" to pass? List them; Chapter 17 implements them.
3. **(core)** Demonstrate copy-on-read: mutate a task returned by `Get`, fetch it again, and show the stored value unchanged. Then remove the copy in a scratch version and record the corruption.
4. **(stretch)** Widen the seam deliberately: add a `Health() error` method to the interface and feel the cost — every implementation and fake must grow it. Write two sentences on when that cost is worth paying (Chapter 18's `/health` revisits this with a narrower answer).

### Common errors and pitfalls

- **Interfaces designed from the implementation** ("the file store can also `Flush` and `Compact`, put them in"). The consumer defines the seam; implementation extras stay on the concrete type.
- **Returning internal references.** A `*Task` pointing into the store's slice is shared mutable state with extra steps. Copies out, always.
- *Not-found as a boolean, or as `(Task, bool)`.* It works until a second failure mode appears; the sentinel error scales, the boolean does not.
- **ID reuse after delete.** Tempting ("keep IDs dense") and wrong: retired IDs are what make stale references fail safe.

### Session summary

The `TaskStore` interface — five methods, a sentinel error, copies in and out — separates everything HTTP from everything storage. Handlers, tests, and the future database all program against the same seam. Chapter 17 gives the seam its real implementation: a file that survives restarts and crashes.


> ***Key points.***
>
> 
> - The consumer defines the interface; five methods because handlers need five.
> - `ErrNotFound` sentinel + `errors.Is` — never string matching.
> - Stores return copies; IDs are never reused.
> - The interface is GO201's contract: PostgreSQL will slot in behind it.
>

## Chapter 17 — File-based persistence II: atomic writes and concurrent access

**Objectives.** By the end of this session you can implement a JSON file store that survives restarts and mid-write crashes; explain the write-temp → fsync → rename protocol and what each step buys; and prove the store's concurrency safety with load tests under the race detector.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### The naive write is a data-loss machine

The obvious persistence — `os.WriteFile(path, data)` on every change — truncates the file and writes the new content. A crash, kill, or power loss **during** that write leaves a truncated, unparseable file: the entire collection, gone, because one save was interrupted. The failure is rare per write and certain over a service's lifetime. The standard cure is atomic replacement:

```go
func (s *FileStore) saveLocked() error {
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	data, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".tasks-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename has succeeded
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil { // fsync: bytes durable, not just buffered
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Rename is atomic on POSIX: readers see the old file or the new
	// one, never a mixture.
	return os.Rename(tmpName, s.path)
}
```

Each step earns its place. Write to a **temporary file in the same directory** (rename across filesystems is not atomic, and often not possible). `Sync()` pushes the bytes to durable storage — without it, a power cut can still lose the "written" data sitting in OS buffers. `Rename` swaps the directory entry atomically: any reader, at any instant, sees a complete old file or a complete new file. The deferred `Remove` cleans up the temp file on every failure path; after a successful rename it harmlessly targets a name that no longer exists.

Two disciplines around the mechanism: the store holds its mutex across mutate-and-save, so the file always reflects a consistent state (saves are serialised — at this scale, correctness beats cleverness); and **save errors propagate**. A create whose save fails must report failure and roll back its in-memory change — the project's `Create` removes the just-added task and returns the error, so memory and disk never claim different truths. An early draft of this very store swallowed save errors with `_ = s.saveLocked()`; it was rewritten during this pack's verification precisely because that line converts disk failures into silent data loss, the one sin this chapter exists to prevent.

#### Load policy: fail loudly

Opening is the mirror discipline. `OpenFileStore` loads the file if it exists; a missing file means a fresh, empty store. A **corrupt** file is a startup error — the program refuses to boot rather than "helpfully" starting empty over the top of someone's data. Data loss should require a human decision, never be a default. `nextID` resumes at max-loaded-ID + 1, preserving Chapter 16's never-reuse rule across restarts.

#### Concurrency: the verifier

The store is a `map` behind a `sync.RWMutex` (reads in parallel, writes exclusive). GO105 gives you the theory; this chapter demands evidence: the full test suite under `go test -race`, plus live parallel load against the running server. The project's verification numbers: 40 concurrent POSTs against the real server returned 40 × 201, the collection held all tasks afterwards, and the race-enabled suite passed clean. A store that survives code review but not `-race` is not done.

### Worked example 1: atomic saves leave no litter

A standalone program saves the same collection three times via the atomic protocol and inspects the directory. Captured output:

```
after save 1: [{"id":1,"title":"save number 1"}]
after save 2: [{"id":1,"title":"save number 2"}]
after save 3: [{"id":1,"title":"save number 3"}]
files in directory: 1 (the data file only — no temp litter)
 - tasks.json
```

And the project end-to-end evidence (verification runs): create tasks, SIGTERM the server, inspect `tasks.json` on disk (complete, valid JSON), restart, list — every task present, and the first new ID after restart continues the sequence rather than colliding.


#### Worked example 1 — full listing

```go
// Chapter 17, worked example 1: atomic save, demonstrated. The
// program performs the write-temp → fsync → rename sequence and then
// re-reads the directory: the data file is complete, and no temp
// files are left behind. The lab contrasts this with os.WriteFile by
// killing a writer mid-save.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// saveAtomic writes data to path atomically. Rename within one
// directory is the atomic step: readers see the old file or the new
// file, never a half-written one. The fsync before rename orders the
// data to disk before the name points at it.
func saveAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*.part")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func main() {
	dir, err := os.MkdirTemp("", "atomic-demo")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tasks.json")

	for i := 1; i <= 3; i++ {
		content := fmt.Sprintf(`[{"id":1,"title":"save number %d"}]`, i)
		if err := saveAtomic(path, []byte(content)); err != nil {
			fmt.Println("save error:", err)
			return
		}
		got, _ := os.ReadFile(path)
		fmt.Printf("after save %d: %s\n", i, got)
	}
	entries, _ := os.ReadDir(dir)
	fmt.Printf("files in directory: %d (the data file only — no temp litter)\n", len(entries))
	for _, e := range entries {
		fmt.Println(" -", e.Name())
	}
}
```

### Guided lab: the file store replaces memory

1. Implement `FileStore` (open/load, `saveLocked`, the five interface methods) in `internal/tasks/filestore.go`.
2. Swap the wiring in `main`: `OpenFileStore` with the configured path; a corrupt-file startup error must print clearly and exit non-zero — test that by writing garbage into a copy of the data file.
3. The kill test: start the server, create tasks, send SIGKILL (not SIGTERM — no cleanup runs) mid-activity, restart, and verify every acknowledged create is present.


> ***Guided lab.***
>
> Checkpoint: kill test passes; corrupt file refuses startup with a clear error; `go test -race ./...` green; milestone M3 complete — persistent, structured, middleware-wrapped service.


### Practice exercises

1. **(core)** Corrupt the data file three ways (truncate mid-JSON, replace with `[]`, replace with valid JSON of the wrong shape) and record the store's behaviour for each. Which are startup errors, which load cleanly, and is each verdict right?
2. **(core)** Write a test that hammers `Create` from 16 goroutines × 25 calls under `-race`, then asserts exactly 400 tasks with unique IDs 1..400.
3. **(core)** Run 100 consecutive saves and assert the directory holds exactly one file afterwards. (This catches the missing temp-cleanup path.)
4. **(stretch)** Simulate the naive-write failure: a program that truncates-and-writes in a loop while a second process repeatedly reads and parses the file; count parse failures over a fixed run. Compare with the atomic version's count (zero). Record both numbers.

### Common errors and pitfalls

- **Temp file in a different directory** (for example `/tmp`) than the target. Rename across filesystems copies or fails; atomicity is gone either way. Same directory, always.
- *Skipping `Sync()`.* The write "succeeded" — into a buffer. Durability claims require fsync before the rename.
- **Swallowing save errors.** `_ = save()` makes the API lie: 201 for a task that does not exist on disk. Propagate, roll back, report.
- **Starting empty over a corrupt file.** The most destructive default in this space. Refuse to boot; let a human decide.

### Session summary

Crash-safe persistence is a protocol, not a hope: write-temp in the same directory, fsync, atomic rename, errors propagated with rollback, corrupt files refusing startup. The mutex-plus-map store behind the Chapter 16 interface passes the race detector and parallel load — evidence, not assertion.


> ***Key points.***
>
> 
> - Atomic replacement: temp (same dir) → write → `Sync()` → close → `Rename`.
> - Save failure = operation failure, with in-memory rollback. Never `_ = save()`.
> - Corrupt file at open = startup error. Missing file = fresh store. The difference is the whole policy.
> - `-race` plus parallel load is the definition of "the store is safe".
>

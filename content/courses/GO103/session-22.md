## Chapter 22 — The time package

**Objectives.** By the end of this session you can: format and parse times
with the reference-time layout system — and diagnose the pattern trap
that silently misprints; compute with `time.Duration` as arithmetic;
handle locations by the store-UTC/display-local rule; extract typed
parse failures; and reason about wall-clock versus monotonic readings
when comparing times.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Layouts by example: the reference time is the pattern language

Go formats times by **showing the reference time in the shape you want**:
`Mon Jan 2 15:04:05 2006` (memorable as 01/02 03:04:05 PM '06 — each
element is a position in that date). A layout is a picture containing
the reference components: `2006` the year, `01` the month, `02` the
day, `15` the 24-hour, `04` the minute, `05` the second, `Jan` the
month name, `Mon` the weekday, `3:04pm` the 12-hour form.

The trap, and it catches every newcomer exactly once, is importing
pattern habits from other languages: `YYYY-MM-DD` contains **none** of
the reference elements, so `Format` passes it through literally —
printing `YYYY-MM-DD` for every date, forever, with no error anywhere.
`time.Parse` is the mirror: the same layout language, and mismatches
produce a typed `*time.ParseError` naming the exact layout element and
value element that disagreed — `errors.As` territory (Worked Example 1
extracts one). Discipline: layouts are constants in your code, never
typed from muscle memory of another language, and always verified
against a known date whose expected output you can eyeball (the lab's
test matrix exists for exactly this).

#### Time, Duration, and the two clocks

`time.Time` is an instant: a wall-clock reading plus, for values from
`time.Now()`, a **monotonic** reading used internally so that `Sub` and
comparisons are immune to wall-clock adjustments (NTP steps, manual
changes). Facts that organise competent use:

- *`Sub` prefers the monotonic reading* when both operands carry one;
  results stay true even if the wall clock jumped mid-measurement.
- **Stripping happens on purpose:** `Round(0)`/`Truncate(0)` and most
  formatting/serialising remove the monotonic part; a time loaded from
  a file has none. Comparing a stripped time with an unstripped one is
  still well-defined for instants (`Equal` handles it), but the
  monotonic guarantee is gone — Exercise 4 demonstrates.
- *`time.Duration` is an int64 of nanoseconds* with a humane string
  form (`48h0m0s`) and parsing (`time.ParseDuration("1h30m")`).
  Arithmetic is ordinary integer arithmetic scaled: deadlines are
  **values you compute** (`t.Add(48 * time.Hour)`), not machinery —
  timers and tickers belong to later courses and are deliberately
  absent here.
- **Calendar vs clock arithmetic differ:** `AddDate(0, 0, 1)` does
  calendar days (correct across DST transitions for "tomorrow, same
  time of day"); `Add(24 * time.Hour)` does elapsed hours (an hour
  off, local-time, across a spring-forward). Exercise 2 makes the
  difference deterministic and visible.

#### Locations: store UTC, display local

A `time.Time` carries its location. The production rule for backend
work: *store and compare in UTC; convert to a user's location only at
display.* `time.LoadLocation("Europe/London")` loads IANA zone data;
`t.In(loc)` converts for presentation. Storing local times in a
database is the classic slow-motion incident (whose local? what happens
at the autumn overlap when 01:30 happens twice?). Parse user input in
the user's zone explicitly, convert to UTC immediately, and let the
ambiguity live at the boundary where a human can resolve it.

### Worked example 1 — layouts, the trap, and typed parse errors

```go
// Chapter 22, Example 1: Go formats times by example. The layout is a
// picture of the reference time "Mon Jan 2 15:04:05 2006" — patterns
// borrowed from other languages do not error; they silently misprint.
package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, 11, 9, 14, 30, 0, 0, time.UTC)

	fmt.Println("reference layout:", t.Format("2006-01-02 15:04"))
	fmt.Println("human layout:   ", t.Format("Mon 2 Jan 2006, 3:04pm"))

	// The classic trap: strftime-style patterns are not errors. None
	// of "YYYY", "MM", "DD" are reference-time elements (the month
	// element is "01" or "Jan"), so the string passes through
	// unchanged — wrong output, no complaint.
	fmt.Println("pattern trap:   ", t.Format("YYYY-MM-DD"))

	// Parsing is the mirror image, with typed failures.
	d, err := time.Parse("2006-01-02", "2026-11-20")
	fmt.Println("parsed:", d.Format("2006-01-02"), "| err:", err)

	_, err = time.Parse("2006-01-02", "20/11/2026")
	fmt.Println("bad parse err:", err)
	var pe *time.ParseError
	if errors.As(err, &pe) {
		fmt.Println("ParseError: layout element", q(pe.LayoutElem), "value element", q(pe.ValueElem))
	}

	// Durations are arithmetic citizens.
	deadline := t.Add(48 * time.Hour)
	fmt.Println("48h later:", deadline.Format("2006-01-02 15:04"))
	fmt.Println("difference:", deadline.Sub(t))
}

// q quotes a string for display.
func q(s string) string { return fmt.Sprintf("%q", s) }
```

Output:

```
reference layout: 2026-11-09 14:30
human layout:    Mon 9 Nov 2026, 2:30pm
pattern trap:    YYYY-MM-DD
parsed: 2026-11-20 | err: <nil>
bad parse err: parsing time "20/11/2026" as "2006-01-02": cannot parse "20/11/2026" as "2006"
ParseError: layout element "2006" value element "20/11/2026"
48h later: 2026-11-11 14:30
difference: 48h0m0s
```

Every line is a lesson. The human layout shows the reference elements
doing layout work (`Mon`, `2`, `Jan`, `3:04pm` each pulling their
component). The trap line prints its pattern **unchanged** — Format
found nothing to substitute. And the ParseError names the collision
precisely: the layout expected a four-digit year (`2006`) where the
value offered `20/11/2026`. When a user's date "won't parse", this
extraction is how you turn a shrug into a field-specific message.

### Worked example 2 — due dates, done with calendar discipline

```go
// Chapter 22, Example 2: due-date arithmetic on a fixed "now", so the
// table is deterministic. All comparisons use calendar days, not raw
// timestamps — a task due today is not overdue at 09:00.
package main

import (
	"fmt"
	"time"
)

type Task struct {
	Title string
	Done  bool
	Due   *time.Time
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func (t Task) Overdue(now time.Time) bool {
	if t.Done || t.Due == nil {
		return false
	}
	return startOfDay(*t.Due).Before(startOfDay(now))
}

func (t Task) DueWithin(now time.Time, d time.Duration) bool {
	if t.Due == nil {
		return false
	}
	today := startOfDay(now)
	return !startOfDay(*t.Due).Before(today) && !startOfDay(*t.Due).After(today.Add(d))
}

func date(y int, m time.Month, d int) *time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func main() {
	now := time.Date(2026, 11, 9, 9, 0, 0, 0, time.UTC)
	tasks := []Task{
		{Title: "Book flights", Due: date(2026, 11, 1)},
		{Title: "Write the GO103 pack", Due: date(2026, 11, 9)},
		{Title: "Review pull requests", Due: date(2026, 11, 15)},
		{Title: "Renew passport", Due: date(2027, 1, 20)},
		{Title: "Someday: learn piano"},
		{Title: "Old finished task", Done: true, Due: date(2026, 10, 1)},
	}
	for _, t := range tasks {
		fmt.Printf("%-22s overdue=%-5v dueWithin7d=%v\n",
			t.Title, t.Overdue(now), t.DueWithin(now, 7*24*time.Hour))
	}
}
```

Output:

```
Book flights           overdue=true  dueWithin7d=false
Write the GO103 pack   overdue=false dueWithin7d=true
Review pull requests   overdue=false dueWithin7d=true
Renew passport         overdue=false dueWithin7d=false
Someday: learn piano   overdue=false dueWithin7d=false
Old finished task      overdue=false dueWithin7d=false
```

Two disciplines are on display in that table. *Start-of-day
normalisation**: overdue compares **dates*, so a task due today at a
`now` of 09:00 is not falsely overdue — raw timestamp comparison would
make the answer depend on the hour the due date happened to be
recorded with, an unanswerable policy. And **nil means "no due date"**:
the pointer field distinguishes "undated" (Someday) from a zero time,
and done tasks cannot be overdue however old they are — the
presence-detection pattern Chapter 23 formalises for JSON. The fixed
`now` makes the whole table deterministic: time-dependent logic is
testable exactly when "now" arrives as a **parameter**, never read from
the wall inside the rule — remember this when GO104 tests time.

### Guided lab — the due-date feature

1. Add due dates to the task manager: parse user input in two accepted
   layouts (`2006-01-02` and one friendlier form), rejecting the rest
   with `ValidationError`s that name the accepted formats.
2. Store as `time.Time` (UTC); compute overdue status and a
   "due within 7 days" filter using `Duration` arithmetic and
   start-of-day normalisation.
3. Render dates in a display layout in the list view.
4. Verify against a printed test matrix: fixed `now`, a row per edge
   (overdue, today, within window, beyond, undated, done).


> ***Guided lab.***
>
> 
>   Parse failures classify through the error vocabulary; the matrix
>   output matches the hand-computed table line for line; and no layout
>   string in the feature comes from another language's habits.
> 


### Practice exercises

1. **(core)** Accept two layouts at one boundary: parse a due-date
   string trying `2006-01-02` then `02 Jan 2006`, classifying total
   failure once as a `ValidationError` naming both accepted formats.
2. **(core)** Show calendar versus clock arithmetic: with a fixed zone
   and a spring-forward date, print `AddDate(0,0,1)` and
   `Add(24*time.Hour)` results and explain the one-hour difference in
   a comment.
3. **(core)** Durations round-trip: parse `"1h30m"`, add 45 minutes,
   print the result in `Duration`'s own string form, and format the
   same span as a decimal-hours figure.
4. **(stretch)** Demonstrate the monotonic guarantee: take two `Now()`
   readings around a short sleep, show `Sub` is sane, then strip the
   monotonic part with `Round(0)` and state — in a comment — which
   guarantees the stripped values no longer carry.

### Common errors and pitfalls

- **Pattern-dialect layouts.** `YYYY`, `MM`, `DD`, `%Y-%m-%d` — all pass
  through literally, all silently. If a date prints the same for two
  different inputs, your layout is a caption, not a format.
- **Comparing raw timestamps for date questions.** "Overdue" is a
  calendar question; answer it at day granularity, deliberately.
- **Storing local times.** UTC in storage, zones at the edges, or an
  appointment with the autumn-overlap incident in your future.
- *Reading `time.Now()` inside business rules.* Rules take `now` as a
  parameter; the wall is read once, at the boundary. Testability is
  the immediate reward.
- **Durations in the wrong unit by heart.** `time.Sleep(5)` sleeps 5
  **nanoseconds** — untyped constants carry no unit. Durations are
  written `5 * time.Second`, always with the unit visible.


> ***Watch out.***
>
> 
>   `time.Parse` on a layout **without** a zone produces UTC; `ParseInLocation`
>   exists because users mean their own zone. Parsing a London user's
>   "09:00" as UTC is a one-hour bug that survives until the clocks
>   change — decide the zone at the boundary, in writing.
> 


### Summary

Reference-time layouts are a picture language: powerful, literal, and
unforgiving of imported habits. Durations are arithmetic; deadlines
are values; locations are a boundary concern with UTC at the core;
and "now" is a parameter wherever a rule depends on it. Tomorrow these
dates meet JSON — where the project's own date type gets its custom
marshalling.


> ***Key points.***
>
> 
>   - Layout = the reference time `Mon Jan 2 15:04:05 2006`, arranged.
>     No element, no substitution, no error.
>   - `*time.ParseError` via `errors.As` names the clashing elements.
>   - `AddDate` for calendar steps; `Add(Duration)` for elapsed time.
>   - Store UTC; convert with `In(loc)` for display only.
>   - Monotonic readings make `Sub` jump-proof; `Round(0)` strips them.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself).

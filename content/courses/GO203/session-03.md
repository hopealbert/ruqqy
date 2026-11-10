## Chapter 3 — Package design: cohesion, naming, and import cycles

**Objectives.** Split and merge packages by cohesion; name packages by what they provide; resolve import cycles by restructuring rather than by hiding them.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: the package is Go's real unit of design

Go has no classes, no modules-within-modules, no visibility spectrum between exported and unexported. What it has is the package: the unit of compilation, of namespacing, of reuse — and, as Chapter 2 showed, the only boundary the compiler will enforce for you beyond `internal/`. Getting package design right is most of what "architecture" means at Go scale.

**Cohesion first.** A package is cohesive when its contents change together for the same reason and its responsibility fits one sentence. The practical test is the change-scatter from Chapter 1: if a single feature routinely forces edits in two packages, they may be one package split wrongly; if a package is touched by every unrelated feature, it is several packages merged wrongly. Package **by feature** (everything about orders in one place) composes with package **by role** (domain, adapters) the way this course uses it: the top-level split is by role — because dependency direction is the property we most need to protect — and inside each role, code groups by feature (`domain/order`, `domain/product`).

**Naming discipline.** A package name is repeated at every call site: `order.NewOrder`, `pricing.NetPrice`. So: short, lowercase, one word where possible; name what the package **provides**, not what it contains (`order`, not `orderutils` or `models`); and never stutter — `order.OrderService` reads as `order.Order...` twice and signals that the type is doing the naming work the package should have done. If you find yourself wanting `util`, `common`, `helpers` or `misc`, you have an unnamed concept; the correct move is to find its name, not to bless the junk drawer.

**Size.** A package of one tiny file per type — the Java one-class-per-file reflex — fragments a concept across a dozen import lines. A single `internal` blob of 15,000 lines hides every boundary inside it. Go idiom sits between: a package is as large as its one-sentence description honestly covers, and files inside it group by topic for the reader's sake only.

**Import cycles are design feedback.** Go forbids import cycles outright. When the compiler reports one, it is telling you that two packages each believe the other is lower-level — a contradiction in the design, not an inconvenience in the tooling. The worst responses hide the cycle: dumping both packages into one, moving shared types into a third `common` package that everything imports (the junk drawer again, now load-bearing), or passing `interface{}`-shaped values around to dodge the import. The good responses restructure: one of the two "needs" is usually a convenience that can be inverted (the lower package stops calling up; the upper package does the composition), or a genuinely shared concept deserves its own small package with dependencies pointing **into** it from both sides.

### Worked example: a cycle, and its honest repair

Two small packages, each reaching for the other. `orders` wants prices; `pricing` wants to offer a whole-order total:

```go
// Package orders needs a price for each line, so it imports pricing.
package orders

import "codecheck/ch03cycle/pricing"

type Line struct {
	SKU string
	Qty int
}

func (l Line) Total() int {
	return pricing.NetPrice(l.SKU) * l.Qty
}
```

```go
// Package pricing wants to offer "price this whole order", so it
// imports orders. The two packages now need each other.
package pricing

import "codecheck/ch03cycle/orders"

var net = map[string]int{"MUG-001": 1250}

func NetPrice(sku string) int { return net[sku] }

func OrderTotal(lines []orders.Line) int {
	total := 0
	for _, l := range lines {
		total += l.Total()
	}
	return total
}
```

Drawn as an import graph, the problem is visible before the compiler speaks — two arrows forming a loop:

```text
BEFORE (does not compile)

    orders ──────imports──────▶ pricing
      ▲                           │
      └────────imports────────────┘
        pricing.OrderTotal takes []orders.Line

AFTER (the repair below)

    orders ──────imports──────▶ pricing
                                  imports: (nothing of ours)
        orders composes: a line total is pricing.NetPrice × qty,
        computed where lines live
```

A cycle in the graph is never a local accident; it means at least one package is answering a question that belongs to the other. Here `pricing` had taken on whole-order composition — `orders`' question — and the loop is the graph reporting that confusion.

The compiler's verdict, verbatim:

```text
package codecheck/ch03cycle/orders
	imports codecheck/ch03cycle/pricing from orders.go
	imports codecheck/ch03cycle/orders from pricing.go: import cycle not allowed
```

Notice what the design is actually confused about. `pricing`'s core job is one question — the net price of a SKU — and it needs nothing from `orders`. The whole-order total was a convenience that dragged `orders` into `pricing`'s imports. The repair: `pricing` goes back to its one question, and **composition moves up** into `orders`, which legitimately knows what a line is:

```go
// Package pricing answers one question: the net price of a SKU.
// It imports nothing from the rest of the service.
package pricing

var net = map[string]int{"MUG-001": 1250, "TEA-250": 875}

func NetPrice(sku string) (int, bool) {
	p, ok := net[sku]
	return p, ok
}
```

```go
// Package orders owns order lines. It uses pricing; pricing never
// uses it. The dependency arrow points one way, and the compiler
// is satisfied because the design is.
package orders

import (
	"fmt"

	"codecheck/ch03fixed/pricing"
)

type Line struct {
	SKU string
	Qty int
}

func (l Line) Total() (int, error) {
	p, ok := pricing.NetPrice(l.SKU)
	if !ok {
		return 0, fmt.Errorf("no price for sku %q", l.SKU)
	}
	return p * l.Qty, nil
}

func OrderTotal(lines []Line) (int, error) {
	total := 0
	for _, l := range lines {
		t, err := l.Total()
		if err != nil {
			return 0, err
		}
		total += t
	}
	return total, nil
}
```

Two honest side-effects of the repair, both worth more than the cycle fix itself. First, `NetPrice` now reports a missing SKU with its second return value instead of silently pricing an unknown product at 0 — the cycle was masking a latent bug. Second, `OrderTotal` moved to the package that owns the concept "order total". The cycle was never about imports; it was about a function living in the wrong home.

```text
$ go test ./...
ok  	codecheck/ch03fixed/orders	0.096s
?   	codecheck/ch03fixed/pricing	[no test files]
```

### Guided lab: untangle the snapshot

Your tutor provides a tangled snapshot of an order service: packages split by technical noun (`models`, `helpers`, `dbstuff`), two import cycles, and at least one stuttering name.

+ Draw the snapshot's import graph as given. Mark the cycles.
+ For each cycle, write one sentence identifying which "need" is the convenience and which is real — before touching code.
+ Refactor to feature-coherent packages: split and merge by cohesion, rename packages for what they provide, and repair both cycles by restructuring (inversion or a genuinely shared concept), never by merging the two parties into one package.
+ Draw the after graph. For each cycle fix, write a one-paragraph justification: what moved, why there, and what the fix revealed about the design.


> ***Guided lab.***
>
> 
> The snapshot builds, its tests pass, both graphs are drawn, and neither cycle fix is "put it in `common`". If you used a third package, its description is one sentence long and both arrows point into it.
> 


### Practice exercises

+ **(core)** Rename these packages for what they provide, and justify each rename in a line: `orderutils`, `dbhelpers`, `models2`, `httphandlersandmiddleware`. If any name turns out to be fine as-is, say why.
+ **(core)** Take one package from your capstone whose description needs the word "and". Propose the split: the two one-sentence packages it becomes, and which existing files go where. Note any import cycle your split would create and how you would repair it.
+ **(stretch)** The `common`-package temptation: find a real codebase (yours or open source) with a `util`/`common`/`shared` package. List its contents and sort them into "genuinely shared concept that deserves a named package" versus "junk drawer". Estimate what fraction is drawer.

### Common errors and pitfalls

- **Hiding a cycle by merging.** Joining the two packages compiles, and destroys the information the cycle was giving you: there were two concepts, and now they are fused forever.
- **The shared-types junk drawer.** Moving the colliding types into `types` or `common` creates a package everything imports and nothing owns. Shared **concepts** earn packages; shared **types** usually just need a better home in one of the two parties.
- **Stutter and noun-soup names.** `order.OrderService`, `pricing.PricingManager`: the repetition is the compiler of your naming laziness, printed at every call site.
- **One type per package.** Twelve packages with one file each is not granularity; it is fragmentation. The reader pays an import hop per idea.

### Session summary


> ***Key points.***
>
> 
> - The package is Go's unit of design: cohesion (one sentence, one reason to change) is the criterion for splits and merges.
> - Name packages for what they provide; short, lowercase, no stutter, no `util`/`common` junk drawers.
> - Import cycles are contradictions in the design. Repair them by inverting the false dependency or promoting a genuine shared concept — never by hiding them.
> - A cycle fix often exposes a second defect the cycle was masking (here: unknown SKUs silently priced at 0).
> 


### Recommended videos

- **GopherCon 2018: Kat Zien — How Do You Structure Your Go Apps** — Kat Zien (Gopher Academy), 46 min. [youtube.com/watch?v=oL6JBUk6tj0](https://www.youtube.com/watch?v=oL6JBUk6tj0) — Watch the segment on growing from flat to grouped structures: the criteria are the codebase's own pain points, not a template.
- **10 Tips to Keep Your Software Simple** — ArjanCodes, ≈21 min. [youtube.com/watch?v=0U-RwnWaFIM](https://www.youtube.com/watch?v=0U-RwnWaFIM) — Watch tip 9 (14:52) on module structure for the cross-language version of this chapter's cohesion argument.

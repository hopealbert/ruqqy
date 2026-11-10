## Chapter 20 — Keeping the architecture honest: fitness functions

**Objectives.** Encode the course's dependency rules as executable checks; wire them into the lint setup from GO104; choose enforcement proportionate to a one-binary service.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: architecture decays by default; make the rules executable

Every boundary built in this course is one deadline away from erosion. Not through malice — through the ordinary physics of maintenance: a developer under time pressure needs one value from the database inside the domain, adds one import, and the dependency rule has its first exception. Exceptions compound socially ("there's already one in `order.go`") faster than they compound technically. Documentation does not stop this; documents are not consulted at the moment of the shortcut, and code review catches it only when a reviewer remembers the rule **and** is willing to spend social capital on it. The mechanism that works is the one that runs on every build: **fitness functions** — executable checks that encode architectural properties and fail the build when the property stops holding.

In Go, the honest implementation is unglamorous: a test that walks `go list -json` output and fails on forbidden imports. There is no architecture-test framework for Go, and none is needed — the check is a page of code the team owns and understands, and it runs inside the ordinary `go test ./...` that CI already executes. A second, complementary layer is `depguard` rules in the golangci-lint configuration from GO104: same rules, enforced at lint time, earlier in the developer's loop. Two mechanisms, one rule set — the rules themselves must be identical, or the team learns to satisfy whichever is weaker.

Proportionality matters as much as mechanism. Enforcement has a cost side: a rule that is **wrong** — that forbids something the design legitimately needs — becomes an obstacle course developers route around, and routed-around rules teach contempt for all rules. So every encoded rule must trace back to a decision: the allowed-imports table of Chapter 6, which traces to the dependency rule of Chapter 4, which will be recorded as ADR-001 in Chapter 22. A rule without a decision behind it does not get encoded. For a one-binary service, the rule set is small on purpose — the nine rows of the worked example are the whole constitution, not the first page of one.

### Worked example: the dependency-rule test, and its violation experiment

The fitness function, complete (`internal/archtest/arch_test.go`):

```go
// Package archtest encodes the service's dependency rules as an
// executable check (Chapter 20). It walks the module's import graph
// with `go list` and fails if a forbidden import appears. No
// framework: the rules are few, and the team owns every line.
package archtest

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

type pkg struct {
	ImportPath string
	Imports    []string
}

// rules maps a package prefix to the import prefixes it must never use.
var rules = []struct {
	pkgPrefix       string
	forbiddenPrefix string
	reason          string
}{
	{"orders/internal/domain", "orders/internal/adapters",
		"the domain must not import adapters (dependency rule, ADR-001)"},
	{"orders/internal/domain", "github.com/jackc",
		"the domain must not import the database driver"},
	{"orders/internal/domain", "github.com/gin-gonic",
		"the domain must not import the web framework"},
	{"orders/internal/app", "orders/internal/adapters",
		"application services declare ports; only main wires adapters"},
	{"orders/internal/app", "github.com/jackc",
		"application services must not import the database driver"},
	{"orders/internal/adapters/httpapi", "github.com/jackc",
		"the HTTP adapter must not import the database driver"},
	{"orders/internal/adapters/httpapi", "orders/internal/adapters/postgres",
		"adapters must not import each other"},
	{"orders/internal/adapters/postgres", "github.com/gin-gonic",
		"the PostgreSQL adapter must not import the web framework"},
	{"orders/internal/adapters/postgres", "orders/internal/adapters/httpapi",
		"adapters must not import each other"},
}

func TestDependencyRules(t *testing.T) {
	cmd := exec.Command("go", "list", "-json", "orders/...")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var p pkg
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		for _, rule := range rules {
			if !strings.HasPrefix(p.ImportPath, rule.pkgPrefix) {
				continue
			}
			for _, imp := range p.Imports {
				if strings.HasPrefix(imp, rule.forbiddenPrefix) {
					t.Errorf("%s imports %s — forbidden: %s",
						p.ImportPath, imp, rule.reason)
				}
			}
		}
	}
}
```

Design notes: each rule carries its **reason**, printed in the failure message — a failing developer learns what the rule protects at the moment they trip it, which is the entire pedagogical point. Prefix matching keeps the table declarative; `Imports` (direct imports only) is the right granularity, since a transitive dependency through a legal intermediary is the intermediary's business. The test shells out to `go list`, so it takes ~1.4 s — the slowest "unit" test in the suite, correctly placed in its own package where nobody mistakes it for a domain test.

This is the raw material the test consumes — the real `go list -json` record for the domain's order package, trimmed to the fields that matter:

```json
{
	"ImportPath": "orders/internal/domain/order",
	"Name": "order",
	"Doc": "Package order is the domain core for order placement.",
	"GoFiles": [
		"money.go",
		"order.go",
		"types.go"
	],
	"Imports": [
		"errors",
		"fmt",
		"strings"
	]
}
```

Three imports, all standard library — the dependency rule for the domain, satisfied, visible in one field of one record. The fitness function is nothing more than this output, read programmatically for every package and checked against the rule table: no graph database, no architecture tool, just the build system's own account of the code. When a violation appears, it appears in the same field — which is why the failure message below can name the offending import exactly.

The clean run, and then the experiment the lab requires — a deliberate violation, injected by adding a pgx import to the domain package:

```text
=== RUN   TestDependencyRules
--- PASS: TestDependencyRules (1.35s)
PASS
ok  	orders/internal/archtest	1.392s
```

```text
--- FAIL: TestDependencyRules (1.70s)
    arch_test.go:63: orders/internal/domain/order imports github.com/jackc/pgx/v5 — forbidden: the domain must not import the database driver
FAIL
FAIL	orders/internal/archtest	1.720s
```

Violation reverted, the suite returns to green (`ok orders/internal/archtest 1.660s` in the restore run). The failure message is the deliverable's centre: package, import, rule, reason — precise enough to act on without opening the test.

The matching `depguard` configuration, for the golangci-lint setup from GO104:

```yaml
linter:
  disable: true
linters-settings:
  depguard:
    rules:
      domain:
        files:
          - "**/internal/domain/**"
        deny:
          - pkg: "github.com/jackc/pgx/v5"
            desc: "the domain must not import the database driver"
          - pkg: "github.com/gin-gonic/gin"
            desc: "the domain must not import the web framework"
```

An honesty note, in the spirit this course keeps demanding: during this pack's production, the fitness function was executed end-to-end — clean pass, violation failure, restore pass, outputs above. The depguard configuration is provided as configuration for the learner's golangci-lint (installed in GO104); a standalone depguard invocation in the production environment failed on command-line usage and is **not** counted as executed here. Wire it into your lint run in the lab and record its behaviour in your own environment — the rule duplication is the point, and its verification belongs to your setup.

### Guided lab: encode your rules, then break one on purpose

+ Write the dependency-rule test for your capstone from your Chapter 6 allowed-imports table: every "must never import" cell becomes a rule row with its reason.
+ Add the matching `depguard` rules to your golangci-lint configuration; run the lint and the test on the clean codebase — both green.
+ The deliberate-violation experiment: introduce one forbidden import (the domain importing your driver is the canonical choice). Record both checks failing, with messages. Revert; record both green.
+ File the experiment record (commands, outputs, timestamps) in the capstone docs — Chapter 24's verification and the Week 26 defence will ask for it.
+ Audit your rule set against Chapter 22's coming ADRs: any rule that cannot name its decision gets a decision written or gets deleted.


> ***Guided lab.***
>
> 
> Fitness function and lint configuration are green on the real codebase; the violation experiment is recorded with both failures and the restore; every rule traces to a decision.
> 


### Practice exercises

+ **(core)** A proposed new rule: "the domain must not import `time`." Evaluate it against Chapter 4's reasoning and this chapter's traceability test. Encode it or reject it, with the argument written in ADR style.
+ **(core)** Your fitness function shells to `go list`. It now runs in CI but a teammate's editor-integrated test runner skips it as "slow". Decide the test's placement (separate package? build tag? CI-only job?) weighing failure latency against the chance a violation merges unnoticed.
+ **(stretch)** Generalise the fitness function into a small reusable module with its own tests (the outline's stretch): rules as data, a runner over `go list` output, usable by the other Semester 2 services. Publish it as its own module and note what the extraction cost compared with the inline version.

### Common errors and pitfalls

- **Rules nobody can trace.** A fitness failure that reads like a lint superstition ("forbidden import") teaches evasion. Every rule carries its reason and its ADR.
- **Testing the graph you wish you had.** Encoding rules for packages that do not exist yet ("future billing service must not…") is speculative enforcement — Chapter 9's premature port in test form.
- **Two mechanisms, diverging rules.** If depguard forbids what the test allows, developers satisfy the weaker and cite it. One rule set, two expressions, reviewed together.
- **Failing late.** A fitness function that only runs nightly is archaeology. It belongs in `go test ./...`, in the loop developers actually run.

### Session summary


> ***Key points.***
>
> 
> - Architecture decays by default; documentation and review alone do not hold boundaries. Executable fitness functions do, on every build.
> - In Go the mechanism is a test over `go list -json` — a page of owned code, no framework — doubled by depguard rules in golangci-lint expressing the identical rule set.
> - Every encoded rule traces to a recorded decision and carries its reason into the failure message.
> - The deliberate-violation experiment is part of the deliverable: a check never seen failing is a check nobody trusts.
> 


### Recommended videos

- **Generate ADRs with GitHub Copilot Instruction Files (.md)** — channel not named on the video page, duration not displayed. [youtube.com/watch?v=LSIzZKna2oE](https://www.youtube.com/watch?v=LSIzZKna2oE) — Watch the segment on fitness functions validating architectural decisions (ignore the Copilot framing): rules as executable companions to recorded decisions is exactly this chapter, and it previews Chapter 22.
- **Uncoupling • Michael Nygard • GOTO 2018** — Michael Nygard (GOTO Conferences), duration not displayed on the video page. [youtube.com/watch?v=esm-1QXtA2Q](https://www.youtube.com/watch?v=esm-1QXtA2Q) — Watch for coupling as something that creeps back through ordinary change, which is the decay this chapter's checks exist to catch.

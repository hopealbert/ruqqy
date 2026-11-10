## Session 9 — Configuration Management: Environment-Supplied Config in Practice

**Session 9 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can supply one application's configuration entirely from its environment — validated, fail-fast, documented — and run the identical artefact in three environments with no rebuild and no image change.

### Theory: the artefact is frozen; the environment speaks

The twelve-factor app (the classic formulation this course follows; its Factor III is literally titled **Config**) draws the line this whole week stands on: **configuration is everything that varies between deployments** — database addresses, credentials, feature toggles, log verbosity — and it belongs in the environment, never in the code or the image. The reason is Session 11 stated early: if configuration is baked into the artefact, then each environment needs its own artefact, testing certifies a binary production never runs, and promotion becomes recompilation. One image, many environments, supplied configuration — that is the architecture. This session builds the supplying mechanism; Session 10 separates out the subset of configuration that is **secret** and gives it stricter handling.

Four rules organise the mechanism:

+ **Sources and precedence are explicit.** This course's order: a value may come from a file (for secrets, Session 10), an environment variable, or a coded default — in that priority — and the loader's code is the one place the order is defined. GO203 taught application-level config design; here the concern is the **operational supply**: who sets each variable, where, per environment.
+ **Names are an interface.** `DATABASE_URL`, `REDIS_ADDR`, `APP_ENV`, `ADDR`: SCREAMING_SNAKE, one canonical name per setting, documented in the configuration reference (the session's deliverable) with purpose, default, and whether it is secret. A setting with two names, or a name with two meanings, is an incident in waiting.
+ **Validation happens at startup, and failure is refusal.** Bad configuration discovered at boot is a deployment event; bad configuration discovered at 3 a.m. by the first request that touches it is an outage. The loader validates **everything** up front, reports **every** problem at once (an operator fixing one error at a time through three restarts will forgive you nothing), and exits non-zero. Session 6's "missing env" broken container was this system working exactly as designed.
+ **The boot summary is evidence — redacted.** On successful load, the service logs its effective configuration: addresses, environment name, versions — with secret material masked. When an operator asks "what is it actually running with?", the log's first line answers. With the password in it, that answer would be a leak; Session 10 audits precisely that failure, so the redaction is built now, deliberately.

#### Which settings are configuration at all?

The line drawn this session (and policed next): a **secret** is a value whose disclosure grants access — passwords, tokens, keys, full connection URLs that embed passwords. Everything else — ports, hostnames, pool sizes, environment names — is configuration, safe to log and to commit in per-environment files. The drawing matters because the handlings differ: configuration may live in git (per environment, reviewable); secrets may not. `DATABASE_URL` sits on the boundary and this course treats the URL as a secret because it embeds the password; the redacted boot summary shows its shape (`postgres://user:***@host:5432/db`) — enough to debug with, nothing to steal.

### Worked example: the loader, run three ways

The pack's standalone configuration demo — the same pattern ordersvc's loader implements, isolated so every line is visible:

```go
// Command configdemo shows environment-supplied configuration with
// fail-fast validation and a boot summary that redacts secrets.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type config struct {
	Addr        string
	DatabaseURL string // secret
	AppEnv      string
	MaxConns    int
}

func load(getenv func(string) string) (config, error) {
	cfg := config{
		Addr:        getenv("ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
		AppEnv:      getenv("APP_ENV"),
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "dev"
	}
	var problems []string
	if cfg.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}
	switch cfg.AppEnv {
	case "dev", "staging", "prod":
	default:
		problems = append(problems, "APP_ENV must be one of dev, staging, prod")
	}
	cfg.MaxConns = 10
	if raw := getenv("MAX_CONNS"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			problems = append(problems, "MAX_CONNS must be a number between 1 and 100")
		} else {
			cfg.MaxConns = n
		}
	}
	if len(problems) > 0 {
		return config{}, errors.New("invalid configuration: " + strings.Join(problems, "; "))
	}
	return cfg, nil
}

func main() {
	cfg, err := load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "configdemo: refusing to boot:", err)
		os.Exit(1)
	}
	fmt.Printf("booting: addr=%s env=%s max_conns=%d database=postgres://*** (redacted)\n",
		cfg.Addr, cfg.AppEnv, cfg.MaxConns)
}
```

Details worth naming: `load` takes the environment as a **function parameter** (`getenv func(string) string`) — which is why this loader is unit-testable without touching the real environment, a GO104 pattern doing operational work (ordersvc's loader additionally takes `readFile`, for Session 10's file delivery; same trick). Defaults are applied **before** validation, so a default can never be an invalid value. All problems accumulate into one error. And `main` distinguishes the two exits: success prints the summary to stdout; failure prints to stderr and exits 1 — the exit code the deploy gate in Session 18 and systemd in Session 16 will read as "not healthy".

Executed during pack production — all three runs, real output:

```text
$ env -i ./configdemo
configdemo: refusing to boot: invalid configuration: DATABASE_URL is required
exit: 1

$ DATABASE_URL=postgres://... APP_ENV=production MAX_CONNS=abc ./configdemo
configdemo: refusing to boot: invalid configuration: APP_ENV must be one
of dev, staging, prod; MAX_CONNS must be a number between 1 and 100
exit: 1

$ DATABASE_URL=postgres://... APP_ENV=staging MAX_CONNS=25 ./configdemo
booting: addr=:8080 env=staging max_conns=25 database=postgres://*** (redacted)
exit: 0
```

The second run is the one to internalise: two independent mistakes, **one** refusal naming both. And ordersvc's full loader adds the boot log you saw in action during its live runs: `starting ordersvc` with `summary="addr=:18205 env=dev redis=localhost:6379 database=postgres://postgres:***@localhost:5432/... version=v1.4.2"` — host, user, and version visible; password masked as `***`. That single line, present in every deployment's journal from Session 16 onward, is the configuration system's receipt.

### Deepening: the configuration reference, filled in

The deliverable's form, completed for the reference service — adapt the rows, keep the columns:


| **Variable** | **Purpose** | **Default** | **Secret?** | **Per environment** |
| --- | --- | --- | --- | --- |
| `ADDR` | Listen address | `:8080` | No | Same everywhere; the proxy/systemd unit may set the port |
| `APP_ENV` | Environment name; gates behaviour and is the boot summary's witness | `dev` | No | `dev` / `staging` / `prod` |
| `REDIS_ADDR` | Cache endpoint | `localhost:6379` | No | `redis:6379` in Compose; `127.0.0.1:6379` on the VPS |
| `DATABASE_URL` | PostgreSQL connection string | — (required) | **Yes** — embeds the password | Delivered as a file in every real environment; variable form for local development only |
| `DATABASE_URL_FILE` | Path the URL is read from; wins over the variable | — | No (a path) | `/run/secrets/db_url` (Compose); `/etc/ordersvc/db_url` (VPS) |


Read the table as an operator would during an incident: it answers "what can be set, what must be set, what is dangerous, and where each environment's truth lives" without opening the code. Two maintenance rules keep it true: a variable is added to the table in the same commit that adds it to the loader (the lab's completeness check diffs the two), and secret **values** never appear in it — "delivered as file" is a complete entry. A reference table that contains a real password is a Session 10 finding with better formatting.

### Guided lab: one image, three environments

(Learner-machine for the Compose runs; the loader work is plain Go. Core lab 9.)

+ Refactor your Capstone's configuration loading to the worked example's pattern: every value from the environment, defaults declared, validation exhaustive, boot summary redacted. (GO203's config design stays; this session changes the **supply**, not the shape.)
+ Write the **configuration reference table** — the deliverable: every variable, its purpose, its default, secret-or-not, and its value in each of dev / staging / prod (secrets recorded as "delivered as file", never as values).
+ Run the **identical** image (same digest — check) as two Compose projects differing only in supplied configuration: `APP_ENV=dev` against local data, `APP_ENV=staging` against a second database. Capture both boot summaries.
+ Break it three ways — missing required value, illegal enum, out-of-range number — and confirm each refusal is one message, complete, exit non-zero, **before** any listener opens.


> ***Guided lab.***
>
> 
> the reference table is complete enough that a new variable cannot be added without updating it; the same digest boots in two environments with only supplied config changed; and every refusal names all problems at once. If a misconfiguration can survive to the first request, the loader is not finished.
> 


### Practice exercises

+ **(Core)** Core lab 9's loader refactor plus configuration reference table.
+ **(Core)** Precedence audit: add file-based delivery for one **non-secret** value to the demo loader and state the resulting precedence chain. Then argue — two paragraphs — whether non-secrets should ever be file-delivered in this course's model, given Session 10's machinery exists.
+ **(Core)** Classify twenty settings (instructor-provided list, or harvest them from your Capstone): configuration or secret, and for each secret, its delivery mechanism from Session 10's menu. Borderline cases (the database URL among them) must carry a written justification.
+ **(Stretch)** Make the boot summary machine-readable (one JSON object) without losing the redaction, and show a `jq` query an operator would run during an incident to answer "which version, which environment, which database host" in one line.

### Common errors and pitfalls

- *Scattered `os.Getenv` calls through the codebase.* Configuration read in seventeen places has seventeen precedences and no validation. One loader, one struct, passed down — the GO203 shape, enforced operationally here.
- **Validating lazily.** A pool-size parsed on first use fails on first use — in production, under load. Validate at load; store typed values; never re-parse.
- **Logging the raw environment "for debugging".** `env` output includes every secret the process holds. The redacted summary exists precisely so nobody needs the raw dump; treat any full-environment log line as a Session 10 finding.
- **Defaults that differ between code and documentation.** The reference table is generated discipline: if the default in the table is not the default in the loader, one of them is lying, and the table is what the next operator will believe.

### Session summary


> ***Key points.***
>
> 
> Configuration is supplied, never baked: one loader, explicit precedence, exhaustive fail-fast validation, and a redacted boot summary as the receipt. The artefact stays frozen across environments — the property promotion (Session 11) and honest testing both stand on. What remains is the dangerous subset: values whose disclosure grants access. Session 10 gives secrets their own, stricter machinery.
> 


### Recommended videos

- **27. The Twelve-Factor App** — sriniously (backend engineering series), about 1 h 40 min. Watch Factor III, **Config**, at 28:10 for this session, and Factor V, **Build, Release, Run**, at 43:06 with Session 11 in mind. https://www.youtube.com/watch?v=2_fcv3-XfN4

## Chapter 13 — Configuration I: sources and shape

**Objectives.** Inventory every configurable value in the capstone; design a typed `Config` struct; load environment configuration with the standard library only.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: configuration is a dependency, and it arrives at startup

The twelve-factor position is short enough to state whole: **configuration — everything that varies between deployments — lives in the environment, outside the code.** A binary is built once and promoted unchanged from a laptop to staging to production; what differs is the values it is handed. Code must never branch on **where it is running** ("if staging, then…"), only on values — because "where" branches multiply silently, while values are visible in one place.

The before-service shows the customary alternative, and Chapter 1's audit already convicted it: `os.Getenv` called at the point of use, inside storage code, with a hard-coded fallback connection string (credentials included) compiled into the source:

```go
func connect() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://postgres:curriculum@localhost:5432/curriculum"
	}
	// ...
}
```

Four distinct defects live in those four lines. The value is **untyped** — a string, reparsed (or worse, concatenated) wherever it travels. It is **unvalidated** — a malformed URL is discovered at the first query, in production, per request. It is **scattered** — the inventory of what this service can be told exists nowhere; you grep and hope. And the **fallback is a lie with credentials in it**: convenient on the author's laptop, a secret leak in every other context. Scattered `os.Getenv` is not a configuration system; it is configuration discovered at runtime, one surprise at a time.

The replacement has three properties, which the rest of this week's sessions build out:

+ **Typed.** Configuration is a struct of parsed values — `int` ports, `time.Duration` timeouts, validated URL strings — parsed **exactly once, at startup**. The rest of the program receives values it can trust and never touches a stringly-typed environment again.
+ **Grouped by consumer.** Not one god-struct that every package imports (that re-couples the program to a single package — Chapter 4's disease in a new organ), but slices: `ServerConfig` for the HTTP layer, `DBConfig` for storage, `CacheConfig`, `AuthConfig`. Each component's constructor receives its own slice, and can name nothing outside it.
+ **Owned by the composition root.** The `config` package is the only package in the program that reads the environment. It is constructed first in `main` (Chapter 11's order), and its output flows through constructors like every other dependency. There is no global `config.Config` variable; a global config is a global, with all of Chapter 1's coupling, wearing a typed hat.

This session builds the environment-only version with the standard library alone — deliberately. Parsing `os.Getenv` output with `strconv` and `time.ParseDuration` is an evening's work, and doing it by hand first teaches exactly which parts a library would actually earn. Chapter 14 adds the YAML file layer beneath the environment (the course's one new dependency), precedence, whole-config validation and secret handling.

### Worked example: typed config, per-consumer, stdlib env loading

The shape (from the finished `internal/config` package; the file layer and validation arrive in Chapter 14 and are shown there):

```go
// Config groups configuration by the component that consumes it, so
// each component receives only the slice it owns.
type Config struct {
	Server ServerConfig
	DB     DBConfig
	Cache  CacheConfig
	Auth   AuthConfig
}

type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type DBConfig struct {
	URL             string        `yaml:"url"`
	MaxConns        int32         `yaml:"max_conns"`
	ConnectTimeout  time.Duration `yaml:"connect_timeout"`
	StatementLogOff bool          `yaml:"-"`
}

type CacheConfig struct {
	Addr string        `yaml:"addr"`
	TTL  time.Duration `yaml:"ttl"`
}

type AuthConfig struct {
	// TokenSecret is a secret: it has no default and is never logged.
	TokenSecret string `yaml:"-"`
}

// Defaults is the lowest-precedence layer.
func Defaults() Config {
	return Config{
		Server: ServerConfig{Port: 8080, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second},
		DB:     DBConfig{MaxConns: 10, ConnectTimeout: 5 * time.Second},
		Cache:  CacheConfig{Addr: "localhost:6379", TTL: 5 * time.Minute},
	}
}
```

Two details to notice now. First, what is **absent** from `Defaults`: `DB.URL` and `Auth.TokenSecret` have no defaults — a database location and a secret are exactly the values that must be supplied deliberately per deployment (Chapter 14 makes absence a boot failure). Second, the `yaml:"-"` tags: the secret is marked "never from a file" in the type itself, so the file layer **cannot** populate it even if a file tries. Shape is policy.

The environment layer, standard library only — parse failures are **collected** and returned, never silently ignored:

```go
// applyEnv applies the highest-precedence layer: the environment.
// Parse failures are collected, never silently ignored.
func applyEnv(cfg *Config) []string {
	var problems []string
	envInt := func(name string, dst *int) {
		if raw, ok := os.LookupEnv(name); ok {
			n, err := strconv.Atoi(raw)
			if err != nil {
				problems = append(problems,
					fmt.Sprintf("%s: %q is not an integer", name, raw))
				return
			}
			*dst = n
		}
	}
	envStr := func(name string, dst *string) {
		if raw, ok := os.LookupEnv(name); ok {
			*dst = raw
		}
	}
	envDur := func(name string, dst *time.Duration) {
		if raw, ok := os.LookupEnv(name); ok {
			d, err := time.ParseDuration(raw)
			if err != nil {
				problems = append(problems,
					fmt.Sprintf("%s: %q is not a duration", name, raw))
				return
			}
			*dst = d
		}
	}
	envInt("ORDERS_PORT", &cfg.Server.Port)
	envDur("ORDERS_READ_TIMEOUT", &cfg.Server.ReadTimeout)
	envDur("ORDERS_WRITE_TIMEOUT", &cfg.Server.WriteTimeout)
	envStr("ORDERS_DB_URL", &cfg.DB.URL)
	envStr("ORDERS_REDIS_ADDR", &cfg.Cache.Addr)
	envDur("ORDERS_CACHE_TTL", &cfg.Cache.TTL)
	envStr("ORDERS_TOKEN_SECRET", &cfg.Auth.TokenSecret)
	return problems
}
```

The three small closures are the whole "library": typed setters that record problems instead of failing one at a time (aggregation becomes Chapter 14's boot refusal) or — the unforgivable option — ignoring a malformed value and running on a default the operator did not intend. `LookupEnv` rather than `Getenv`, because **set to empty** and **not set** are different operator intentions, and configuration code is where that difference matters.

### Worked example: the before-service, inventoried

Before designing anything, inventory what exists. Grepping the before-service for `os.Getenv` finds exactly two sites — but the inventory is not finished until the literals are classified too, because configuration hides in more places than environment reads:


| **Found** | **Where** | **Verdict** |
| --- | --- | --- |
| `DATABASE_URL` | `store.go`, in `connect()` | Read by `os.Getenv` at the point of use, with a fallback literal — a full connection string, credentials included, as the in-source default. A secret with a default is a published secret |
| `PORT` | `main.go` | `os.Getenv` with the default `"8080"` decided inline, in the middle of `main`. Harmless value, homeless decision |
| The bearer-token map | `auth.go` | A static map literal in code: credentials **as source**. Changing a token means a commit, a review and a redeploy |
| Discount threshold 100, rate 5% | `handlers.go`, in `placeOrder` | **Not configuration at all** — a business rule wearing configuration's clothes. It belongs to the domain (Chapter 7's money work), and promoting it to a config file would make it **less** safe, not more: rules need tests, not environment variables |
| The seed catalogue | `store.go`, in `migrateAndSeed()` | Product literals (MUG-001 at 12.50, stock 40, and friends). Data with a lifecycle of its own — flagged here, settled as a deployment decision in Chapter 11's composition root |


Five findings, four different fates: two become typed configuration (Chapters 13–14), one becomes an injected dependency owned by the composition root, one is expelled from the configuration conversation entirely and sent to the domain, and one is recognised as data. That sorting **is** the design work of this chapter — the loader code that follows is the easy half. An inventory that lists only the two `os.Getenv` sites would have missed the secret in the fallback, the credentials in the map, and the rule in the handler — the three findings that matter most.

### Guided lab: inventory, then build the env-only loader

+ Inventory: grep your capstone for `os.Getenv`, `os.LookupEnv`, and the quieter offenders — literal ports, URLs, timeouts and hostnames in code, and flags parsed outside `main`. Produce the inventory table: value / current source / owning component / type it should have. Every row is a value the new system must account for.
+ Build the `config` package: per-consumer structs, a `Defaults`, and an env loader in the style above, standard library only. No YAML yet.
+ Thread it through the Chapter 11 composition root: constructors receive their slices; delete the point-of-use reads as you go.
+ Prove the negative: `grep -rn "os.Getenv\|os.LookupEnv" --include="*.go" .` returns hits only inside `internal/config` (and `main`'s single hand-off of the config-file path).


> ***Guided lab.***
>
> 
> The inventory table covers every value found — including the embarrassing literal ones — the service runs on the typed configuration, and the grep shows environment access confined to the config package.
> 


### Practice exercises

+ **(core)** Classify each as **configuration**, **secret**, or **neither** (a constant that should simply be code): the discount threshold of £100; the JWT signing key; the maximum order quantity of 10,000; the database URL; the log level; the VAT rate. Defend the two hardest calls in writing — misclassification in both directions has a cost.
+ **(core)** A value must be settable per deployment but has a safe default; another must never have a default. Using the reference package as the model, state which mechanism distinguishes them and write the one-line documentation each deserves.
+ **(stretch)** Your platform team proposes reading configuration from a remote config service at startup. List what this chapter's design would have to change (sources, failure modes, boot ordering, tests) and what it would not.

### Common errors and pitfalls

- **One god-struct imported everywhere.** A single `Config` type that every package imports makes config a global with better manners. Slices per consumer, or the coupling returns.
- **Parsing at the point of use.** `time.ParseDuration` inside a request handler means an operator's typo becomes a per-request failure mode. Parse once, at startup, or do not pretend to have configuration.
- **Defaults for secrets and locations.** A defaulted database URL or token secret is a production incident scheduled in advance. Some values are required; the type system and `Defaults` should say so.
- **Ignoring parse errors.** `n, _ := strconv.Atoi(...)` on an environment value converts an operator's visible typo into an invisible `0`. Collected problems or immediate failure — never silence.

### Session summary


> ***Key points.***
>
> 
> - Configuration lives in the environment; code branches on values, never on where it is running.
> - Scattered `os.Getenv` is untyped, unvalidated, uninventoryable — and its hard-coded fallbacks leak credentials.
> - Typed, per-consumer config slices, parsed once at startup by the one package allowed to read the environment, passed through constructors from the composition root.
> - Secrets and deployment locations have no defaults — the shape of the config type is itself policy.
> - Environment loading needs no library: `os`, `strconv`, `time` — with parse failures collected, never ignored.
> 


### Recommended videos

- **27. The Twelve-Factor App** — channel not named on the video page, ≈1 h 35 min. [youtube.com/watch?v=2_fcv3-XfN4](https://www.youtube.com/watch?v=2_fcv3-XfN4) — Watch 28:10, factor III (Config), for the doctrine this chapter implements: strict separation of config from code, and configuration in environment variables.

## Chapter 14 — Configuration II: files, precedence, validation, secrets

**Objectives.** Add YAML file configuration for local development; implement and test precedence (environment > file > default); validate the whole configuration at startup with aggregated errors; handle secrets without ever logging them.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: precedence is a contract, validation is a boot gate

Chapter 13 built the shape and the environment layer. This chapter completes the system with the three properties that make configuration trustworthy in production: a **file layer** for local development, a **total, documented precedence**, and **fail-fast aggregated validation**.

**Files are a development convenience — and a production anti-pattern.** A YAML file next to the developer's editor, holding the local stack's values, saves a page of exported environment variables and documents itself. The same file baked into a deployment image is a liability: it drifts from the real environment, it invites secrets to be committed, and it makes "which value won?" undebuggable. So the design is asymmetric by intention: the file layer exists, sits **below** the environment in precedence, and a missing file is not an error — files are optional in exactly the deployments where they are dangerous.

**Precedence must be total, documented and tested.** Three layers, one rule: **environment overrides file overrides default**. Every value in the system resolves by that rule and no other; if a value's resolution ever depends on which code path ran first, you do not have precedence, you have a race with documentation. The rule is written in the package comment, pinned by tests that set the same value in all three layers, and printed (redacted) at startup so an operator can verify what actually won.

**Validation is a boot gate, and it reports everything.** The alternative to startup validation is discovery in production: the malformed port surfaces at the first bind, the missing database URL at the first query, the short token secret at the first auth check — each at a different time, each in a different incident. Fail-fast validation inverts this: the service refuses to boot, once, with **all** problems listed. Aggregation matters operationally: an operator fixing one problem per restart plays whack-a-mole with a deployment pipeline; an operator handed the complete list fixes the environment once. The validation is **whole-config**: ranges (port 1–65535), cross-field sanity (positive timeouts), presence of required values (database URL, token secret), and minimum secret strength.

**Secrets are configuration values with three extra rules.** They arrive via the environment or a secret store (their full management — rotation, stores, audit — is GO205's topic; this course's boundary is narrower). They are **never defaulted**. They are **never logged**: anything the program prints about its configuration passes through a redaction function, so the startup log line that proves which values won cannot leak the one value that must not travel. And structurally, they are kept out of file-populatable fields (Chapter 13's `yaml:"-"`), so the development convenience cannot become the leak.

Finally, the ownership rule from Chapter 13 stands unchanged: the finished `Config` is passed explicitly through constructors. The moment any package can reach the whole configuration for itself, every boundary this course has built leaks through the config-shaped hole.

### Worked example: `Load`, validation, redaction — and a sabotaged boot

The loader assembles the layers in precedence order and refuses on any problem:

```go
// Load builds the configuration: defaults, then the YAML file at
// filePath if it exists, then environment overrides, then validation.
// All parse and validation problems are aggregated into one error.
func Load(filePath string) (Config, error) {
	cfg := Defaults()
	var problems []string

	if filePath != "" {
		data, err := os.ReadFile(filePath)
		switch {
		case err == nil:
			var f fileShape
			if err := yaml.Unmarshal(data, &f); err != nil {
				problems = append(problems,
					fmt.Sprintf("config file %s: %v", filePath, err))
			} else {
				applyFile(&cfg, &f)
			}
		case os.IsNotExist(err):
			// No file is fine: files are a development convenience.
		default:
			problems = append(problems,
				fmt.Sprintf("config file %s: %v", filePath, err))
		}
	}

	problems = append(problems, applyEnv(&cfg)...)
	problems = append(problems, cfg.Validate()...)
	if len(problems) > 0 {
		return Config{}, fmt.Errorf("invalid configuration (%d problems):\n  - %s",
			len(problems), strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}
```

The file layer's one subtlety deserves its reputation: `fileShape` mirrors the configuration with **pointer** fields (`*int`, `*time.Duration`, …), because YAML must distinguish "absent from the file" from "set to the zero value". Without pointers, a file that omits the port would silently reset it to 0 — the layer would override defaults with absences. With pointers, only values actually present are applied.

The shape itself (note the secret's absence — `AuthConfig` has no file representation at all, reinforcing Chapter 13's `yaml:"-"`):

```go
// fileShape mirrors the YAML file. Pointer fields distinguish
// "absent from the file" from "set to the zero value".
type fileShape struct {
	Server struct {
		Port         *int           `yaml:"port"`
		ReadTimeout  *time.Duration `yaml:"read_timeout"`
		WriteTimeout *time.Duration `yaml:"write_timeout"`
	} `yaml:"server"`
	DB struct {
		URL            *string        `yaml:"url"`
		MaxConns       *int32         `yaml:"max_conns"`
		ConnectTimeout *time.Duration `yaml:"connect_timeout"`
	} `yaml:"db"`
	Cache struct {
		Addr *string        `yaml:"addr"`
		TTL  *time.Duration `yaml:"ttl"`
	} `yaml:"cache"`
}
```

And the precedence rule, demonstrated rather than asserted — a file setting only the port, run through `configdemo` twice (the required database URL and secret supplied by the environment, as they must be):

```text
$ cat demo-config.yaml
server:
  port: 9090
$ ORDERS_CONFIG_FILE=demo-config.yaml go run ./cmd/configdemo
configuration OK: server.port=9090 db.url=postgres://... db.max_conns=10 cache.addr=localhost:6379 cache.ttl=5m0s auth.token_secret=(set, redacted)
$ ORDERS_CONFIG_FILE=demo-config.yaml ORDERS_PORT=7070 go run ./cmd/configdemo
configuration OK: server.port=7070 db.url=postgres://... db.max_conns=10 cache.addr=localhost:6379 cache.ttl=5m0s auth.token_secret=(set, redacted)
```

9090: the file beat the 8080 default. 7070: the environment beat the file. The whole precedence contract in two lines of output — the same behaviour the package's precedence test pins (`TestPrecedenceEnvBeatsFileBeatsDefault`).

Validation, whole-config, every problem returned:

```go
// Validate checks the whole configuration and returns every problem.
func (c Config) Validate() []string {
	var problems []string
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		problems = append(problems,
			fmt.Sprintf("server.port %d is outside 1-65535", c.Server.Port))
	}
	if c.Server.ReadTimeout <= 0 {
		problems = append(problems, "server.read_timeout must be positive")
	}
	// ... write timeout, db.max_conns, cache.addr, cache.ttl ...
	if c.DB.URL == "" {
		problems = append(problems,
			"db.url is required (set ORDERS_DB_URL or the file's db.url)")
	}
	if c.Auth.TokenSecret == "" {
		problems = append(problems,
			"auth token secret is required (set ORDERS_TOKEN_SECRET); it has no default")
	} else if len(c.Auth.TokenSecret) < 16 {
		problems = append(problems,
			"auth token secret is shorter than 16 characters")
	}
	return problems
}

// Redacted renders the configuration for startup logs with the
// secret replaced. Anything printed at boot goes through this.
func (c Config) Redacted() string {
	secret := "(unset)"
	if c.Auth.TokenSecret != "" {
		secret = "(set, redacted)"
	}
	return fmt.Sprintf("server.port=%d db.url=%s db.max_conns=%d cache.addr=%s cache.ttl=%s auth.token_secret=%s",
		c.Server.Port, c.DB.URL, c.DB.MaxConns, c.Cache.Addr, c.Cache.TTL, secret)
}
```

And the behaviour, demonstrated by the `cmd/configdemo` binary — a tiny second composition root whose entire job is to make boot refusal visible. Sabotaged environment: a non-numeric port, no database URL, no token secret:

```text
$ ORDERS_PORT=eighty go run ./cmd/configdemo
refusing to boot:
invalid configuration (3 problems):
  - ORDERS_PORT: "eighty" is not an integer
  - db.url is required (set ORDERS_DB_URL or the file's db.url)
  - auth token secret is required (set ORDERS_TOKEN_SECRET); it has no default
exit status 1
```

Three problems, three different layers of cause (an env parse failure, a missing required value, a missing secret), one message, exit before any resource opens. The same binary with a valid environment:

```text
$ go run ./cmd/configdemo
configuration OK: server.port=8080 db.url=postgres://postgres:curriculum@localhost:5432/curriculum db.max_conns=10 cache.addr=localhost:6379 cache.ttl=5m0s auth.token_secret=(set, redacted)
```

Every winning value is visible — except the secret, which reports only that it is set. The config package's five tests pin the system's contract: defaults applied, file layer applied, environment beating file beating default for the same key, the sabotage cases each refusing with complete messages, and redaction never containing the secret:

```text
$ go test ./internal/config/
ok  	orders/internal/config	0.032s
```

The sabotage test's five cases, exactly as the suite defines them — this table is the lab's drill, pre-written:


| **Case** | **Sabotage** | **Message must mention** |
| --- | --- | --- |
| port not a number | `ORDERS_PORT=eighty` | the variable name and the bad value |
| port out of range | `ORDERS_PORT=99999` | `outside 1-65535` |
| db url missing | `ORDERS_DB_URL` empty | `db.url is required` |
| secret missing | `ORDERS_TOKEN_SECRET` empty | `token secret is required` |
| bad duration | `ORDERS_READ_TIMEOUT=soon` | the variable name |


A sixth test, `TestAllProblemsReportedAtOnce`, sets three of these simultaneously and asserts all three appear in the single refusal — the aggregation property, pinned so a future refactor cannot quietly revert to one-at-a-time failure.

### Guided lab: complete your configuration system

+ Add the YAML file layer beneath your Chapter 13 environment layer, using `gopkg.in/yaml.v3` — the course's one new dependency. Pointer-field file shape; missing file is not an error; unparseable file is a collected problem.
+ Implement whole-config `Validate` and a `Redacted` rendering; wire the startup log line through it.
+ Write the precedence tests: one key set in all three layers resolves to the environment; file beats default; absent file changes nothing.
+ The sabotage drill — five distinct breakages (bad port value, out-of-range port, missing database URL, missing secret, too-short secret, non-positive timeout: choose five). Prove each boot fails fast with a readable, complete message, and that two simultaneous breakages are reported together.


> ***Guided lab.***
>
> 
> All five sabotages refuse the boot with complete messages; precedence tests pass; the startup log shows the redacted line; and a README section in the capstone documents every knob, its source, and its default (or "required, no default").
> 


### Practice exercises

+ **(core)** An operator reports: "I set `ORDERS_CACHE_TTL=0` to disable caching and the service refused to boot." Explain, from the validation rules, why the refusal is correct behaviour, and design the honest way to express "caching disabled" if the business truly wants it.
+ **(core)** Your file shape uses pointers to detect presence. A teammate proposes sentinel defaults instead (port −1 means absent). Compare the two designs on: zero-value overrides, readability, and the bug each invites.
+ **(stretch)** Add a fourth source — a `--config-json` command-line value for one specific knob — and state precisely where it sits in precedence and why, updating the package comment and tests. If your answer is "it should not exist", argue that instead, in the ADR style of Chapter 22.

### Common errors and pitfalls

- **Failing on the first problem.** One-at-a-time validation turns deployment into a slot machine. Aggregate everything, then refuse once.
- **The file that silently wins.** A development `config.yaml` left in an image outranking — or being outranked inconsistently by — the environment is the classic precedence bug. Total order, tested, printed at startup.
- **Logging the config struct.** `log.Printf("%+v", cfg)` prints the secret. Anything boot-printed goes through `Redacted`, and code review rejects raw config dumps.
- **Secrets in the file shape.** If a field can be populated from a committed file, one day it will be. `yaml:"-"` on secrets is a structural control, not a convention.

### Session summary


> ***Key points.***
>
> 
> - Files are for development; the environment outranks them; absence of a file is never an error.
> - Precedence (environment > file > default) is total, documented in the package comment, pinned by tests, and verifiable from the startup log.
> - Whole-config validation aggregates every problem into one boot refusal — the service never discovers configuration errors per-request in production.
> - Secrets: never defaulted, never logged (redaction is a function, not a habit), never populatable from a file. Their full lifecycle management is GO205's topic.
> - Pointer fields in the file shape are how "absent" is distinguished from "zero" — the file layer's essential subtlety.
> 


### Recommended videos

- **27. The Twelve-Factor App** — channel not named on the video page, ≈1 h 35 min. [youtube.com/watch?v=2_fcv3-XfN4](https://www.youtube.com/watch?v=2_fcv3-XfN4) — Revisit factor III with this session's eyes, and heed the caution carried in the talk's own resources: environment variables are a questionable home for **secret** data — which is why this chapter treats secrets as a special class with its own rules, and GO205 takes their management further.

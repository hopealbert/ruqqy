## Chapter 11 — Dependency injection by hand: the composition root

**Objectives.** Wire the entire service in `main` with plain constructors; order the construction graph correctly; eliminate package-level mutable state and `init()` wiring.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: constructor parameters are the framework

Dependency injection sounds like a technology. In Go it is a habit: **a component receives its dependencies as constructor parameters instead of reaching for them.** `NewPlaceOrder(orders, products, stock, prices, uow, ids)` — six parameters, each an interface the use case declared, each suppliable by a test in one line. Nothing about that requires a container, a registry, annotations or reflection. The "injection" is the function call.

If DI is the habit, the **composition root** is the place: the one location where the object graph is assembled, where concrete types are named, and where every dependency arrow in the program is allowed to terminate. In a Go service the composition root is `main` — conventionally a `run() error` it calls, so deferred cleanup and error handling stay ordinary code. The composition root is the single package permitted to import everything (Chapter 4's table said so explicitly): adapters, use cases, config, the lot. Everywhere else, imports are restricted; here, they converge.

The construction graph has a natural order, and the order is itself documentation:

+ **Configuration first** — nothing can be built before its values exist, and a bad configuration stops the program before any resource is opened (Chapter 14 completes this).
+ **Infrastructure clients** — the database pool, the Redis client: things with lifecycles `main` owns and must close.
+ **Adapters** over those clients.
+ **Use cases** over adapters (via their ports).
+ **Driving adapters** (the HTTP server) over use cases.
+ **Lifecycle** — start serving, trap signals, shut down gracefully within a deadline.

Why not a container, honestly argued? Reflection-based containers (the Java/C# pattern, and Go libraries imitating them) trade compile-time wiring for runtime registration: the graph becomes data, errors surface at startup if you are lucky and at first-request if you are not, and a reader cannot follow "who constructs this?" with an ordinary code search. For one binary with a graph of this size — a page of code — the container solves a problem the page does not have. **Compile-time** code generation (`google/wire`) is the respectable middle: it writes the same `main` you would write, mechanically. The course wires by hand deliberately: the graph is small, the generated file is one more thing to learn and to debug, and understanding the hand-written version is the prerequisite for judging the generator anyway. Stretch exercise 1 at the end of this chapter exists so that judgement is informed, not inherited.

Two wiring anti-patterns to eliminate on sight. **Package-level mutable state** — the before-service's `var DB *pgxpool.Pool` and its global token map — hides dependencies from signatures, makes tests order-dependent, and couples everything to initialisation sequence. *`init()` wiring* is worse: invisible, unordered across packages in any way you control, and untestable. Functional options have a narrow legitimate use — genuinely optional dependencies with safe defaults — and are forbidden as a hiding place for required ones: a dependency the component cannot work without belongs in the constructor's parameter list, where its absence fails compilation instead of a request.

### Worked example: the composition root, assembled

From the restructured service's `cmd/orders/main.go` — the wiring core of `run()`:

```go
func run() error {
	cfg, err := config.Load(os.Getenv("ORDERS_CONFIG_FILE"))
	if err != nil {
		return err // invalid configuration refuses the boot (Chapter 14)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	log.Info("starting orders service", "config", cfg.Redacted())

	ctx := context.Background()
	poolCfg, err := pgxpool.ParseConfig(cfg.DB.URL)
	if err != nil {
		return fmt.Errorf("parse db url: %w", err)
	}
	poolCfg.MaxConns = cfg.DB.MaxConns
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	store := postgres.NewStore(pool)
	if err := store.Migrate(ctx); err != nil {
		return err
	}
	pgOrders := postgres.Orders{S: store}
	pgProducts := postgres.Products{S: store}

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Cache.Addr})
	defer redisClient.Close()
	// Catalogue reads go through the cache-aside decorator; order
	// placement below uses pgProducts directly, because stock
	// decisions must never be served from a cache (Chapter 12).
	cachedProducts := rediscache.NewProductCache(
		pgProducts, rediscache.New(redisClient), cfg.Cache.TTL)

	if err := seed(ctx, pgProducts); err != nil {
		return err
	}

	uc := httpapi.UseCases{
		PlaceOrder:  app.NewPlaceOrder(pgOrders, pgProducts, pgProducts, pgProducts,
			postgres.NewUnitOfWork(pool), uuidIDs{}),
		CancelOrder: app.NewCancelOrder(pgOrders),
		GetOrder:    app.NewGetOrder(pgOrders),
		ListOrders:  app.NewListOrders(pgOrders),
		GetProduct:  app.NewGetProduct(cachedProducts),
	}
	tokens := map[string]string{"demo-token-123": "alice@example.com"}
	api := httpapi.New(uc, tokens, log)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      api.Handler(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
```

Read it as the architecture diagram, executable. The Chapter 9 discovery appears in the flesh: `pgProducts` — one of the two faces over the shared store — is passed **three times** into `NewPlaceOrder`, once per product-side port (`ProductStore`, `InventoryChecker`, `Pricer`), because the use case declares capabilities, not providers. The wiring decision with real content is `GetProduct` receiving `cachedProducts` while `PlaceOrder` receives `pgProducts` directly: the same store, two paths, because a catalogue **display** may be served from a cache but a stock **decision** may not. That sentence could only be written in the composition root — it is a policy about paths, visible in exactly one place, changeable in exactly one line. The token map, meanwhile, has shrunk from a global consulted by middleware into a constructor argument handed to the HTTP adapter: same behaviour, owned dependency. The tail of `run()` is lifecycle, and it lives here for the same reason: the signal context, the serve goroutine and the ten-second shutdown deadline are properties of **this binary's** operation, so the composition root owns them — and Chapter 16's log trail ends with the "shutting down" line this block emits.

The boot, for real (log lines trimmed to the startup evidence):

```text
{"level":"INFO","msg":"starting orders service","config":"server.port=18098 db.url=postgres://... db.max_conns=10 cache.addr=localhost:6379 cache.ttl=5m0s auth.token_secret=<redacted>"}
{"level":"INFO","msg":"listening","addr":":18098"}
```

Configuration redacted at startup (Chapter 14's discipline), the server listening, and — Chapter 16 will show the full trail — a graceful shutdown on signal, with the pools closed by the defers that `run()`'s structure makes reliable.

Two smaller residents of the composition root deserve a look, because learners tend to exile them to the wrong packages. The seed — demo catalogue data — lives in `main` because it is a **deployment decision** (this binary, in this environment, starts with these products), not a property of the store:

```go
func seed(ctx context.Context, products postgres.Products) error {
	catalogue := []struct {
		sku   string
		name  string
		price int64
		stock int
	}{
		{"MUG-001", "Enamel mug", 1250, 40},
		{"TEA-250", "Tea, 250g", 875, 25},
		{"POT-900", "Steel teapot", 4200, 6},
	}
	for _, item := range catalogue {
		sku, err := order.NewSKU(item.sku)
		if err != nil {
			return err
		}
		price, err := order.NewMoney(item.price, "GBP")
		if err != nil {
			return err
		}
		p, err := product.NewProduct(sku, item.name, price, item.stock)
		if err != nil {
			return err
		}
		if err := products.Save(ctx, p); err != nil {
			return err
		}
	}
	return nil
}
```

Even seed data enters through the validating constructors and the adapter — the composition root has no back door into the tables. And the production `IDGen` is a six-line type in `main`, because its only consumer-facing property is uniqueness, while its test counterpart (`SeqIDs`, deterministic) lives with the fakes:

```go
// uuidIDs generates order IDs from the current time — good enough
// for this service; the port exists so tests can be deterministic
// (Chapter 9).
type uuidIDs struct{}

func (uuidIDs) NewID() string {
	return fmt.Sprintf("ord-%d", time.Now().UnixNano())
}
```

(The name is a leftover from an earlier draft of the reference build — the implementation is time-based, not a UUID. It stays in this pack deliberately, as a small honest blemish: names that outlive their implementations are exactly what Chapter 3's naming discipline exists to catch in review.)

### Guided lab: rewrite your `main`

+ Rewrite the capstone's `main.go` (via `run() error`) to build, in order: config → logger → infrastructure clients → adapters → use cases → HTTP adapter → server lifecycle with signal-driven graceful shutdown.
+ Hunt the singletons your Chapter 1 audit found: every package-level mutable service handle and every `init()` that wires one. Replace each with constructor parameters threaded from `main`. The compiler will guide you — follow its errors outward from each former global.
+ Boot the result against the Compose stack and run a smoke pass: place an order, read it back, cancel it.
+ Grep your own work: `grep -rn "^var " --include="*.go" internal/` should now show only constants-like declarations and sentinel errors, never service state.


> ***Guided lab.***
>
> 
> The service boots from the new root, the smoke pass succeeds, and no package under `internal/` holds mutable service state in a package variable. Every former global's dependents now receive the dependency visibly, in a signature.
> 


### Practice exercises

+ **(core)** A constructor in your capstone takes nine parameters. Decide, with reasons: leave it (the component genuinely needs nine things), split the component, or group parameters into a config struct — and state the rule you applied, because "nine feels like a lot" is not one.
+ **(core)** Write the case **for** adopting `google/wire` in a specific described situation — a monorepo of fourteen binaries sharing most of their graph — so the course's "wire by hand" decision is scoped rather than absolute. Where exactly does the hand-written page stop scaling?
+ **(stretch)** Regenerate this session's hand wiring with `google/wire` (build tags or a separate wire package, so the hand-written root stays primary) and write a one-page verdict for the capstone: adopt or not, on evidence — generated-code size, error quality, what a newcomer must learn. (Evaluation only; the course's wiring remains by hand.)

### Common errors and pitfalls

- **A composition root that also decides.** `main` chooses **which** implementations to build; it must not contain the rules those implementations execute. A discount computed in `main` is a handler rule with a new address.
- *`init()` as a wiring shortcut.* Invisible order, untestable state, and dependencies that materialise before `main` can validate configuration. If it wires, it belongs in `run()`.
- **Service locators "for flexibility".** A global registry from which components fetch their dependencies is a container with the type safety removed — every lookup is a runtime hope.
- **Optional-ising required dependencies.** Functional options that default a missing store to an in-memory fake will, one day, do so in production. Required means required: in the parameter list, failing at compile time.

### Session summary


> ***Key points.***
>
> 
> - Dependency injection in Go is constructor parameters; the composition root (`main`/`run`) is the one place allowed to know every concrete type.
> - Construction order — config, clients, adapters, use cases, driving adapters, lifecycle — makes the wiring code double as the architecture diagram.
> - Containers trade compile-time wiring for runtime registration to solve a problem a one-page graph does not have; `wire` generates that page and is judged in the stretch exercise.
> - Paths are policy: which use case gets the cached store and which gets the raw store is a composition-root decision, visible and changeable in one line.
> - Package-level mutable state and `init()` wiring are eliminated, not managed.
> 


### Recommended videos

- **Dependency Injection and IoC in Spring, from First Principles (Spring Boot 4)** — Spring Universe, ≈8 min. [youtube.com/watch?v=Z8zt0ZZ6IGY](https://www.youtube.com/watch?v=Z8zt0ZZ6IGY) — Watch the whole arc in eight minutes: hard-wired service (0:43) hurts (1:15), constructor injection fixes it (1:54), the composition root appears (3:06) — and only then does the container do exactly that wiring for you (5:19), which is the honest way to evaluate one.

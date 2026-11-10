## Chapter 1 — The relational model and a reproducible PostgreSQL environment

**Objectives.** Explain tables, rows, columns, domains and relations in operational terms; distinguish a database, a schema, a table and a connection; start the course data environment reliably and inspect it with `psql`.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Why a relational database is the default system of record

Almost every backend stores its most valuable facts — orders, payments, stock, accounts — in a relational database. That is not habit. A relational system gives you three guarantees that are painful to rebuild in application code:

- **Shared, enforced structure.** Every writer, including a script run at 3 a.m. and a future service you have not written yet, is held to the same rules by the database itself.
- **Transactions.** A group of changes succeeds together or not at all (Chapter 8). An order and its stock decrement are one fact, not two hopeful ones.
- **A declarative query language.** You state what you want; the planner decides how to fetch it, and can change its mind as data grows (Chapter 15).

The cache you will meet in Week 4 deliberately gives up some of these guarantees for speed. That trade is only safe because PostgreSQL remains the authority underneath.

#### The vocabulary, precisely

- A **relation** is what you create with `CREATE TABLE`: a set of rows sharing the same columns. In everyday speech: a table.
- A **row** is one fact bundle: one customer, one order. A **column** is one attribute with a **domain** — its type plus any constraints (Chapter 3).
- A **database** is a whole installation-level container with its own users and settings. Inside it, a **schema** is a namespace for tables: `public` by default, or your own. The **search path** is the ordered list of schemas PostgreSQL consults when you name a table without qualification — convenient, and a common source of "wrong table" bugs in shared databases. In this course you will often set it explicitly.
- A **connection** is a session between a client (your Go program, `psql`) and the server. Connections are comparatively expensive, which is why Go programs hold pools of them (Chapter 12).

#### PostgreSQL's shape, at the level you need now

PostgreSQL is a client/server system: one server process group manages files on disk; each connection is served by its own backend process. It speaks SQL, enforces types and constraints, keeps a write-ahead log so committed work survives a crash, and uses MVCC so readers rarely block writers (Chapter 9). You do not need internals beyond that yet — but you do need to be able to start it, connect to it, and inspect what is actually there, because every later chapter assumes a database you can interrogate.

#### The course environment

The pack's Compose recipe (recipe-level here; Docker is GO205's topic) starts PostgreSQL 17 and Redis 8 with fixed names and ports, so every lab runs identically on every machine:

```yaml
services:
  postgres:
    image: postgres:17
    environment:
      POSTGRES_PASSWORD: dev-only-password
      POSTGRES_DB: shop
    ports: ["5432:5432"]
  redis:
    image: redis:8
    ports: ["6379:6379"]
```

Start it with `docker compose up -d`, stop it with `docker compose down`. Data survives restarts only if a volume is declared; for this course, losing the database is acceptable because Chapter 13 gives you migrations that rebuild it from empty — a discipline worth learning early.

### Worked example: creating and inspecting the course schema

The following SQL was executed against a real PostgreSQL server for this pack. It creates the four tables the whole course uses, seeds a small deterministic dataset, and counts the result.

```sql
CREATE TABLE customers (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email TEXT UNIQUE,
  full_name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE products (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sku TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
  stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0),
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE orders (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  customer_id BIGINT NOT NULL REFERENCES customers(id),
  status TEXT NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','paid','shipped','cancelled')),
  total NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (total >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE order_items (
  order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  product_id BIGINT NOT NULL REFERENCES products(id),
  quantity INT NOT NULL CHECK (quantity > 0),
  unit_price NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0),
  PRIMARY KEY (order_id, product_id)
);
INSERT INTO customers(email, full_name) VALUES
  ('ada@example.com','Ada Lovelace'),
  ('grace@example.com','Grace Hopper'),
  (NULL,'No Email'),
  ('alan@example.com','Alan Turing');
INSERT INTO products(sku, name, price, stock, active) VALUES
  ('KB-01','Keyboard',79.99,10,true),
  ('MS-01','Mouse',29.50,1,true),
  ('MN-01','Monitor',249.00,5,true),
  ('CB-01','Cable',9.99,0,false);
INSERT INTO orders(customer_id, status, total) VALUES
  (1,'paid',109.49),(1,'pending',249.00),(2,'paid',29.50);
INSERT INTO order_items VALUES
  (1,1,1,79.99),(1,2,1,29.50),(2,3,1,249.00),(3,2,1,29.50);
```

Line by line: identity columns generate surrogate keys so application code never invents IDs; `NUMERIC(12,2)` stores money exactly (never use a floating-point type for money — Chapter 7); `CHECK` constraints state business rules the database will enforce for every writer; the foreign keys in `orders` and `order_items` state which facts may reference which. The seed inserts deliberately include a customer with no email and a product with zero stock and `active = false`: edge cases are part of the dataset from day one.

Real output of the verification count:

```text
     t     | count
-----------+-------
 customers |     4
 products  |     4
 orders    |     3
 items     |     4
(4 rows)
```

### Guided lab

1. Start the Compose recipe. Confirm both services are up (`docker compose ps`).
2. Connect with `psql` to the `shop` database. Run the worked example SQL to create and seed the schema.
3. Inspect: list tables, then describe `products` and `orders`. Note every constraint the describe output prints — you will explain each one in Chapter 3.
4. Run `SELECT version();` and record it in an environment note with the date, the Compose file location, and the connection settings you used.
5. Stop the services, start them again, reconnect, and re-run the count query.


> ***Guided lab.***
>
> Expected checkpoint: the count query returns 4 customers, 4 products, 3 orders, 4 items, and you can explain the difference between the database, the schema your tables landed in, and your connection.


### Practice exercises

1. **(Core)** In your own words, one sentence each: relation, row, column domain, schema, search path, connection. Then state which of them a Go program holds open while it runs.
2. **(Core)** Create a second schema named `scratch`, create a table with the same name as one in the course schema inside it, and use `SET search_path` plus qualified names to prove which table a query hits in each case.
3. **(Core)** Drop and recreate the course schema from the worked example alone, with no other notes. Time yourself; this is the reset skill every later lab depends on.
4. **(Stretch)** Find out where the server's data directory and write-ahead log live in the Compose setup, and write two sentences on what the log is for.

### Deep dive: reading the server like an operator

Three inspection habits separate developers who debug databases from developers who guess at them. First, always know **where** you are: the current database, the current schema context, and the current user determine what every unqualified name means. Second, prefer the server's own description of itself — the describe commands and the system catalogues — over documentation or memory: the table you are looking at is the table that exists, with the constraints it actually has, which may not be the constraints the migration file in your editor claims. Third, record what you find: connection settings, server version, and a timestamp, in the environment note. Half of all "works on my machine" database bugs are two environments that were never actually compared.

A useful first-week drill is to answer, from the server alone: how many tables exist, which of them have no primary key (a design smell worth a written justification), which columns are nullable that the domain says should not be, and which foreign keys lack a supporting index on the referencing column (Chapter 14 explains why that list matters). Every one of those questions is a catalogue query or a describe command away, and asking them of a real schema — rather than reading about schemas in the abstract — is what turns the vocabulary of this chapter into a reflex.

The environment record itself deserves one more sentence: it should name the Compose file, the image tags (PostgreSQL 17, Redis 8), the database and schema names, the seed script, and the exact command that rebuilds everything from nothing. If a new team member cannot reach your exact starting state from that record, the record is not finished.

### Extended lab: prove the environment is reproducible

The guided lab built the environment; this lab proves somebody else could. (1) Write the environment record as a single page: Compose file contents, image tags, database and schema names, the seed command, and the one command that rebuilds everything from an empty Docker state. (2) Give the record to the environment itself: tear the Compose project down **including volumes**, then rebuild using only commands written in your record, in order, without improvisation. (3) Re-run the seed and the count query: 4 customers, 4 products, 3 orders, 4 items. (4) Wherever you had to improvise during the rebuild, the record was incomplete — fix the record, not your memory of the session, and repeat the teardown once more if any fix was structural.

**Checkpoint:** a stranger with Docker and your record reaches the identical seeded state with zero questions. Keep the record in the capstone repository — Chapter 13's migration discipline and Chapter 19's from-empty test both assume exactly this reproducibility, and the Week 26 review will test it the same way this lab did.

### Common errors and pitfalls

- **Connecting to the wrong database or schema.** Symptoms look like missing tables or, worse, plausible-but-stale data. Always know your current database and search path; inspection beats guessing.
- *Assuming `psql` success means the application will work.* `psql` and your Go program may use different users, search paths and permissions.
- **Losing seed data and improvising new data mid-course.** The seeded edge cases (no email, zero stock, inactive product) are load-bearing. Recreate the dataset from the script, not from memory.

### Session summary

You can explain the relational vocabulary precisely, start and stop the course environment, create and seed the capstone schema, and inspect what the server actually holds. Everything else in this course is built on this dataset and this habit: look at the database, do not guess.


> ***Key points.***
>
> 
> - PostgreSQL is the system of record: structure, transactions and SQL are its guarantees; speed layers sit on top, never instead.
> - Database, schema, table and connection are four different things — keep them separate in your head and in your configuration.
> - Deterministic seed data with deliberate edge cases is part of the design, not scaffolding.
> 


### Recommended videos

- **Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL)** — GrowAsEngineers — approx 7:30 — https://www.youtube.com/watch?v=8m4n065ETsk — Watch before Chapter 2: the three anomalies on one wide table motivate everything about schema design.

## Chapter 2 — Relational modelling and normalisation

**Objectives.** Model entities, attributes and relationships for an e-commerce domain; recognise update, insertion and deletion anomalies; normalise a table design through first, second and third normal form.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Start from facts, not from tables

Modelling is the discipline of deciding what facts the system must remember, and which entity each fact belongs to. A fact belongs to exactly one entity. "Ada Lovelace lives in London" is a fact about a customer. "Order 1042 was placed on Tuesday" is a fact about an order. "Two keyboards were bought on order 1042 at 79.99 each" is a fact about an **order line** — not about the order (it has several lines) and not about the product (its price today is a different fact from the price charged then).

That last distinction is why `order_items` carries its own `unit_price`: the price at the moment of sale is a historical fact about the line. Copying it is not redundancy; referencing the product's current price would make old receipts change whenever prices change.

#### The three anomalies

When one row mixes facts about different entities, three failures appear:

- **Update anomaly.** A customer's email is stored on every order row. Change it in nine places out of ten and the database now contains two contradictory "truths" — and no query can tell you which is right.
- **Insertion anomaly.** You cannot record a new product until somebody orders it, because the only place product facts live is inside order rows.
- **Deletion anomaly.** Cancel the only order for a product and the product itself vanishes from your data.

These are not performance problems; they are correctness problems that constraints cannot fix, because every individual row looks valid. The fix is structural: one fact, one place.

#### Normal forms, operationally

- **First normal form (1NF):** every column holds one atomic value. No comma-separated lists of SKUs in a single field, no `item1`, `item2`, `item3` column triples. Repeating groups become rows in another table.
- **Second normal form (2NF):** in a table with a composite key, every non-key column depends on the **whole** key, not part of it. In `order_items`, keyed by (order, product), the quantity depends on both — but the product's name depends only on the product, so it does not belong here.
- **Third normal form (3NF):** no non-key column depends on another non-key column. If an order row stored the customer's city **and** the customer's ID, city would depend on the customer, not on the order — it belongs in `customers`.

Normalisation is not "as many tables as possible". It is removing exactly those dependencies that create anomalies. Chapter 14 and the reporting chapters will show the rare, measured case for deliberate denormalisation — a trade you may only make knowingly, with the anomaly risk written down.

#### Relationships and cardinality

Customers place many orders; an order belongs to one customer (one-to-many, implemented by a foreign key on the many side). Orders and products are many-to-many — resolved, as here, by a join table (`order_items`) that usually grows attributes of its own (quantity, unit price) and becomes an entity in its own right. When you find a "pure" join table accumulating columns, that is the model telling you it was an entity all along.

#### Naming

This course uses plural table names (`customers`, `orders`), singular column names, `id` for surrogate keys, and `<table>_id` for foreign keys. Consistency sounds cosmetic until you are reading somebody else's query at speed; then it is a feature.

### Worked example: normalising a messy order spreadsheet

Start point (violates all three normal forms):

```text
order_ref | customer            | items
----------+---------------------+-------------------------------
1001      | Ada, ada@x.com      | Keyboard x1 @79.99; Mouse x1 @29.50
1002      | Grace, grace@x.com  | Mouse x1 @29.50
```

Problems, in order: customer name and email are packed into one field and repeated on every row (not atomic, update anomaly); items are a list inside one field (not atomic, cannot be queried); the product price is repeated wherever the product is sold (update anomaly — a price change must find every copy); deleting order 1002 deletes the only record that Grace exists (deletion anomaly); a product nobody has ordered cannot be recorded (insertion anomaly).

The normalised result is exactly the Chapter 1 schema: `customers`, `products`, `orders`, `order_items`, with the line's `unit_price` kept deliberately as the historical price fact. Each anomaly disappears for a structural reason: customer facts live once in `customers`; product facts live once in `products`; the order-to-line relationship is rows, not a packed list.

### Guided lab

1. Take the messy table above and, on paper, mark every fact and name the entity it belongs to.
2. Apply the normal forms in order: first split atomic values, then check dependencies on the whole key, then remove transitive dependencies. Write down the anomaly removed at each step.
3. Draw the entity-relationship diagram for the result: four entities, three relationships, with cardinality marked.
4. Compare your diagram with the Chapter 1 DDL. For every difference, decide which is right and why.


> ***Guided lab.***
>
> Expected checkpoint: your diagram has customers, products, orders and order items; order items carries quantity and unit price; you can name the anomaly each normal-form step removed.


### Practice exercises

1. **(Core)** A table `enrolments(student_id, student_name, course_id, course_title, grade)` has key (student_id, course_id). Identify every normal-form violation and produce the corrected schema.
2. **(Core)** Explain, with a concrete example, why `unit_price` on `order_items` is not a 3NF violation even though the product also has a price.
3. **(Core)** Given three proposed schemas for a library (books, members, loans), identify which business rules each schema cannot represent, and revise.
4. **(Stretch)** Describe a reporting table you might deliberately denormalise, the anomaly risk you accept, and how you would keep it consistent.

### Deep dive: the dependency test, applied mechanically

Normalisation questions become easy when you ask them as dependency questions. For any column, ask: **what determines this value?** If a value is determined by the key of a different entity, it is stored in the wrong table. Run the test over the capstone: the customer's email is determined by the customer — stored in `customers`. The order's status is determined by the order — stored in `orders`. The quantity is determined by the pair (order, product) — stored in `order_items`, keyed by exactly that pair. The line's unit price is determined by the sale event — stored on the line. The product's current price is determined by the product — stored in `products`. Five columns, five determinations, no anomalies. When a design review stalls, this mechanical test restarts it: list every column, name its determinant, and move any column whose determinant is not its table's key.

Two boundary cases reward attention. **Derived values** — an order's total can be computed from its lines. Storing it (as this course does) is a deliberate, defensible denormalisation: the total is a fact the business quotes, disputes and reconciles, so it is maintained inside the placement transaction where lines and total change together — never by a separate process that can drift. **Status histories** — the current status belongs on the order; the sequence of status changes is a different fact set (an audit or events table) with its own determinant, the change event. Modelling both, rather than cramming timestamps for each status into the order row, is the same dependency test applied over time.

### Extended lab: break the design on purpose, then repair it

Take the denormalised `orders_flat` table the exercises introduced (customer name and email, product names and prices, all copied onto one wide table) and **live the anomalies** rather than reading about them. (1) Change Ada's email address — count the statements required and say what happens if the job crashes halfway. (2) Delete the only order containing the cable — state precisely which catalogue fact just vanished and why nobody was warned. (3) Try to record a new product with no order — describe the contortion required. (4) Now migrate the flat table's data into the normalised schema with `INSERT ... SELECT DISTINCT` statements, resolving duplicates as you go, and diff the two designs' answers to "how many orders does each customer have".

**Checkpoint:** you can narrate all three anomalies from actions you performed, and your migration statements name, for each flat column, the normalised home the dependency test assigns it. This is the examiner's favourite Week 1 conversation; having done it beats having read it.

### Common errors and pitfalls

- **Normalising by table count.** Splitting a coherent entity into fragments (an `order_totals` table keyed by order, holding only the total) adds joins and removes nothing harmful. Judge by dependencies, not by count.
- **Treating the current price as the sold price.** If receipts must be stable, the historical price is a separate fact and must be stored on the line.
- **Modelling the screens instead of the facts.** A checkout page is not an entity. Model what must be remembered, not what is displayed together.

### Session summary

You can turn a messy, anomaly-ridden table into a normalised model and justify every move: each fact stored once, in the table of the entity it describes, with relationships expressed as foreign keys and many-to-many relationships resolved into entities.


> ***Key points.***
>
> 
> - One fact, one place: anomalies are what happen when a row mixes facts about different entities.
> - 1NF: atomic values. 2NF: depend on the whole key. 3NF: depend on nothing but the key.
> - A join table with its own attributes (quantity, price charged) is an entity in its own right.
> 


### Recommended videos

- **DAY 18 — Normalisation — 30 Day SQL Challenge** — Stephen David Williams (sdw-online) — approx 2:40 — https://www.youtube.com/watch?v=dhdWwX8DAEg — Work through the 1NF, 2NF and 3NF sections (from 11:54) and then the denormalisation trade-off at 1:22:49.
- **Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL)** — GrowAsEngineers — approx 7:30 — https://www.youtube.com/watch?v=8m4n065ETsk — The fastest visual demonstration of all three anomalies.

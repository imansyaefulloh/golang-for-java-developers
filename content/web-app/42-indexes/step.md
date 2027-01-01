---
title: Indexes, and insert or update
slug: indexes
section: more-sql
summary: Make a slow query fast, and write a row that may already exist.
---

## What you build

You fill the practice tables with 100,000 users, watch a query get slow, and make it fast again. Then you write a row without knowing whether it exists.

## Build it

### Many rows

In `psql`, choose the schema with `SET search_path TO practice;`, and let the database invent some data:

```sql
INSERT INTO users (email)
SELECT 'user' || n || '@mail.example'
FROM generate_series(1, 100000) AS n;

INSERT INTO galleries (user_id, title)
SELECT id, 'Gallery of ' || email FROM users WHERE id > 3;

ANALYZE;
```

This takes a few seconds, because the database checks the user of each gallery. `ANALYZE` lets PostgreSQL count what is in the tables, so that it plans well.

### Ask the database what it does

```sql
EXPLAIN ANALYZE SELECT title FROM galleries WHERE user_id = 5000;
```

`EXPLAIN ANALYZE` runs the query, and shows how. Look for these lines:

```text
Seq Scan on galleries
  Filter: (user_id = 5000)
  Rows Removed by Filter: 100002
Execution Time: 11.447 ms
```

`Seq Scan` means that PostgreSQL reads the whole table, and throws away 100,002 rows to find one.

### An index

```sql
CREATE INDEX galleries_user_id ON galleries (user_id);
```

An **index** is a sorted copy of a column, like the index at the end of a book. Ask again:

```text
Index Scan using galleries_user_id on galleries
  Index Cond: (user_id = 5000)
Execution Time: 0.115 ms
```

On our computer, that's about 100 times faster. Your times will be different. The more rows, the bigger the difference.

`PRIMARY KEY` and `UNIQUE` create an index by themselves. **A foreign key doesn't**, and that's easy to miss. An index isn't free either: every `INSERT` must update it. So create one for the columns you search by, and not for all.

### Insert or update

How often did somebody look at a gallery? The first visit inserts a row, and every later one changes it. Two steps, "look, then write", go wrong if two visitors come at the same moment. One command does both:

```sql
CREATE TABLE visits (
    gallery_id bigint PRIMARY KEY REFERENCES galleries ON DELETE CASCADE,
    count      bigint NOT NULL
);

INSERT INTO visits (gallery_id, count) VALUES (1, 1)
ON CONFLICT (gallery_id) DO UPDATE SET count = visits.count + 1
RETURNING count;
```

`ON CONFLICT` needs a rule that notices the second row, here the primary key. Run the last command several times, and the number grows. Section 19 uses this for forgotten passwords.

## Try it

1. Like a gallery twice, without an error: `INSERT INTO favorites VALUES (2, 1) ON CONFLICT DO NOTHING;`
2. Delete the index with `DROP INDEX galleries_user_id;`, and compare the times again.
3. Clean up with `DROP SCHEMA practice CASCADE;`.

Read more: [using `EXPLAIN`](https://www.postgresql.org/docs/18/using-explain.html), and [`INSERT`](https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT).

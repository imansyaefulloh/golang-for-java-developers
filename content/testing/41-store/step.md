---
title: SQL out of the handlers
slug: store
section: database
summary: Move the SQL into a type of its own, test it, and find the first bug.
---

## What you build

To test one SQL statement, you now have to send a request and read a page. That is a long way. So all SQL moves into a new type, `store`, with methods that say what they do: `Add`, `All`, `Find`.

## Build it

First the type. Write it as a copy of what the handlers do today:

```go file=shop/store.go
```

- **`CollectRows`** reads all rows, closes them, and returns the error of the query too. So nobody can forget `rows.Err()`, as the old code did.
- **`errUnknown`** belongs to the shop. The handlers don't need to know `pgx` any more.
- **`Update`** uses a transaction. The status and the events are saved together, or not at all.

One detail in the code above is already the repair of a bug: `ON CONFLICT DO NOTHING`. Leave it out first, and write the tests:

```go file=shop/store_test.go
```

`TestStoreUpdate` saves the same news twice, because that is what happens when somebody opens a page twice. It fails, and shows each event twice. This is what you saw in the golden file in chapter 35. **The first bug is found.**

### Repair it in the database

A rule in the database is safer than a check in Go, because two visitors can come at the same moment:

```sql file=shop/schema.sql change
```

The rule alone isn't enough. The real database already has events twice, and PostgreSQL would refuse the index. So the old data is repaired first. `TestSchemaRepairsOldData` starts with such a database. Tests for changes of a schema are rare, and then it breaks on the day of the release.

Our file runs at each start, which is fine for a small shop. Pigura has a better way, with [versions of the schema](/web-app/schema-versions).

### Use it

```go file=shop/handlers.go change
```

```go file=shop/app.go change
```

```go file=shop/main.go change
```

```go file=shop/start_test.go change
```

```go file=shop/today_test.go change
```

Now `TestToday` fails, and it should:

```diff
- <li>4 Jan 2027 02:15: Bandung, announced</li>
- <li>4 Jan 2027 19:40: Semarang, on the way</li>
```

Exactly these two lines disappear, and nothing else. Update the file with `go test ./shop -update`, and look at its difference in Git before you commit it:

```html file=shop/testdata/today.txt change
```

## Try it

1. Remove `ON CONFLICT DO NOTHING`. The index now refuses the second visit, with the code `23505`. Undo it.
2. Remove the statement `DELETE` from `schema.sql`. Which test fails? Undo it.

Read more: [`INSERT` with `ON CONFLICT`](https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT) and [`pgx.CollectRows`](https://pkg.go.dev/github.com/jackc/pgx/v5#CollectRows).

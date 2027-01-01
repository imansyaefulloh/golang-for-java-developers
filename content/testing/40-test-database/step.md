---
title: A clean database for each test
slug: test-database
section: database
summary: Give each test its own place in a real database, so that tests can run in parallel.
---

## What you build

Since chapter 38, the tests share no variables. But they still share the schema `today` in the database. If you run them in parallel, they remove each other's tables:

```
--- FAIL: TestRun (0.04s)
    the shop didn't start: prepare the database: ERROR: duplicate key value violates unique constraint …
```

Now each test gets a schema of its own.

## Build it

```go file=shop/database_test.go
```

- **The name** is random, so two tests, or two people with the same database, never meet.
- **`search_path`** in the address tells PostgreSQL where to look for tables. The app doesn't know that it isn't in the usual place.
- **`t.Cleanup`** removes the schema, even if the test fails. By then, `t.Context()` has ended, so the cleanup needs its own context.

```go file=shop/start_test.go change
```

Now the tests can run in parallel:

```go file=shop/today_test.go change
```

```go file=shop/down_test.go change
```

```go file=shop/main_test.go change
```

For us, each test takes about 50 milliseconds, and all together take 70.

### Other ways

- **Empty all tables** before each test. That is simple, but the tests can't run in parallel.
- **A transaction for each test** that is rolled back at the end. It is the fastest way, but code that uses transactions itself behaves differently in it.
- **A container for each run**, started by the tests. Nobody has to prepare anything, except for Docker. For Go, there is the module `testcontainers-go`.
- **Another database**, such as SQLite in memory. Then you test SQL that your app never uses.

In Java, Testcontainers is the usual choice. With Spring, the container needs two lines, and `@JdbcTest` rolls back each test:

```java java=ShipmentStoreTest.java region=store
```

## Try it

1. Replace the random name by `"test_shop"`, and run `go test ./shop`. The tests fight about it. Undo it.
2. Remove the line with `t.Cleanup`, run the tests, and look at the database: `docker exec resi-db psql -U postgres -c '\dn'`. Undo it, and remove the schemas that stayed: `DROP SCHEMA test_… CASCADE`.

Read more: [schemas in PostgreSQL](https://www.postgresql.org/docs/18/ddl-schemas.html).

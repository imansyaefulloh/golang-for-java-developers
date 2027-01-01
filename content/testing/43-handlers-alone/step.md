---
title: Handlers on their own
slug: handlers-alone
section: pages
summary: Test pages without a database, and make sure that the replacement tells the truth.
---

## What you build

Most questions about a page have nothing to do with SQL. Does a wrong form give status 400? Is an unknown parcel a 404? For these tests, the shop gets a storage in memory. They need no Docker, and take almost no time.

## Build it

```go file=shop/memory_test.go
```

This is a fake, as in chapter 21. So it has the same danger: it may be wrong. You know the answer from chapter 22. Both must pass the same tests:

```go file=shop/store_test.go change
```

Each case is now a part of `testStorage`, and runs twice: once with PostgreSQL and once in memory. `has each number once` is new, because a map would simply replace the old parcel.

`sameTimes` is new as well. For PostgreSQL, 2:00 in UTC and 9:00 in Bandung are the same moment. In Go, `==` also compares the time zones, so a simple `slices.Contains` would save the event twice. `Equal` compares only the moment.

Most tests now use the memory. `TestToday` keeps the real database:

```go file=shop/start_test.go change
```

```go file=shop/today_test.go change
```

Then the tests of the handlers are short:

```go file=shop/handlers_test.go
```

- **The requests go through `routes()`**, and not directly to `a.create`. So the addresses and methods are tested, too.
- **`TestCreateRefuses`** also checks that nothing was saved. A page can say "wrong" and still do it.

### Which store for which test?

- **The real database** for `store` itself. Only PostgreSQL knows whether your SQL is right.
- **The memory** for everything that only uses a store.
- **A broken store** for errors, as in the last chapter.

## Try it

1. Run the tests without `TEST_DATABASE_URL`, with `go test -v ./shop`. Look at what is skipped, and how fast the rest is.
2. In `memoryStore.Add`, remove the check for a number that is already there. `TestStorage/memory` fails. Undo it.

Read more: [`httptest.ResponseRecorder`](https://pkg.go.dev/net/http/httptest#ResponseRecorder).

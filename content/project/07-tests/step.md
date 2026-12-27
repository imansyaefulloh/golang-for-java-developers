---
title: Tests
slug: tests
summary: Test functions, routes, and both stores with the same tests.
mode: test
---

## What you build

Three kinds of tests: table tests for the functions, tests for the routes without a network, and one set of tests that both stores must pass.

The programs here are the table test for `CheckURL`, and the same test with JUnit.

## Build it

### Functions

```go file=internal/link/code_test.go
```

The package is `link`, not `link_test`, so the test can use `letters` and `codeLength`, which other packages can't see.

### Stores

A store is right if it keeps the promises of the interface. So write the tests once, for any `link.Store`:

```go file=internal/storetest/storetest.go
```

This file's name doesn't end in `_test.go`. Otherwise, other packages couldn't import it. The store in memory uses it like this:

```go file=internal/memory/memory_test.go
```

The database needs a bit more. Without a database, the test is skipped and says why:

```go file=internal/postgres/postgres_test.go
```

`t.Helper()` makes a failure point to the caller's line. `t.Cleanup` runs a function when the test ends, like `@AfterEach`.

### Routes

```go file=internal/web/web_test.go
```

```java spring=LinkControllerTest.java region=follows
```

- **`httptest.NewRecorder`** takes the answer, so the test needs no server. It resembles MockMvc.
- **There is no Mockito.** The tests use the store in memory. `brokenStore` contains a `link.Store` that is `nil` and replaces only the methods that the test needs.
- **`synctest.Test`** runs with a clock of its own. It jumps ahead when all goroutines wait, so testing a limit of 5 seconds takes no time.

## Try it

1. Run both programs here. Then add a line for `ftp://go.dev` to both tables, and expect the wrong message.
2. In your project, run all tests. `-race` also looks for data races, and needs a C compiler:

   ```bash
   go test ./...
   go test -race ./...
   ```

3. Run them again with your database from step 5:

   ```bash
   TEST_DATABASE_URL=postgres://links:links@localhost:5432/links go test ./...
   ```

Read more: [`httptest`](https://pkg.go.dev/net/http/httptest) and [`synctest`](https://go.dev/blog/synctest).

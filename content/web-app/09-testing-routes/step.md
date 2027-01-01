---
title: First tests for the routes
slug: testing-routes
section: routers
summary: Test every route in milliseconds, without starting a server.
---

## What you build

Tests for all pages of the app. From now on, each chapter that adds something also adds its tests, and one command tells you whether everything still works.

## Build it

### Make it testable

`main` starts a server and never returns, so a test can't call it. Move the routes into a function of their own:

```go file=routes.go
```

`main` only starts the server:

```go file=main.go change
```

The function returns `http.Handler`, not a `chi` type. Nobody outside needs to know which router you use.

### The tests

```go file=routes_test.go
```

- **`httptest.NewRequest`** creates a request, and **`NewRecorder`** a `ResponseWriter` that remembers the answer. The handlers can't tell the difference.
- **The table** has one line per case, like `@ParameterizedTest`. A new route needs only one more line.
- **`t.Run`** gives each case a name. If one fails, the others still run.

In Spring, `MockMvc` does this job. It usually starts the application context first, which takes a moment. Here, `newRouter()` is an ordinary call.

The tests check only a part of each page. If they compared whole pages, every new word would break them.

## Try it

Run the tests:

```bash
go test ./...
```

1. `go test -v ./...` lists all cases, and shows the log between them.
2. Remove `r.Use(noStore)` from `newRouter`, and run the tests. Read the message, and put the line back.
3. See which lines no test reaches:

   ```bash
   go test -coverprofile=/tmp/cover.out ./...
   ```

   ```bash
   go tool cover -html=/tmp/cover.out
   ```

4. Write the next test yourself: `/galleries/7/` with a slash at the end. Which status do you expect?

This is the end of the first three sections. The pages are still pieces of HTML in Go code, and section 4 turns them into templates.

Read more: [`net/http/httptest`](https://pkg.go.dev/net/http/httptest).

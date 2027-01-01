---
title: Pass in what the code needs
slug: pass-in
section: no-globals
summary: Replace the global variables by the fields of a struct.
deletes: shop/main.go
---

## What you build

The functions become methods of a struct, `app`. Its fields are everything that they need. Then each test makes its own app, and nothing is shared.

This is dependency injection. In Go, it needs no framework: you fill in a struct.

## Build it

```go file=shop/app.go
```

Delete `shop/main.go`. Its handlers move to a file of their own. These are the changes, compared with the old file:

```go file=shop/handlers.go from=shop/main.go change
```

Almost nothing happened inside the functions. `db` became `a.db`, and `os.Getenv("COURIER_URL")` became `a.courierURL`. That is on purpose. A step like this is boring, and the golden file checks that it changed nothing.

`main` is now the only place that reads the environment and creates things.

### The tests

```go file=shop/start_test.go change
```

```go file=shop/today_test.go change
```

```go file=shop/down_test.go change
```

`swap` is gone. A test that wants another courier sets `a.client` in its own app. `visit` is a method of `app`, although it is in a file for tests. Go allows that, and the real program doesn't contain it.

### Compared with Spring

A Spring class lists its needs in the constructor:

```java java=ShopController.java region=controller
```

The idea is the same. The difference is who calls it. Spring looks for fitting beans when it starts. In Go, `main` does it in lines that you can read, and the compiler checks the types.

One thing the compiler doesn't check: a field that you forget is simply empty.

## Try it

1. Run `go test ./shop`. The golden file is the same.
2. In `main`, remove the line with `printer:`. Everything still compiles, and all tests pass. Who would notice it, and when? The next chapter takes care of `main`. Undo it.

Read more: [organizing the code of a Go server](https://go.dev/doc/modules/layout#server-project).

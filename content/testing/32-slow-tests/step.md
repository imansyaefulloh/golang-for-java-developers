---
title: Fast and slow tests
slug: slow-tests
section: choosing-tests
summary: Run fast tests all the time, and slow ones at the right moment.
---

## What you build

A test that is worth having, but takes more than a second. And a way to leave it out while you work.

## Build it

Chapter 14 tried random numbers. This test tries the first two million, each with all ten check digits:

```go file=parcel/every_number_test.go
```

```bash
go test -short ./...
```

**`-short`** is a flag of `go test`. It does nothing by itself: a test asks `testing.Short()`, and skips itself. On our computer, all tests take about two seconds, and half a second with `-short`.

### Three ways to choose

- **`testing.Short()`** is for slow tests that need nothing special. If you forget the flag, they run. That is the safe side.
- **An environment variable** is for tests that need a service, such as `COURIER_URL`. Without it, they are skipped and say why.
- **A build tag,** `//go:build slow`, is for tests that don't even compile everywhere. Without it, they are **invisible**.

With a build tag in its first line, a file belongs to the tests only with `go test -tags slow`. Nobody sees in the output that something is missing, and if the code changes, the file can break without anybody noticing. So prefer the first two ways.

JUnit has tags, and the build tool decides which of them run:

```java java=ParallelTest.java region=slow
```

### Who runs what

- **While you write:** `go test -short ./...`
- **Before a commit:** `go test ./...`
- **In CI, for each change:** `go test -race -shuffle=on ./...`
- **At night:** the same with `COURIER_URL`, and a minute of each fuzz test

Also, Go remembers results. If nothing has changed, it prints `(cached)` and doesn't run the package again. Variables that the test reads with `os.Getenv` and files that it opens count, too. But Go doesn't know whether the **service** behind an address has changed. For those tests, use `-count=1`.

## Try it

1. Compare `go test -count=1 ./...` and `go test -count=1 -short ./...`.
2. Look for skipped tests: `go test -short -v ./... | grep SKIP`.
3. Run `go test ./...` twice. What does the second run print?

Read more: [`testing.Short`](https://pkg.go.dev/testing#Short).

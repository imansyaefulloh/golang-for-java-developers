---
title: Parallel tests
slug: parallel-tests
section: parallel
summary: Run tests next to each other, and know what they must not share.
---

## What you build

The contract tests wait for the courier most of the time. They can wait at the same time.

## Build it

```go file=courier/couriertest/contract_test.go change
```

**`t.Parallel()`** pauses a test until the tests without it have finished. Then all paused tests continue together, at most as many as your computer has processors.

Measure it with a slow courier, in `projects/resi-workshop`:

```bash
go run ./courier -delay 300ms
```

Against it, the contract tests took 2.7 seconds on our computer, and 1.2 seconds with `t.Parallel()`. That is the time of the slowest one. With `-v`, you see `PAUSE` and `CONT`.

### What Go already does

Go tests **packages** at the same time, without asking. Inside a package, one test runs after the other, unless they say otherwise. JUnit runs everything one after the other, until you turn on its parallel mode:

```java java=ParallelTest.java region=parallel
```

### Who may run in parallel

A test that has everything for itself. Ours use one courier together, and that works for three reasons: it has a mutex, each test creates its own parcel, and no test expects an empty courier.

These things belong to the whole program, so a parallel test must not change them:

- **Variables of a package.** The next chapter shows what happens.
- **Environment variables and the current folder.** `t.Setenv` and `t.Chdir` panic in a parallel test, which is better than a strange failure.
- **A fixed port or file name.** Use `NewTestServer` and `t.TempDir()`.

Is it worth it? For tests that wait, yes. Most of our tests take less than a millisecond, and wouldn't get faster.

## Try it

1. Measure both versions with the slow courier. Add `-count=1`, so that Go doesn't show an old result.
2. Write a test that calls `t.Parallel()` and then `t.Setenv("A", "b")`. Read the message, and delete the test.
3. Run `go test -parallel 1 -v ./courier/couriertest`. What is different?

Read more: [`T.Parallel`](https://pkg.go.dev/testing#T.Parallel).

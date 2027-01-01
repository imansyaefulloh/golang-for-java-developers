---
title: What global values do to tests
slug: global-values
section: no-globals
summary: Write a second test, and meet the values that all tests share.
---

## What you build

The next test asks what happens if the courier doesn't answer. It sounds easy. But the app finds its database and its HTTP client in global variables, and its settings in the environment. All tests share them.

## Build it

If one test changes a global value, all later tests see the change. So each test must put back what it found. A small helper does that for any type:

```go file=shop/start_test.go
```

`t.Setenv` does the same for a variable of the environment.

```go file=shop/today_test.go change
```

Now the second test is short:

```go file=shop/down_test.go
```

It passes. If the courier is down, the shop can't send parcels, but it still shows what it knows. That is good to know, and now it stays this way.

### The price

It works, but look at what it costs:

- **No parallel tests.** Two tests can't have two different couriers at the same time. Add `t.Parallel()`, and Go stops you: `panic: testing: test using t.Setenv, t.Chdir, or cryptotest.SetGlobalRandom can not use t.Parallel`.
- **Nothing says what a test needs.** The function `home` has two parameters. That it also needs a database and a password is only inside.
- **Forgetting is easy.** Without the helper's `t.Cleanup`, a test can pass alone and fail after another one, or the other way round.

While writing this course, we made such a mistake ourselves. Our first version set `time.Local` inside a test. The race detector of chapter 29 found it: a goroutine of an earlier test was still reading the clock. That is why `TestMain` sets it before all tests.

In Java, it is the same with `static` fields and `System.setProperty`. Spring has `@DirtiesContext` for it, which builds everything again.

## Try it

1. Add `t.Parallel()` at the start of `TestCourierIsDown`, and read the message. Undo it.
2. Remove `start(t)` from the same test. What does it say, and does this help you to find the reason? Undo it.

Read more: [`testing.T.Setenv`](https://pkg.go.dev/testing#T.Setenv).

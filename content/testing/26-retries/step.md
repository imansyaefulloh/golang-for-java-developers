---
title: Wait for retries without waiting
slug: retries
section: time
summary: Test code that waits for seconds in no time at all.
---

## What you build

A courier that is busy now may have time in a moment. The client tries again after `429` and `503`, at most three times. It waits as long as the header `Retry-After` says, or one second, and then two.

## Build it

```go file=courier/client.go change
```

`mayRepeat` contains the most important decision. After a `503`, nobody knows whether the courier has already created the parcel. If the client sent the `POST` again, the shop might pay twice. After a `429`, the courier has done nothing, so a second try is safe.

### Time in a bubble

Run the old tests. They pass, but they now take six seconds, because the client really waits. Nobody runs slow tests often.

You could pass a clock, as in the last chapter, and a function for waiting too. But there is a better way for code that waits:

```go file=courier/retry_test.go
```

- **`synctest.Test`** runs a test in a **bubble** with its own clock. It starts at midnight on 1 January 2000.
- **When every goroutine waits,** the clock jumps to the next moment at which something happens. Seven seconds are over at once.
- **The times are exact.** The test doesn't say "about seven seconds". It says 7.

So each case can list the seconds at which requests must arrive. This is a precise description of the rule, and it takes a few milliseconds to check.

This works because the test server's network is in memory. With a real connection, the bubble can't know whether something is about to arrive, and the clock stands still.

The old test needs the bubble, too:

```go file=courier/errors_test.go change
```

The clock from chapter 25 stays. Use a bubble when code **waits**, and a clock when the test must choose the **time of day**. Java has nothing like the bubble in its standard library.

## Try it

1. Delete `&& method == http.MethodGet`. The case `never creates twice` fails. Undo it.
2. Start the courier with `go run ./courier -busy`. It refuses every other request. Run the contract tests of chapter 22 against it. They pass, but take about nine seconds, because this time the client really waits.
3. Change `time.Duration(attempt) * time.Second` to `time.Second`. Which cases notice it? Undo it.

Read more: [testing time](https://go.dev/blog/testing-time).

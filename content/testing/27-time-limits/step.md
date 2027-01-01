---
title: Time limits and cancelling
slug: time-limits
section: time
summary: Stop waiting when nobody needs the answer any more.
---

## What you build

Two weak points are left. If the courier never answers, the client waits forever. And if a customer closes the page, the client still waits for its next try. [Lesson 25](/lessons/context-and-cancellation) showed the tool for both: the context.

## Build it

Write the tests first:

```go file=courier/timeout_test.go
```

Run them with the code of the last chapter. The first one doesn't even fail normally:

```
panic: deadlock: all goroutines in bubble are blocked
```

The client waits for a server that never answers. In reality, this would take forever. The bubble sees that nothing can happen any more, and stops.

The handler `silent` ends with `panic(http.ErrAbortHandler)`. This closes the connection without an answer, and the server doesn't log it. A handler that simply returns sends an empty answer with status 200. It could reach the client at the very moment when its time is up, and the test would fail now and then with `EOF`.

```go file=courier/client.go change
```

- **Each attempt** has ten seconds. `context.WithTimeout` takes the earlier end, if the caller has less time.
- **`sleep`** waits for the timer or for the end of the context, whichever comes first.
- **If the time can't be enough,** the client doesn't wait at all. Somebody with 20 seconds gets `ErrBusy` at once, and not "deadline exceeded" after 20 seconds. That error says more.

Each case checks the error **and** the duration. An error that comes too late is a bug, too.

## Try it

1. Change the limit to eleven seconds. One test fails, and tells you that `Track` took `11s`. Undo it.
2. In `sleep`, remove the part with the deadline. `waiting makes no sense` fails. Undo it.
3. Run the cases without `synctest.Test`. They take 20 seconds. They also fail, because the real clock is never exact: `Track took 10.048653871s, want 10s`. Undo it.

Read more: [`context`](https://pkg.go.dev/context) and [`synctest`](https://pkg.go.dev/testing/synctest).

## Bug hunt

A `Cache` remembers the answers of a slow function for a limited time. An answer that is younger than the maximum age is used again. When it has reached this age, `Get` loads a new one. Reading doesn't make an answer younger. If loading fails, `Get` returns the error and never an old answer, and the next call tries again.

The code is in `hunts/10-time`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 10
```

The cache calls `time.Now` directly. In a bubble, `time.Sleep` lets a minute pass.

```go solution=10-time/cache_test.go
```

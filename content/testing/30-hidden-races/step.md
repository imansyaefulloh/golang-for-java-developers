---
title: Races that the detector can't see
slug: hidden-races
section: parallel
summary: Find a race in the logic, and make it fail every time.
---

## What you build

`notice.Service` has a map, too, and the shop now wants to use it from several goroutines. You know what to do: lock a mutex whenever you touch the map.

```go
s.mu.Lock()
known := s.told[number]
s.mu.Unlock()
if known == p.Status {
	return nil
}
// … send the message …
s.mu.Lock()
s.told[number] = p.Status
s.mu.Unlock()
```

`go test -race` is happy. And still, customers get the same message twice.

## Build it

Each access is locked, so there is no **data** race. The mistake is between the accesses:

1. The first goroutine asks: is "delivered" new? Yes.
2. The second goroutine asks the same. It is still new.
3. The first one sends the message, and remembers it.
4. The second one sends the message again.

This is a race in the **logic**: check first, act later, and in between somebody else does the same. You find it at bookings for the last seat and at user names that must be unique. No tool can find it, because no tool knows that one message is enough.

### Force the order

Two goroutines and some luck won't show it reliably. So the test arranges the bad moment itself:

```go file=notice/race_test.go
```

- **`slowSender`** holds each message until the test lets it go. Each text has a channel of its own. Go doesn't promise which goroutine gets a value first if two wait at the same channel.
- **`synctest.Wait()`** returns when all other goroutines in the bubble are blocked. So when it returns, the first update **is** in the middle of `Send`. No sleeping, no guessing.
- **Then the second update starts,** exactly where it hurts.

With the code above, this test fails every time:

```
--- FAIL: TestUpdateTwiceAtOnce (0.00s)
    2 messages, want 1
```

### The repair

Checking and remembering must be one step:

```go file=notice/notice.go change
```

`claim` does both under one lock, and only one goroutine gets `true`. The message itself is sent without the lock, so that a slow phone doesn't block all others.

That has a price. If the message fails, the claim must be given back, and only if nobody has newer news in the meantime. `TestLateFailureKeepsNewerStatus` checks that.

With a database, the same idea is a unique index, or an `UPDATE` with a condition.

## Try it

1. Use the code with the two separate locks, and run `go test -race ./notice`. Read carefully: a test fails, but there is no `DATA RACE`.
2. In `giveBack`, remove the `if`. Which test fails? Write down the order of events, as in the list above. Undo it.
3. Find another place in your own projects where something is checked first and done later. What happens if two people do it at once?

Read more: [`synctest.Wait`](https://pkg.go.dev/testing/synctest#Wait).

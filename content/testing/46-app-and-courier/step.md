---
title: The app with the courier that remembers
slug: app-and-courier
section: courier-and-clock
summary: Use your client and your fake courier from part two in the app.
---

## What you build

The app talks to the courier with its own code: it builds JSON, sets the key, and reads the answer. You wrote all this better in part two, with retries, time limits and clear errors. And you have a courier that remembers. Now both pay off.

## Build it

```go file=shop/app.go change
```

The interface has the two methods that the app needs. `*courier.Client` has them, and so does `*couriertest.Courier`.

```go file=shop/handlers.go change
```

```go file=shop/main.go change
```

The code got shorter, and can do more:

- **A parcel that the courier refuses** is the mistake of a person, so the form comes back with the reason.
- **If the courier is down,** the client already tries again by itself.
- **Opening a page has a limit.** In the worst case, the client needs a minute and a half: three attempts of ten seconds, and two times 30 seconds between them. A visitor doesn't wait that long, and the shop still knows the old events. So `refresh` stops after five seconds.
- **`create` has no limit of its own,** only those of the client, and it doesn't end with the visitor either. If it stopped in the middle, nobody would know whether the courier has the parcel.

### The tests

```go file=shop/start_test.go change
```

```go file=shop/down_test.go
```

This test now tells a story: a parcel is on its way, the courier goes down, and later it is back. With a server that always says the same, you couldn't write it.

`TestCourierIsSlow` runs in a bubble, as in chapter 26. It takes no time, and still proves the five seconds.

```go file=shop/broken_test.go change
```

```go file=shop/handlers_test.go change
```

```go file=shop/pages_test.go change
```

```go file=shop/password_test.go change
```

The fake chooses the numbers, so the tests ask for them instead of knowing them.

```go file=shop/today_test.go change
```

Only `TestToday` keeps its courier that always says the same. But now your real client talks to it, and the golden file didn't change. So both ways to talk to the courier are equal.

## Try it

1. In `refresh`, wait for six seconds. The test says `status 200 after 6s, want 200 after 5s`. Undo it.
2. In `create`, pass `r.Context()` to the courier. `TestVisitorLeavesEarly` fails again. Undo it.

Read more: [`testing/synctest`](https://pkg.go.dev/testing/synctest).

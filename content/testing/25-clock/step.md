---
title: A clock as a dependency
slug: clock
section: time
summary: Decide in the test what time it is.
mode: test
---

## What you build

Nobody wants a message about a parcel at three in the morning. From 21:00 to 7:00, the service stays quiet.

If the code asks `time.Now()`, its tests pass in the morning and fail in the evening. So the clock becomes a dependency, like the courier.

## Build it

```go file=notice/notice.go change
```

In Java, you would pass a `java.time.Clock`. In Go, a function is enough: `func() time.Time`. The program passes `time.Now`, without brackets.

```go file=notice/notice_test.go change
```

```go file=notice/story_test.go change
```

- **`at(21, 0)`** returns a clock that stands still. It is a stub for the time.
- **The limits** are tested from both sides, as in chapter 5: 20:59 and 21:00, 6:59 and 7:00.
- **The last case** is the one that people forget. Servers often run in UTC, and 15:00 there is 22:00 in Bandung. Without `In(customerZone)`, this case fails, and the others pass.

### Or only a parameter

If a function needs the time once, don't store a clock. Pass the time: `quiet(t time.Time)` is easy to call with any time you like. Our service needs a clock, because it asks again for each update.

## Try it

1. Run both programs here. Then change `hour < 21` to `hour <= 21`, and see which case fails.
2. In your project, let `New` ignore its parameter and use `time.Now`. What do the tests say at this moment? What would they say twelve hours later? Undo it.
3. Remove `.In(customerZone)`. Which case notices it? Undo it.

Read more: [`time.Time`](https://pkg.go.dev/time#Time).

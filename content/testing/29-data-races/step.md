---
title: Find data races
slug: data-races
section: parallel
summary: Let Go tell you when two goroutines touch the same data.
---

## What you build

`TrackAll` asks for many parcels at once, but never sends more than four requests at the same time. The courier would answer `429` otherwise.

## Build it

Many people would start like this. Can you see the mistake?

```go
for _, number := range numbers {
	free <- struct{}{}
	group.Go(func() {
		defer func() { <-free }()
		p, err := c.Track(ctx, number)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", number, err))
			return
		}
		parcels[number] = p
	})
}
```

Here is a test. It has a slow server, and a bubble to measure the time:

```go file=courier/trackall_test.go
```

With the code above, this test **passes**. We ran it five times, and it passed five times. But several goroutines write to one map, and that is a data race, as in [lesson 24](/lessons/mutexes-and-data-races). On another day, entries are lost, or the program stops with `concurrent map writes`.

Now ask Go to watch:

```bash
go test -race ./courier
```

```
WARNING: DATA RACE
Write at 0x00c00022e4e0 by goroutine 17:
  courier/trackall.go:31
Previous write at 0x00c00022e4e0 by goroutine 14:
  courier/trackall.go:31
--- FAIL: TestTrackAll
    race detected during execution of test
```

The real output is longer. Look for the lines with your own files: they show both places. This is the correct version:

```go file=courier/trackall.go
```

- **The mutex** is locked only for the map and the list. If it were locked during `Track`, the requests would run one after the other.
- **The time** in the test proves the limit: ten parcels, four at once, one second each. That makes three seconds. With five at once, it would be two.

### What the detector can do

It sees only what really happens in a run. Code that no test executes at the same time stays unchecked. So you need tests that use several goroutines, such as this one.

It never cries wolf: what it reports is a bug. But it makes programs several times slower, so use it in tests and in CI, and not in production. On Linux and Windows, it also needs a C compiler.

Java has no such tool in the JDK.

## Try it

1. Write the wrong version, and run the test with and without `-race`.
2. Change `maxRequests` to 5. The test says that `TrackAll` took `2s`, and not `3s`. Undo it.
3. Run `go test -race ./...`. Make it a habit before each commit.

Read more: [the race detector](https://go.dev/doc/articles/race_detector).

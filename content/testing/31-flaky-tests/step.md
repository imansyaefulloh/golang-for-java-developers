---
title: Tests that fail only sometimes
slug: flaky-tests
section: parallel
summary: Find out why a test is unreliable, and never just run it again.
---

## What you build

A test that fails once a week is worse than no test. People learn to run it again, and soon they also ignore the real failures. Here you get such a test, and find its reason.

Write a new test in `courier/trackall_test.go`. It looks harmless:

```go
func TestTrackAllErrorText(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err := client.TrackAll(t.Context(), []string{"RSI1", "RSI2"})
	want := "RSI1: the courier doesn't know this parcel\nRSI2: the courier doesn't know this parcel"
	if err == nil || err.Error() != want {
		t.Errorf("the error is %q, want %q", err, want)
	}
}
```

Run it several times. Sometimes it passes, and sometimes not.

## Build it

### 1. Make it fail often

```bash
go test -run ErrorText -count=100 ./courier
```

On our computer, 66 of 100 runs failed. Now you have something to work with. Other useful options are `-race`, `-shuffle=on`, which changes the order of the tests, and `-cpu 1,8`.

### 2. Find the reason

The message shows it: the errors come in another order. Each goroutine appends its error when it is finished, and sometimes the second one is faster.

### 3. Decide who is wrong

Is it the test or the code? If the order didn't matter, the test should accept both. But a person reads this error, and an order that changes each time is confusing. So here, the code gets better:

```go file=courier/trackall.go change
```

Each goroutine writes to its own place in the slice. They don't touch the same element, so the errors need no lock.

### 4. Replace luck by a plan

Delete `TestTrackAllErrorText`. It now passes, but it would notice the old bug only sometimes. The new test forces the difficult order, as in the last chapter:

```go file=courier/trackall_test.go change
```

The first answer takes the longest. With the old code, the test fails **every** time.

### Usual reasons, and what helps

- **The order** of a map, or of goroutines. Sort, or don't depend on it.
- **Sleeping and hoping,** such as `time.Sleep(100 * time.Millisecond)`. Use `synctest.Wait`, or wait for a channel.
- **The time of day,** or a date. Use a clock, as in chapter 25.
- **Something shared** between tests. Each test creates its own. `-shuffle=on` finds such tests.
- **The network or a real service.** Use a server in the test, a fake, or recorded answers.
- **Random input.** Print the seed, as in chapter 14.

If you can't repair a test today, skip it with `t.Skip` and a link to the task. Then everybody sees that it is missing. Running it again until it passes hides a bug, and the bug may be in the code.

## Try it

1. Do the steps above, with the old `TrackAll` first.
2. Run `go test -race -shuffle=on -count=20 -short ./...`. Is anything else unreliable?

Read more: [flags for tests](https://pkg.go.dev/cmd/go#hdr-Testing_flags).

## Bug hunt

`Group.Do` saves work. If another goroutine is already running a function for the same key, `Do` waits and returns that result, also if it is an error. Functions for different keys run at the same time. Nothing is remembered: after a function has ended, the next `Do` runs it again.

The code is in `hunts/11-parallel`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 11
```

None of them is a data race, so `-race` won't help. Use a function that waits for a channel, and `synctest.Wait`.

```go solution=11-parallel/together_test.go
```

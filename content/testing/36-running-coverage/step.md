---
title: See which code the running app uses
slug: running-coverage
section: take-over
summary: Measure the coverage of the whole program while you click through it.
---

## What you build

In chapter 6, you saw which lines your tests run. Here you ask the same about the running app: which code do **you** use, when you click through the pages? This shows you how the parts belong together, and which parts nobody uses.

## Build it

Go writes these numbers when a program ends normally. But this app only ends when you press Ctrl+C, and then Go has no time to write anything. So the app must learn to end:

```go file=shop/main.go change
```

`signal.NotifyContext` turns Ctrl+C into the end of a context. `Shutdown` takes no new requests, and waits for the running ones. That is also good for the visitors: nobody gets half a page.

Your golden file must still be right, so run `go test ./shop`. Then build the app with counters, and say where to write them:

```bash
go build -cover -o shop-with-counters ./shop
mkdir counters
GOCOVERDIR=counters ./shop-with-counters
```

Send a parcel, open its page, and print it. Press Ctrl+C. Now look at the result:

```bash
go tool covdata percent -i=counters
go tool covdata textfmt -i=counters -o clicks.out
go tool cover -html=clicks.out
```

For us, the clicks reached 61% of `shop`, and 32% of `parcel`. In the browser, the red lines in `shop` are almost only `if err != nil`.

Compare it with your test:

```bash
go test -coverprofile=tests.out ./shop
go tool cover -func=tests.out
```

The test reaches 53%, and `printLabel` has 0%. Now you know it for sure: until there is a test for it, you change that function without a net.

Delete `shop-with-counters`, `counters` and the two `.out` files at the end, and don't commit them.

In Java, JaCoCo's agent does the same for a running server: `-javaagent:jacocoagent.jar`.

## Try it

1. Which lines did neither your clicks nor your test reach? Choose one, and think about what would have to happen for it.
2. Stop the app with `kill -9` instead of Ctrl+C. The folder has no new counters.

Read more: [coverage of whole programs](https://go.dev/doc/build-cover).

## Bug hunt

`Clean` is old code that everybody in the shop uses. It turns what customers type into one form of a phone number. The comment above it lists what it does today, and all of this must stay.

Somebody wants to make it nicer. Write the tests that pin it down.

The code is in `hunts/13-take-over`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 13
```

```go solution=13-take-over/phone_test.go
```

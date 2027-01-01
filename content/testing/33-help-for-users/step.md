---
title: Help for users of your package
slug: help-for-users
section: choosing-tests
summary: Give others what they need to test their code with yours.
---

## What you build

Suppose that other teams use your package `courier`. They all have the same question: how do we test our code without the courier? If you don't answer, each team writes its own fake, and each fake has its own mistakes.

You already have `couriertest`. This chapter makes it good enough for strangers.

## Build it

First, users want to test their bad days, too:

```go file=courier/couriertest/courier.go change
```

Second, some code needs a real `*courier.Client`, and not an interface. For it, the fake gets a server:

```go file=courier/couriertest/client.go
```

`testing.TB` is what `*testing.T`, `*testing.B` and `*testing.F` have in common. With it, the function also works in benchmarks and fuzz tests.

Third, the package needs tests. Your users trust it, so it must be right:

```go file=courier/couriertest/couriertest_test.go
```

```go file=courier/couriertest/contract_test.go change
```

`TestClientOfFakeCourier` lets the client and the fake pass the contract together. So three couriers now obey the same rules. This one also checks the JSON between both sides.

### Rules for such a package

- **A package of its own.** Production code never imports `couriertest`, so it isn't in your program. `go list -deps ./notice` shows what is.
- **An example** that runs, as in chapter 7. It is the first thing that users copy.
- **Keep it small.** Each name here is a promise. If you change `Move`, tests of other teams break.
- **Panic if the test is wrong,** as `Move` does. An error that is easy to ignore doesn't help.
- **Interfaces belong to the users.** Don't publish a large `courier.Interface` for mocks. `notice` needs one method, and says so itself.

The standard library does the same: `httptest`, `iotest` and `slogtest` are such packages. Spring has `spring-boot-starter-test`.

## Try it

1. Read your package as a user does: `go doc ./courier/couriertest`.
2. In `answer`, swap two statuses. `TestBreak` notices it. Undo it.
3. Rewrite the story of chapter 21 with `couriertest.NewClient(t, fake)`. Only one line changes. What does the test check now that it didn't before?

This is the end of the second part. You can test a client without its service, with time limits, retries and several goroutines. In the third part, you get an app that somebody else wrote, without a single test.

Read more: [`testing.TB`](https://pkg.go.dev/testing#TB).

## Bug hunt

A helper for tests can have bugs, too. `Same` lets a test fail if two lists don't contain the same tracking numbers. The order doesn't matter, but how often a number is there does. The messages name each number that is missing or too much. How many messages there are isn't promised. The lists stay as they are.

The code is in `hunts/12-choosing-tests`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 12
```

`Same` takes a small interface instead of `*testing.T`. So you can pass a stand-in, and look at what it was told.

```go solution=12-choosing-tests/numbertest_test.go
```

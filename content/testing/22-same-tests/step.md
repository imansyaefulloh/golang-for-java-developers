---
title: The same tests for the fake and the real courier
slug: same-tests
section: stand-ins
summary: Make sure that the fake behaves like what it replaces.
---

## What you build

One set of tests, and two couriers that must pass it: your fake, and the real one. Such tests are often called **contract tests**.

## Build it

```go file=courier/couriertest/contract_test.go
```

`testCourier` knows only the interface `api`. It doesn't matter who is behind it.

Run it, and the fake fails:

```
--- FAIL: TestFakeCourier/wrong_fields
    error <nil>, want an InvalidError for [grams]
```

The real courier refuses heavy parcels and incomplete addresses. Our fake accepts everything, and code that forgets this error would pass all of its tests. Here is the repair:

```go file=courier/couriertest/courier.go change
```

### The real courier

Our real courier is a program in this site's repository. In another terminal, go to `projects/resi-workshop`, and start it:

```bash
go run ./courier
```

It prints its address and the key. The key is only for practice. Then, in your project:

```bash
COURIER_URL=http://127.0.0.1:4010 COURIER_KEY=only-for-practice go test -v -run RealCourier ./courier/couriertest
```

In the PowerShell of Windows, set `$env:COURIER_URL` and `$env:COURIER_KEY` first.

Without the address, `t.Skip` ends the test, and `go test -v` shows the reason. A test that can't run should say so, and never pass silently.

### What belongs in such tests

Only what is true for both. The fake can't know when a parcel moves, and the real courier can't move one for you. So the tests create what they need, and don't expect an empty courier.

Real services often have a test system for this purpose. Run these tests against it from time to time, for example each night. If the service changes, you hear it from a test, and not from a customer.

## Try it

1. Run the tests against the courier, and look at the requests in its terminal.
2. Use a wrong key. The message says what is wrong, because of chapter 19.
3. In the fake, change `30_000` to `30_001`. The contract notices it. Undo it.

Read more: [contract tests, by Martin Fowler](https://martinfowler.com/bliki/ContractTest.html).

## Bug hunt

`All` reminds customers who haven't paid. It sends one message for each order that is neither paid nor reminded, and marks the order **after** its message was sent. If something fails for one order, the others still get their messages, and `All` returns an error that contains all errors. The text contains the number of the order. In which order the messages go out isn't promised.

The code is in `hunts/08-stand-ins`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 8
```

Think about what you need: a stub, a spy or a fake?

```go solution=08-stand-ins/remind_test.go
```

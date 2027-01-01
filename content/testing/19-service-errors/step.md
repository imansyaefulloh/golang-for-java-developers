---
title: Errors of the service
slug: service-errors
section: client
summary: Cause every error on purpose, also those that you would rarely see.
---

## What you build

The part of the client that matters on a bad day. The courier's documentation names several errors, and each needs another reaction: a wrong key needs a person, an unknown number needs a message, and a busy courier needs patience.

## Build it

```go file=courier/errors.go
```

In `send`, one line changes:

```go file=courier/client.go change
```

```go file=courier/errors_test.go
```

There are three kinds of problems, and each has its test:

- **Documented errors.** `TestErrors` and `TestInvalidParcel` check that the caller can tell them apart.
- **Strange answers.** Somebody changes a setting, and a page with HTML arrives with the status 200. `TestStrangeAnswers` asks only for an error. Which one doesn't matter.
- **A broken connection.** `panic(http.ErrAbortHandler)` lets the server hang up. In `TestAnswerBreaksOff`, the connection ends in the middle of the answer.

### Without a server

An `*http.Client` sends its requests through a `Transport`, an interface with one method. The type `transport` turns a function into one. With it, you can return any answer or error, also those that a server can't produce. `iotest.ErrReader` is a reader that always fails.

Prefer a server for normal answers. It checks more, such as headers and statuses. A transport is for the rest.

## Try it

1. In `send`, replace `response.StatusCode/100 != 2` by `response.StatusCode/100 == 9`. Now an error looks like a parcel without a number. Which tests fail? Undo it.
2. Remove the case for `429`. The message would still contain "429 Too Many Requests", and a person could understand it. Why does the test insist on `ErrBusy`? The answer is in chapter 26. Undo it.

Read more: [`http.RoundTripper`](https://pkg.go.dev/net/http#RoundTripper) and [`iotest`](https://pkg.go.dev/testing/iotest).

## Bug hunt

`Price` asks a server what a parcel costs. It sends `GET /quote` with the parameters `to` and `grams`, and the key in the header `X-Key`. Every status but 200 is an error, and so is an answer without a price. A price of 0 is fine, because some parcels are free.

The code is in `hunts/07-client`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 7
```

`httptest.NewTestServer(t, handler).Client()` gives you the client that `Price` wants.

```go solution=07-client/quote_test.go
```

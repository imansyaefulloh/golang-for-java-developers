---
title: Middleware
slug: middleware
section: pages
summary: Protect all pages in one place, and test that none was forgotten.
---

## What you build

Each handler starts with the same lines, which check the password. Somebody who adds a page must think of them. Did everybody?

Ask each page, without a password:

## Build it

```go file=shop/password_test.go
```

Only look at `TestEveryPageIsProtected` first. This is the important line of its output:

```
GET /late without a password: status 200, want 401
```

**The third bug.** Everybody can read the names of customers with late parcels. You could add the missing lines to `late`. But then the next page has the same problem. So the check moves to a place that every request must pass:

```go file=shop/password.go
```

```go file=shop/app.go change
```

```go file=shop/handlers.go change
```

A function that takes a handler and returns a handler is called **middleware**. In Java, it would be a servlet filter, or Spring Security.

Two tests belong to it:

- **The middleware alone,** with a handler that only answers 418. This test knows nothing about parcels, and has a case for each kind of wrong password.
- **The app with it.** Otherwise, somebody could remove the last line of `routes`, and the first test would still pass.

The test also asks for `/a/new/page`, which doesn't exist. It wants a 401, too. So a page that somebody adds next year is already protected.

`subtle.ConstantTimeCompare` always takes the same time for texts of the same length. With `==`, a patient attacker could measure how many letters are right.

## Try it

1. In `routes`, return `mux` directly. Six lines of the test complain. Undo it.
2. Remove the line with `WWW-Authenticate`. The page is still protected, but what would you see in a browser? Undo it.

Read more: [`http.Handler`](https://pkg.go.dev/net/http#Handler).

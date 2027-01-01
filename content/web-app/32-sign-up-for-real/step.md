---
title: Sign up for real
slug: sign-up-for-real
section: users
summary: Test the whole way from the form to the table, and clean up.
---

## What you build

So far, each part has its own tests: the handlers with a fake store, and the store without handlers. Now one test goes the whole way. You also remove what was only there to try things out.

## Build it

### One test for the whole way

```go file=internal/handlers/database_test.go
```

The form contains capital letters on purpose. The handler must change them, because the table refuses them. Neither the tests of the handler nor those of the store could find a mistake between the two.

`app.Users.(models.Users)` gets the real type out of the interface (lesson 12). The test needs it, because `ByEmail` isn't part of `UserStore`.

You don't need many tests like this. They are slower, and if one fails, you have to search for the reason. The fakes test the many small cases, and this one shows that the parts fit together.

### No counter for strangers

The number of users on the home page was useful while there was nothing else to see. But it tells everybody how many users you have, and asks the database for each visit. Remove it:

```go file=internal/handlers/pages.go change
```

```html file=templates/home.html change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

```go file=internal/models/users.go change
```

Follow the compiler here. After you remove `Count` from the interface, everything that still needs it doesn't compile. Your own list of users is `go run ./cmd/users`.

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/users_test.go change
```

### What is still missing

A public service needs more than this app has so far:

- It checks that the address belongs to the person, by sending an email there.
- It limits how often one visitor may sign up. bcrypt is slow on purpose, so many requests at once keep your server busy.

Keep both in mind if you put an app of your own online.

## Try it

1. Run all tests with `TEST_DATABASE_URL`, as in chapter 26. Without it, look for `SKIP` in the output of `go test -v ./internal/handlers`.
2. Remove `strings.ToLower` from the handler. Which tests fail?

Read more: [type assertions in Effective Go](https://go.dev/doc/effective_go#interface_conversions).

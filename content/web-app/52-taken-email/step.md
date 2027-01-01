---
title: Recognize a taken email address
slug: taken-email
section: better-errors
summary: Turn an error of the database into a helpful message.
---

## What you build

Until now, signing up with a taken address says "Something went wrong." Now the form explains what the problem is.

## Build it

### Read the error of the database

```go file=internal/models/users.go change
```

The database refuses the second row, because the column is `UNIQUE`. pgx returns a `*pgconn.PgError`, which contains the name of the rule. `errors.AsType` finds it, also if other errors are wrapped around it (lesson 18).

The function translates it into `ErrEmailTaken`. So the handlers don't have to know anything about PostgreSQL.

Why not ask first whether the address exists? Because two people could ask at the same moment, get the same "no", and both go on. The rule in the database has no such gap.

Spring throws a `DataIntegrityViolationException` here. It's the same for every rule of the table, so there you also have to look for the name.

### Show it at the field

```go file=internal/handlers/signup.go change
```

```html file=templates/sign-up.html change
```

The visitor sees the message at the field, keeps the address, and finds two ways to go on.

### An honest look at the secret

The last section worked hard to hide who has an account. This page now says it. Both can't be perfect: a form that says nothing leaves people helpless.

The strict way is to always answer "Look into your mailbox", and send an email in both cases. Then nobody learns anything, but everybody must open an email before they can start. For a photo gallery, Pigura chooses the friendly way. For a medical site, choose the strict one.

### The tests

```go file=internal/models/users_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/signup_test.go change
```

```go file=internal/handlers/database_test.go change
```

## Try it

1. Sign up twice with the same address, the second time with capital letters.
2. Change the name of the rule in `users.go` to `users_pkey`, and sign up twice again. The page only says "Something went wrong.", and the log has the details. Which test notices it?

Read more: [error codes of PostgreSQL](https://www.postgresql.org/docs/18/errcodes-appendix.html), and [`pgconn.PgError`](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn#PgError).

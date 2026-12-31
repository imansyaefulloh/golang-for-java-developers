---
title: What users may read, and what goes to the log
slug: public-errors
section: better-errors
summary: Separate messages for visitors from details for you.
---

## What you build

Every error becomes a page in the style of Pigura. Visitors read only what is meant for them. The details go to the log, and a number connects the two.

## Build it

### Two readers

An error has two readers. The visitor wants to know what to do. You want to know what broke. If you show everything, strangers learn the names of your tables and servers. If you show nothing, nobody can help.

The programs here give the first kind a type of its own. An error is secret unless somebody has decided that it's public. So a forgotten case shows too little, and never too much.

### In Pigura

```go file=internal/handlers/errors.go
```

- **`visitorError`** has a message for the visitor, and a cause for the log.
- **`handle`** takes a function that returns an error, and makes a handler of it. All errors end here, so there is one place that decides.
- **The number** is random. A visitor can tell it to you, and you find the line in the log.

```html file=templates/error.html
```

### Handlers that return errors

```go file=internal/handlers/app.go change
```

`fail` is gone. It had a trap: after `fail(w, err)`, you had to write `return`. If you forgot it, the handler went on. Now `return err` does both.

```go file=internal/handlers/form.go
```

```go file=internal/handlers/signup.go change
```

```go file=internal/handlers/signin.go change
```

```go file=internal/handlers/session.go change
```

```go file=internal/handlers/reset.go change
```

```go file=internal/handlers/user.go change
```

```go file=internal/handlers/origin.go change
```

```go file=internal/handlers/routes.go change
```

### With Spring

A controller throws an exception, and a class with `@RestControllerAdvice` catches it for the whole app:

```java spring=ErrorPages.java region=advice
```

The idea is the same. In Java, an exception flies past all the code in between. In Go, you see each `return err`.

### The tests

```go file=internal/handlers/errors_test.go
```

```go file=internal/handlers/signup_test.go change
```

```go file=internal/handlers/signin_test.go change
```

## Try it

1. In the program, let `signUp` return a wrapped public error with `fmt.Errorf("sign up: %w", …)`. The page still finds the message.
2. Break the database of Pigura, and sign in:

   ```bash
   docker compose exec db psql -U pigura -c 'ALTER TABLE users RENAME TO gone'
   ```

   The page shows a number. Find it in the log. Then repair the table:

   ```bash
   docker compose exec db psql -U pigura -c 'ALTER TABLE gone RENAME TO users'
   ```

This is the end of the fourth stage. Pigura changes its tables safely, sends emails, and helps people who have forgotten their password. Next come the galleries themselves, with real pictures.

Read more: [error handling in Go](https://go.dev/blog/error-handling-and-go).

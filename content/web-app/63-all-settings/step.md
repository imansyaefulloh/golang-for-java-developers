---
title: All settings in one place, and a main that can be tested
slug: all-settings
section: production
summary: Check every setting at the start, and stop without losing work.
---

## What you build

The app reads all settings at the start, and names everything that is wrong with them. When it has to stop, it first finishes what it has begun.

## Build it

### One type for all settings

```go file=settings.go
```

- **`readSettings`** gets a function, as in chapter 49, so the tests need no real environment.
- **`errors.Join`** collects the problems. You repair them all at once, and not one per start.
- **The defaults** are for your computer. On a server, a forgotten `DATABASE_URL` must not lead to a database that isn't there. The app sees that it runs on a server if `BASE_URL` begins with `https://`.
- **`SECURE_COOKIES`** is gone, because `BASE_URL` already says it. A setting that doesn't exist can't be wrong. Delete it from your `.env`, too.

```text file=.env.example change
```

### A main that can be tested

Until now, everything was in `main`, and no test can call `main`. So `main` keeps only what belongs to a real program, and `run` does the rest:

```go file=main.go change
```

- **`signal.NotifyContext`** ends the context when somebody presses Ctrl+C, or when Docker stops the container with `SIGTERM`.
- **`Shutdown`** accepts no new requests, and waits for the running ones. After it, `Jobs.Wait` waits for the emails.
- **`ReadHeaderTimeout`** protects you from clients that open connections and say nothing. `ListenAndServe` has no such limit. There is none for the whole request, because an upload over a slow connection may take minutes.

`Shutdown` gets a **new** context. The old one has already ended, so it would give up at once.

### With Spring

Spring Boot fills a record, and Bean Validation checks it at the start:

```java spring=PiguraSettings.java region=settings
```

The prefix `pigura` and the names give `pigura.base-url`, or `PIGURA_BASE_URL` in the environment. If something is wrong, Spring also lists all problems. It finds the record through `@ConfigurationPropertiesScan`. A web server that stops gracefully is the default since Spring Boot 3.4.

### The tests

```go file=settings_test.go
```

```go file=main_test.go
```

The test of `run` sends half a form, stops the app, and sends the rest. It must still get its answer.

## Try it

1. Start the app with wrong settings, and read all three messages:

   ```bash
   BASE_URL=https://pigura.example SMTP_USER=pigura go run .
   ```

2. Start it normally, and stop it with Ctrl+C. It says goodbye now.

Read more: [`http.Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown).

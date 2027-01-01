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

```properties file=.env.example change
```

### A main that can be tested

Until now, everything was in `main`, and no test can call `main`. So `main` keeps only what belongs to a real program, and `run` does the rest:

```go file=main.go change
```

- **`signal.NotifyContext`** ends the context when somebody presses Ctrl+C, or when Docker stops the container with `SIGTERM`.
- **`Shutdown`** accepts no new requests, and waits for the running ones. After it, `Jobs.Wait` waits for the emails.
- **`ReadHeaderTimeout`** protects you from clients that open connections and say nothing. `ListenAndServe` has no such limit.
- **`ReadTimeout`** limits the whole request with its body. Without it, a client could send a form one byte at a time, and keep a connection busy for hours.

`Shutdown` gets a **new** context. The old one has already ended, so it would give up at once.

### More time for uploads

30 seconds are plenty for a form, but not for 100 MB of photos over a slow connection. So this one handler asks for more:

```go file=internal/handlers/upload.go change
```

`http.ResponseController` changes the time limit of a single request. It reaches the writer of the server through the `Unwrap` of your log, from chapter 14.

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

```go file=internal/handlers/upload_test.go change
```

The test of `run` sends half a form, stops the app, and sends the rest. It must still get its answer. `TestSlowUpload` starts a server with a very short `ReadTimeout`, and uploads a photo more slowly than that.

## Try it

1. Start the app with wrong settings, and read all three messages:

   ```bash
   BASE_URL=https://pigura.example SMTP_USER=pigura go run .
   ```

2. Start it normally, and stop it with Ctrl+C. It says goodbye now.

Read more: [`http.Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown).

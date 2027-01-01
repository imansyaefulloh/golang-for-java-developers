---
title: The way of a request
slug: request-log
section: organizing
summary: Follow a request through all parts, and log how it ended.
---

## What you build

A request now passes through several packages. You follow it from the browser to the template and back. And the log gets better: it also shows the status and how long the answer took.

## Build it

### From the browser and back

This happens when somebody opens `/galleries/1`:

1. **The server** in `main.go` accepts the connection, and starts a goroutine for it.
2. **The middleware** for all routes comes first: the log, the protection against panics, and `HEAD`.
3. **The router** compares the path with your routes, and finds the group `/galleries`.
4. **The middleware of the group** sets `Cache-Control`.
5. **The handler** `showGallery` reads the number, and asks the model for the gallery.
6. **The view** `gallery.html` turns the gallery into HTML.

Then everything returns in the opposite order, as after any method call. So middleware can do something before and after `next.ServeHTTP`. Until now, your log only used the time before.

### Remember the status

After the handler, the log wants to know the status. But a `ResponseWriter` can only be written to. It has no method that returns the status. So the log passes on a writer of its own:

```go file=internal/handlers/log.go change
```

- **`statusWriter`** embeds the original writer (lesson 13). So it gets the three methods of the interface, `Header`, `Write` and `WriteHeader`, and is a `ResponseWriter` itself.
- **`WriteHeader`** replaces one of them. It remembers the status and passes the call on.
- **`Unwrap`** returns the original writer. That one can do more than the interface says, for example change the time limit of a request. `http.ResponseController` offers such features, and calls `Unwrap` to find them. Without it, your log would hide them from all handlers. Chapter 63 needs this.
- **`http.StatusOK`** is there from the start, because a handler that never calls `WriteHeader` answers with `200`.
- **`&`** creates a pointer. With a copy, the status would be lost (lesson 11).

This is the decorator pattern, which you know from `HttpServletResponseWrapper` and `BufferedInputStream`. Embedding saves you from writing the methods that don't change.

### In Spring

A servlet's response knows its status, so a filter doesn't have to wrap it:

```java spring=LogFilter.java region=log
```

### The order decides

`logRequests` is the first middleware in `Routes`, so it surrounds all others. If a handler panics, `Recoverer` catches it and answers `500`. The log then sees an ordinary answer.

### Logs for programs

These lines are made for people. On big systems, programs search the logs, and for them each value needs a name. The standard library has [`log/slog`](https://pkg.go.dev/log/slog) for that:

```go
slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", answer.status)
```

It writes `status=200`, or JSON if you want, and it has levels such as `Info` and `Error`, as you know them from SLF4J. Many Go services use it. Pigura stays with `log`, because you read its log yourself.

### The tests

```go file=internal/handlers/log_test.go
```

The test sends the log into a `bytes.Buffer`, which is like a `StringBuilder` that you can write to. `t.Cleanup` runs after the test, and sets the log back.

`TestLogHidesNoFeatures` calls `Flush`, which the interface doesn't have, through the log.

The last two cases of the first test need handlers that the app doesn't have. So they wrap small ones of their own.

## Try it

1. Start the app, open a few pages, and watch the log. Many browsers also ask for `/favicon.ico`, and get `404`.
2. See the way with your own eyes. Add `debug.PrintStack()` at the start of `showGallery`, with the import `runtime/debug`, and open gallery 1. Read the output from the bottom to the top: you find `logRequests`, `Recoverer`, `GetHead`, `noStore` and `showGallery`.
3. In `Routes`, put `middleware.Recoverer` before `logRequests`, and add `panic("oh no")` to `showGallery`. The browser gets `500`, but the line in the log is missing. Then undo both.
4. Delete the method `WriteHeader` of `statusWriter`, and run the tests. The code still compiles. Why?

Read more: [`http.ResponseWriter`](https://pkg.go.dev/net/http#ResponseWriter).

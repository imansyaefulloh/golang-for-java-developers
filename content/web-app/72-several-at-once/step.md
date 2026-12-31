---
title: Several downloads at once
slug: several-at-once
section: web-photos
summary: Import up to ten photos, three at a time, and stop all of them after an error.
---

## What you build

Users type several addresses, and Pigura downloads three photos at the same time. As with uploads, all of them are saved, or none.

## Build it

### A group that fails together

You know goroutines and channels from the lessons 21 to 23. Here you need three more things: a limit, the first error, and a way to stop the others. The package **`errgroup`** of the Go team has all of them:

```bash
go get golang.org/x/sync@v0.25.0
```

```go file=internal/handlers/import.go change
```

- **`SetLimit(3)`** lets `Go` wait while three downloads are running.
- **`WithContext`** gives you a context that ends after the first error. The other downloads use it, so they stop at once.
- **`Wait`** returns the first error, after all goroutines have ended. Only then is it safe to look at `saved`, and to delete.
- **`saved[i]`** belongs to one goroutine only. So there is no lock, and the race detector has nothing to say. `append` from several goroutines would be a mistake.

The photos appear in the order in which they arrive, because their names begin with the time.

In Java, you would take an `ExecutorService` with three threads and a list of `Future` objects. After an error, you would have to cancel the others yourself. Java's `StructuredTaskScope` is closer to `errgroup`, but it's only a preview in Java 21.

### Why a limit?

Ten downloads would be no problem for Go. But the memory, the disk and the network of a small server belong to all visitors. And the servers on the other side don't like ten requests at once either.

The limit holds for one form. If a hundred users import at the same time, there are three hundred downloads. A public service would need a limit for all together, for example with a channel (lesson 23).

```go file=internal/handlers/galleries.go change
```

```go file=internal/handlers/routes.go change
```

```html file=templates/edit-gallery.html change
```

### The tests

```go file=internal/handlers/import_test.go change
```

In `TestImportThreeAtOnce`, the server answers only when three requests are there. If the downloads ran one after the other, the test would wait forever.

```bash
go mod tidy
```

## Try it

1. Import three photos at once. In the log, the time of the request is about that of the slowest photo, not of all together.
2. Add an address that doesn't work. No photo is saved.
3. Set `atOnce` to 1, and compare the times.

### The end, and what comes next

You have built a complete web app: pages, users, emails, photos, a server with HTTPS, and backups. You have attacked it many times, and closed what was open.

Before you invite strangers, add what this course has only named: a limit for attempts to sign in, a check of new email addresses, a limit for the photos of each user, removing the place from photos, and a way to report them.

The best next step is something of your own. Take Pigura as a start, or begin with an empty folder.

Read more: [`errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup).

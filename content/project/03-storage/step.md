---
title: Storage behind an interface
slug: storage
summary: Describe what a store can do, and write one that keeps links in memory.
---

## What you build

The app needs a place for its links. You describe that place with an interface and write a first version in memory. In step 5, a database takes its place, and the rest of the app doesn't notice.

The programs here try the version in memory: a code that is taken, a code that doesn't exist, and 100 visits, 99 of them at the same time.

## Build it

First the link, its errors and the interface:

```go file=internal/link/link.go
```

```java spring=LinkStore.java region=store
```

`ErrNotFound` and `ErrCodeTaken` are values that callers can compare with `errors.Is`. Each store returns the same ones, so the rest of the app doesn't have to know a database's own errors.

The first parameter `ctx` ends the work early if the visitor leaves or time runs out. The version in memory doesn't need it, but the database will.

Now the version in memory:

```go file=internal/memory/memory.go
```

Three things to notice:

- Nothing says `implements`. A `*Store` has the methods of `link.Store`, and that's enough.
- A web server handles many requests at the same time, each in its own goroutine. The mutex protects the map from them.
- `l.Visits++` changes a copy. `s.links[code] = l` puts it back.

In Spring, you might use Spring Data, which writes the repository for you. In Go, you usually write these few methods yourself.

## Try it

1. Run both programs here.
2. In Go's `store.go`, remove the line `s.links[code] = l` from `Visit`. How many visits are left?
3. In your project, run `go vet ./...`. It compiles all packages and looks for typical mistakes. No output means that everything is fine.

Read more: [interfaces in "Effective Go"](https://go.dev/doc/effective_go#interfaces).

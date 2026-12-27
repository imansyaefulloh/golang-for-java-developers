---
title: "context and cancellation"
slug: context-and-cancellation
section: concurrency
summary: Stop scanning a book when the library closes.
---

## The task

Scan a book with ten pages. Each page takes 200 milliseconds, but the library closes after 500. Stop in time, and say how many pages are finished.

## How Go does it

You can't stop a goroutine from the outside. There is no `interrupt()`, and you don't get a thread object. Instead, you give a function a **context**, and the function checks whether it should stop.

```go
func scan(ctx context.Context) error
```

A context mainly answers one question: is it over? `ctx.Done()` returns a channel that is closed at that moment, so it fits into a `select`. `ctx.Err()` then says why: `context.DeadlineExceeded` if the time is up, or `context.Canceled` if someone called `cancel`.

You get a context by adding something to an existing one. `context.Background()` is the empty one at the start, usually in `main`.

- `context.WithTimeout` ends after a certain time.
- `context.WithCancel` ends when you call the function `cancel` that it returns.

This forms a tree. If a context ends, all contexts made from it end, too. So `scanBook` passes its context on to `scan`, and one signal at the top reaches every function below.

Compare this with Java. An interruption belongs to a thread, and any code in that thread can swallow it. A context is an ordinary parameter. You see in the signature which functions can be stopped, and one context can cover many goroutines.

Many functions of the standard library accept a context, above all for HTTP requests and databases. There you pass it on, and the waiting is done for you.

By convention, the context is the first parameter and is called `ctx`.

## Watch out for

- **A context doesn't force anything.** A function that never looks at `ctx` runs to its end. In a long calculation, check `ctx.Err()` now and then.
- **Always call `cancel`,** best with `defer` in the next line. It frees the timer, and calling it twice does no harm.
- **Don't store a context in a struct,** and don't pass `nil`. Pass it from function to function.

## Try this

1. Change the time limit to 3 seconds. All pages get done.
2. Replace `scan(ctx)` by `scan(context.Background())`. Nobody hears the signal now.
3. Undo that. Before calling `scanBook`, add `time.AfterFunc(300*time.Millisecond, cancel)`. Now the context ends for another reason, so the last line is missing. Print `err` to see it.

Read more: [the `context` package](https://pkg.go.dev/context) and [Go concurrency patterns: context](https://go.dev/blog/context).

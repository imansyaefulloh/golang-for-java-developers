---
title: "defer, panic and recover"
slug: defer-panic-and-recover
section: errors
summary: Lock every room again, even if something goes wrong inside.
---

## The task

Clean some rooms. Each one must be locked again afterwards, also if there is nothing to do, and even if the work ends with a crash.

## How Go does it

`defer` in front of a call postpones it until the surrounding function ends:

```go
unlock(room)
defer lock(room)
```

It doesn't matter how the function ends: at the last line, with an early `return`, or with a panic. That makes `defer` the counterpart of `finally` and of try-with-resources. The cleanup stands directly below the line that makes it necessary, so you see at once that nothing was forgotten.

You will find it wherever something is opened: `defer file.Close()`, `defer mutex.Unlock()`.

Several deferred calls run in reverse order, the last one first. That is also the order in which try-with-resources closes things.

`panic` stops the normal flow, as lesson 17 mentioned. The function ends, its deferred calls run, then those of its caller, and so on up to `main`. At the end, the program stops with a stack trace.

`recover` stops a panic on its way. It only works inside a deferred function, and returns the value that was given to `panic`, or `nil` if there was none. In the program, `safely` uses it to turn a crash into an ordinary error. For that, it needs a named result, `err`, which the deferred function can still change.

This looks like `try` and `catch`, but it's used far less. A typical place is a server, where a crash in one request shouldn't end the whole program. Go's HTTP server does this for you.

## Watch out for

- **`defer` waits for the function, not for the block.** In a loop, the calls pile up until the function ends. If you open many files in a loop, move the loop's body into a function of its own.
- **Arguments are evaluated at once.** `defer fmt.Println(n)` prints the value that `n` has at this line, not the one at the end.
- **`os.Exit` skips deferred calls.** They also don't run if the program is killed.
- **A panic in another goroutine can't be recovered here.** `recover` works only in the goroutine that panics.

## Try this

1. Remove the word `defer` before `lock(room)`. The program still compiles. When are the rooms locked now?
2. Undo that. Before `clean("kitchen", …)`, add a loop: `for i := range 3 { defer fmt.Println("later", i) }`. When and in which order do the lines appear?
3. Undo that, and remove the `if` block from `clean`. Now `clean("cellar", nil)` crashes at `windows[0]`, and the cellar is still locked.

Read more: [defer, panic, and recover](https://go.dev/blog/defer-panic-and-recover) and [defer in "Effective Go"](https://go.dev/doc/effective_go#defer).

---
title: "Wrapping and inspecting errors"
slug: wrapping-errors
section: errors
summary: Add context to an error, and still find out what caused it.
---

## The task

Cook three recipes. One works, one has a bad amount, and one doesn't exist. Print what went wrong, and give advice that fits the cause.

## How Go does it

In lesson 17, an error was only a message. Often the caller also wants to react to a certain error. There are two ways to make an error recognizable:

- **A variable,** if there is nothing more to say: `var ErrUnknown = errors.New(…)`. Such names start with `Err`.
- **A type,** if the error carries data. Any type with the method `Error() string` is an error. Such names end with `Error`.

On its way up, an error usually gets more context. In Java, you put the old exception into a new one as its cause. In Go, `%w` in `fmt.Errorf` does the same:

```go
fmt.Errorf("cook: %w", err)
```

The new error has a longer message and still contains the old one. This is called **wrapping**. The result reads like a path from the outside to the cause: `cook pizza: unknown recipe`.

To look for a cause, don't use `==`, because it sees only the outermost error. These functions search the whole chain:

- `errors.Is(err, ErrUnknown)` asks whether a certain error is in it.
- `errors.AsType[AmountError](err)` looks for an error of a type, and returns it with a second result, `ok`.

`AsType` is new since Go 1.26. In older code, you will find `errors.As`, which stores what it finds in a variable:

```go
var bad AmountError
if errors.As(err, &bad) { … }
```

Java's `catch` looks only at the outermost exception. For the cause, you call `getCause()` yourself, as the Java program does.

## Watch out for

- **`%v` instead of `%w` cuts the chain.** The message is the same, but `errors.Is` finds nothing. Use `%v` only to hide the cause on purpose.
- **What you wrap becomes a promise.** Callers may start to depend on the inner error, so changing it later can break their code.
- **Don't repeat "failed to" at each level.** `cook pizza: unknown recipe` says enough. "Error: failed to cook: failed to read" gets longer without saying more.

## Try this

1. Replace `%w` by `%v`. The messages stay, but the advice disappears.
2. Undo that, and write `err == ErrUnknown` instead of `errors.Is(err, ErrUnknown)`.
3. Wrap once more: in `main`, add `err = fmt.Errorf("dinner: %w", err)` before the error is printed. Everything still works.

Read more: [working with errors in Go 1.13](https://go.dev/blog/go1.13-errors) and [the `errors` package](https://pkg.go.dev/errors).

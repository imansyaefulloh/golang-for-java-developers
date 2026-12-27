---
title: "Errors instead of exceptions"
slug: errors-instead-of-exceptions
section: errors
summary: Return errors as ordinary values, and handle them where they happen.
---

## The task

Turn a text into an age, and refuse texts that aren't numbers and ages that aren't possible.

## How Go does it

In Go, an error is an ordinary value. A function that can fail returns it as its last result, next to the actual one:

```go
age, err := parseAge("42")
if err != nil {
	// handle the problem
}
```

`nil` means that nothing went wrong. This `if` directly after the call is the most common pattern in Go. It takes the place of `try` and `catch`, and you can see in the code which calls can fail.

The type `error` is a small interface with one method, `Error() string`. `fmt.Errorf` creates an error from a formatted text, and `errors.New` from a plain one. When a function fails, it usually returns the zero value for its other results, here `0`.

Failures return early, and the successful path continues without extra indentation. That's why `main` uses `continue` instead of `else`.

Compared with Java:

- There are no checked and unchecked exceptions. The result type `(int, error)` tells callers that `parseAge` can fail.
- An error doesn't travel up by itself. Each function decides whether to handle it or to return it.
- An error has no stack trace. A good message therefore says what failed. It starts with a lowercase letter and has no full stop, because it often becomes part of a longer message.

Go does have `panic`, which stops the program with a stack trace. It is meant for mistakes in the program itself, such as an index outside a slice, and not for wrong input.

## Watch out for

- **Errors can be ignored silently.** An exception that nobody catches ends the program. In Go, `age, _ := parseAge("abc")` just goes on with `0`. Calling `parseAge("abc")` without using its results compiles too.
- **Check `err` before you use the other result.** If there was an error, `age` isn't a real answer.
- **`panic` isn't Go's `throw`.** Other Go developers expect an `error` for everything that can normally go wrong.

## Try this

1. In `main`, write `age, _ := parseAge(text)`, and remove the whole `if` block. How old is "abc" now?
2. Undo that. In `parseAge`, replace the second `return 0, …` with `panic("impossible age")`, and compare the output.
3. Add `" 7"`, with a space, to both lists. Both languages refuse it. In Go, `strings.TrimSpace(text)` helps. Import `strings` for it.

Read more: [error handling in Go](https://go.dev/blog/error-handling-and-go) and [errors in "Effective Go"](https://go.dev/doc/effective_go#errors).

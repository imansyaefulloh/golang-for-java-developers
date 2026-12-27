---
title: "Functions and multiple return values"
slug: functions
section: basics
summary: Split a restaurant bill with a function that returns two results.
---

## The task

Add up a restaurant bill and split it between friends. Print what each person pays and what is left over.

## How Go does it

A function starts with `func` and stands directly in the file. The types come after the names, and the result type comes last. If neighboring parameters have the same type, you write it once:

```go
func split(total, n int) (int, int)
```

The second pair of parentheses lists the results. A Go function can return several values, without a class or record to hold them. The caller receives them in the same order:

```go
share, rest := split(total, 4)
```

This is not a pair object that you could store in one variable. The function simply has two results. If you don't need one of them, write `_` in its place.

You will see two results most often where one of them is an error. Lesson 17 is about that.

`prices ...int` accepts any number of values, like `int... prices` in Java. Inside the function, `prices` is a list.

Some things that Java has are missing on purpose:

- **Overloading:** two functions in a package can't share a name, even if their parameters differ. Go code uses different names, such as `split` and `splitEqually`.
- **`static`:** functions don't belong to a class, so the word isn't needed.
- **`throws`:** there are no exceptions to declare.

Arguments are copied, as in Java. If `split` changes `total`, the caller doesn't notice.

## Watch out for

- **Take all results or none.** `share := split(total, 4)` doesn't compile, because two results need two names. But `split(total, 4)` alone on a line compiles, and drops both.
- **More than two or three results are hard to read.** The caller sees only their order. Two results of the same type are easy to swap, and the compiler can't help. A struct with named fields is then better, as in Java.
- **`:=` needs at least one new name on its left.** That's why the last call of `split` uses `=`: `share` exists already, and `_` is not a new name.

## Try this

1. Write `share := split(total, 4)` and read the error.
2. Name the results: `(share, rest int)`. The program works as before, but the function now documents what it returns.
3. Split the bill between 0 people. Go stops the program, much like Java's `ArithmeticException`.

Read more: [functions in "A Tour of Go"](https://go.dev/tour/basics/4) and [multiple return values in "Effective Go"](https://go.dev/doc/effective_go#multiple-returns).

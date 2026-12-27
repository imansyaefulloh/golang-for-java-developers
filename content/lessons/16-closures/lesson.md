---
title: "Closures and function values"
slug: closures
section: modeling
summary: Hand out ticket numbers with a function that remembers the last one.
---

## The task

Two counters hand out ticket numbers, and each one remembers its own. Then sort some names by their length, and keep the short ones.

## How Go does it

Functions are values. You can store them in variables, pass them on, and return them. Their type looks like their declaration without a name: `func(a, b string) int`.

In Java, a lambda always belongs to an interface such as `Supplier` or `Comparator`, and you call its method: `next.get()`. In Go, you call the variable directly: `next()`.

A function without a name is written like any other:

```go
func(a, b string) int {
	return len(a) - len(b)
}
```

There is no short form with `->`, so the types and `return` are always written.

A function that uses variables from around it is a **closure**. The variables themselves are shared, not their values. That's why `n++` in `tickets` works. The last function in the program uses `limit` in the same way.

Java refuses to change them. It lets a lambda use a local variable only if the variable never changes. The Java program therefore keeps the number in an `AtomicInteger`.

Each call of `tickets` creates a new `n`. The two counters don't influence each other, and `n` lives as long as its function.

A function is often all you need where Java would use a small class with one field and one method.

You can also use a method as a value. `cart.Add` without parentheses is a function that remembers its cart, like `cart::add` in Java.

`slices.DeleteFunc` changes the slice that you give it. Like `append`, it returns the new one, so the result goes back into `names`.

## Watch out for

- **A closure sees later changes.** If a function uses `price` and you change `price` before calling it, it uses the new value. Java's rule rules this out.
- **Loop variables are safe now.** Since Go 1.22, each round of a `for` loop has new variables. Older texts warn about functions that all see the last value.
- **A function variable can be `nil`,** and calling it stops the program. Two functions can't be compared with `==`, only with `nil`.

## Try this

1. Move `n := 0` out of `tickets` and write `var n = 0` above it, outside of any function. Now both counters share their numbers.
2. In Java, replace the `AtomicInteger` by `int n = 0` and use `++n`. Read the error.
3. Collect three functions in a loop with `for i := range 3`, each printing `i`, and call them afterwards. They print 0, 1 and 2.

Read more: [function closures in "A Tour of Go"](https://go.dev/tour/moretypes/25) and [the change to loop variables in Go 1.22](https://go.dev/blog/loopvar-preview).

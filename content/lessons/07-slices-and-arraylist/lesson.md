---
title: "Slices compared with ArrayList"
slug: slices-and-arraylist
section: basics
summary: Keep a growing list of numbers, and take a part of it.
---

## The task

Keep a list of daily step counts, add two more days, and print the last week with its average.

## How Go does it

Go's everyday list is the **slice**. `[]int` is a slice of `int`, and it is part of the language, so there is nothing to import. It holds the numbers themselves, while an `ArrayList<Integer>` holds references to objects.

A slice is a small value with three parts: a reference to an array, a length and a capacity. The array holds the elements. The capacity says how far the slice can grow before it needs a larger array.

```go
steps = append(steps, 10200)
```

`append` adds elements and *returns the new slice*. If the array is full, it first copies everything into a larger one, much like `ArrayList` does internally. That's why the result is assigned back to the variable.

`steps[a:b]` takes the part from index `a` up to, but not including, `b`. Without a number, it starts at the beginning or goes up to the end. Like Java's `subList`, this copies nothing.

`len(steps)` is a built-in function, not a method. `range` gives the index and the value of each element, and `_` ignores the one you don't need. An index outside the slice stops the program, as Java does with an exception.

A slice variable without a value is `nil` and has length 0. You can use `append` and `range` on it right away, so there's no need to create an empty list first.

Go also has arrays with a fixed length, such as `[7]int`. You will rarely need them directly.

## Watch out for

- **Parts share memory.** If you change `lastWeek[0]`, you also change `steps`. This is the same with `subList`.
- **`append` can overwrite the original.** If you append to a part, and its array still has room, the new value replaces an element of the longer slice. Use `slices.Clone` when you need a separate copy.
- **A function can't grow its caller's slice.** It receives its own copy of the three parts, so the caller doesn't see the new length. Return the new slice, as `append` does.

## Try this

1. Add `lastWeek[0] = 0` before the loop, and print `steps` at the end. In Java, use `lastWeek.set(0, 0)`. Both lists change.
2. Add these lines at the end of `main`. Which day was overwritten?

   ```go
   two := append(steps[:2], 99)
   fmt.Println(two, steps)
   ```

3. Print `len(steps), cap(steps)` before and after the line with `append`. The capacity grows by more than two, so the next days fit without copying.

Read more: [Go slices: usage and internals](https://go.dev/blog/slices-intro) and [the `slices` package](https://pkg.go.dev/slices).

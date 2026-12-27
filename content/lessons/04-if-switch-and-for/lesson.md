---
title: "if, switch and for"
slug: if-switch-and-for
section: basics
summary: Describe a day in a café with Go's three control structures.
---

## The task

Print what a café serves at different times of the day, whether there is live music, and how many tables 18 guests fill.

## How Go does it

Go has only one word for loops: `for`. It covers all of Java's kinds.

```go
for i := 0; i < 3; i++ {} // counting
for guests >= 4 {}        // while
for {}                    // endless
for i := range 3 {}       // 0, 1, 2
```

`range` also goes through lists, which lesson 7 shows. There is no `do … while`. Use an endless `for` with a `break` instead.

Conditions have no parentheses, but the braces are always required, also around a single line.

An `if` can start with a short statement, such as `rest := 4 - guests;`. The variable then exists only inside this `if` and its `else`. You will see this often, because it keeps short-lived variables out of the rest of the function.

`switch` differs from the old Java `switch` in two ways. A case ends by itself, so there is no `break` to forget. And a case can list several values. Java's newer form with `->` works the same way.

Without a value, `switch` checks conditions from top to bottom and takes the first true one. Go programmers use this instead of a long chain of `else if`.

Unlike Java's, Go's `switch` is a statement and has no result. The program therefore changes `menu` inside the cases. There is no `?:` operator either, so this also takes an `if`.

## Watch out for

- **`tables++` is a statement, not a value.** `x := tables++` doesn't compile, and `++tables` doesn't exist.
- **`break` inside a `switch` leaves the `switch`,** not the loop around it. To leave the loop, give it a label, as in Java.
- **A variable from an `if` is gone after it.** Declare it before the `if` when you need it later.
- **`:=` in an inner block can hide a variable.** If `menu` exists outside, `menu := "tea"` inside an `if` creates a second `menu`, and the outer one keeps its value. Java refuses this for local variables, but Go compiles it if the second one is used. Use `=` to change the outer one.

## Try this

1. Add the line `fallthrough` after `menu = "breakfast"`. What does the café serve at 10:00 now?
2. Replace the first line of the first loop with `for hour := range 5 {`. What time does the loop start?
3. Remove `guests -= 4`. The loop never ends, and the site stops the program after 15 seconds.

Read more: [flow control in "A Tour of Go"](https://go.dev/tour/flowcontrol/1) and [control structures in "Effective Go"](https://go.dev/doc/effective_go#control-structures).

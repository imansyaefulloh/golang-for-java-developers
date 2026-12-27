---
title: "Constants and iota"
slug: constants-and-iota
section: basics
summary: Number the sizes of a coffee cup, where Java would use an enum.
---

## The task

A café sells coffee in three sizes. Print the price of each size, how many stamps a loyalty card has, and what ten small coffees cost.

## How Go does it

`const` declares a value that is known when the program is compiled. Only numbers, strings, characters and booleans can be constants. A list or a struct can't, so there is no equivalent of a `static final List`.

A constant without a type is **untyped**. It takes the type it needs in each place. That's why `cups` can be added to an `int` and also multiplied by a price with decimals. A Java constant always has one type.

Go has no `enum`. The usual replacement has two parts: a type of its own, and a group of numbered constants.

```go
type Size int

const (
	Small Size = iota
	Medium
	Large
)
```

`type Size int` creates a new type that is stored as an `int`. The compiler doesn't mix it up with other numbers, so `float64(size)` needs a conversion.

`iota` counts the lines in a `const` group, starting at 0. A line without a value repeats the expression of the line above, so `Medium` is `1` and `Large` is `2`. The counter starts again in each group. To start at 1, write `iota + 1`.

This is much less than a Java `enum`. The constants are only numbers. They have no names at run time, no fields and no `values()`. The program therefore has a function `name`, and it loops from the first to the last constant.

## Watch out for

- **Any number fits.** `var s Size = 42` compiles, although there is no such size. Handle unknown values, as `name` does with its last line.
- **The compiler doesn't check that a `switch` is complete.** If you add a size, nothing reminds you to extend `name`.
- **A new constant in the middle changes the numbers after it.** If you store the numbers in a file or database, add new ones at the end, or write the values yourself.

## Try this

1. Print `Large` with `fmt.Println(Large)`. Java would print the name.
2. Add `Huge` after `Large`, and let the loop run up to `Huge`. The program compiles, but what is the new size called?
3. Change `const cups = 10` to `cups := 10`. Now it is a variable of type `int`, and one of the two calculations no longer compiles.

Read more: [constants in "A Tour of Go"](https://go.dev/tour/basics/15) and [iota in the Go specification](https://go.dev/ref/spec#Iota).

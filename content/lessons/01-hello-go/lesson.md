---
title: "Hello, Go: program structure and variables"
slug: hello-go
section: basics
summary: See how a Go program is put together, and declare your first variables.
---

## The task

Print a short message about a cinema booking: who booked, how many tickets, what they cost, and whether they are paid.

## How Go does it

A Go program needs no class. It starts in the function `main` of the package `main`, and functions and constants can stand directly in a file. `main` takes no parameters and returns nothing.

`import "fmt"` makes the package `fmt` available, and its functions are then called with the package name in front, as in `fmt.Println`. Java's `System.out` needs no import, but Go has no such exception for printing.

There are two common ways to declare a variable:

```go
tickets := 3  // name and value, the compiler finds the type
var paid bool // name and type, without a value
```

The first is the usual one inside functions, and works much like `var tickets = 3` in Java. In the second, the type comes *after* the name. The variable is ready to use, because Go gives every variable without a value the **zero value** of its type: `false` for `bool`, `0` for numbers and `""` for strings. Java does this for fields, but refuses to read a local variable that has no value yet.

Constants use `const`, and several can share one pair of parentheses. By convention, their names look like any other name, so it's `ticketPrice` and not `TICKET_PRICE`.

Two smaller differences:

- `Println` puts a space between its arguments, so you rarely join strings with `+`.
- Lines end without semicolons. The official tool `gofmt` indents with tabs and lines up the code, so Go code looks the same in every project.

## Watch out for

- **Unused variables and imports don't compile.** Java accepts both, and at most your editor warns you.
- **`:=` declares, `=` assigns.** Writing `tickets := 5` a second time in the same block is an error, because nothing new is declared. Use `tickets = 5`.
- **`:=` only works inside functions.** Outside, use `var` or `const`.
- **The opening brace stays on the same line.** Go adds semicolons at line ends by itself, so a `{` on its own line after `func main()` is a syntax error.

## Try this

1. Add `discount := 5` to the Go program and run it. Read the error, then subtract the discount from the total.
2. Give `customer` a number on a new line: `customer = 42`. Do the same in Java and compare the messages. Neither language lets a variable change its type.
3. Declare `var seat string` in Go and print it with `fmt.Printf("Seat: %q\n", seat)`. The `%q` adds quotes, so you can see the empty string.

Read more: [program structure in "A Tour of Go"](https://go.dev/tour/basics/1) and [variable declarations in the Go specification](https://go.dev/ref/spec#Variable_declarations).

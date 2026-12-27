---
title: "nil compared with null"
slug: nil-and-null
section: errors
summary: See where nil works like an empty value, and where it still crashes.
---

## The task

Look up phone numbers in an address book. One contact has a number, one has none, and one isn't in the book.

## How Go does it

`nil` is the zero value of these types: pointers, slices, maps, channels, functions and interfaces. All others can't be `nil`. A `string`, an `int` or a struct always has a value, so a whole group of null checks disappears.

What you can do with `nil` depends on the type:

- **Slice:** `len`, `range` and `append` work. Reading an element stops the program.
- **Map:** `len`, `range` and reading work. Writing stops the program.
- **Pointer:** you can compare it. Using what it points to stops the program.
- **Function:** you can compare it with `nil`. Calling it stops the program.

A `nil` slice behaves like an empty one. `Contact` therefore needs no constructor that creates a list, and functions return `nil` when they have found nothing. Ask for `len(phones) == 0` and not for `phones == nil`, because both an empty and a `nil` slice have the length 0.

More surprising is that you can call a method on a `nil` pointer. The receiver is an ordinary argument, and it may be `nil`. `FirstPhone` checks that itself, so `book["Rani"].FirstPhone()` works. In Java, the call would already fail. Use this only where "nothing" has a clear meaning.

Go has no `Optional`. If a value can be missing, a function returns a second result, `ok` or `err`, or a pointer that can be `nil`.

## Watch out for

- **An interface with a `nil` pointer inside isn't `nil`.** An interface holds two things: a type and a value. It is `nil` only if both are missing. This function never returns `nil`, although it looks that way:

  ```go
  func check() error {
  	var problem *MyError
  	return problem
  }
  ```

  The result has the type `*MyError`, so `check() != nil` is always true. Write `return nil` instead, and use `error` for the variable, not `*MyError`.
- **Go doesn't warn you about a possible `nil`,** just like Java. Check pointers that come from a map or from a function.

## Try this

1. Remove `c == nil ||` from `FirstPhone`. Which contact causes the crash?
2. Undo that, and add a contact to the old book: `old["Dewi"] = dewi`.
3. Add these lines at the end of `main`. The two answers differ:

   ```go
   var nobody *Contact
   var value any = nobody
   fmt.Println(nobody == nil)
   fmt.Println(value == nil)
   ```

Read more: [why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error) and [the zero value in the Go specification](https://go.dev/ref/spec#The_zero_value).

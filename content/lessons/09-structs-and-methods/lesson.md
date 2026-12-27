---
title: "Structs and methods instead of classes"
slug: structs-and-methods
section: modeling
summary: Build a bank account from a struct, methods and an ordinary function.
---

## The task

Create a bank account, make two deposits, and print a statement with the deposits and the balance.

## How Go does it

Go has no classes. A **struct** holds the data, and methods are declared outside of it:

```go
type Account struct {
	owner   string
	balance int
}

func (a *Account) Deposit(n int) {
	a.balance += n
}
```

The part in front of the method's name is the **receiver**. It plays the role of `this`, but you choose its name, usually one or two letters. Inside the method, you always write it: `a.balance`, never only `balance`.

The `*` makes the receiver a pointer, so the method changes the account it was called on. Later lessons explain pointers in more detail. For now, use `*` when a method changes something.

There are no constructors either. By convention, a function called `NewAccount` creates an `Account`. `&Account{owner: owner}` builds the struct and returns a pointer to it, which is closest to a Java reference. Fields that you leave out get their zero value: `balance` starts at `0`, and `deposits` is an empty slice, ready for `append`.

Instead of `public` and `private`, the first letter decides. `Deposit` can be used from other packages, and `balance` can't. The border is the package, not the type, so all code in the same package can reach `balance`.

Go also has no method overloading and no inheritance. Types are combined in other ways, which have their own lessons.

## Watch out for

- **Assignment copies a struct.** In Java, `var b = a` gives you a second reference to one object. In Go, that is only true for pointers. If `a` is a struct, `b` is a new struct with its own fields.
- **Methods without `*` work on a copy.** Their changes to fields are lost, and the compiler doesn't warn you.
- **Nobody has to call `NewAccount`.** Any code can write `Account{}` or `var a Account`. Design your types so that this either works or is clearly documented.

## Try this

1. Change the receiver of `Deposit` to `(a Account)`, and run the program. Where did the deposits go?
2. Undo that. After the second deposit, add `other := *account` and `other.Deposit(500)`. The first account keeps its balance. Then remove the `*`, and both names mean the same account.
3. At the end of `main`, add `var empty Account`, then deposit something and print its statement. It works without `NewAccount`.

Read more: [methods in "A Tour of Go"](https://go.dev/tour/methods/1) and [constructors in "Effective Go"](https://go.dev/doc/effective_go#composite_literals).

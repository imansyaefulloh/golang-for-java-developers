---
title: "Pointers"
slug: pointers
section: modeling
summary: Decide yourself whether a function gets a book or a copy of it.
---

## The task

Raise the price of a book, change it through a second name, make a copy, and sell one from the stock.

## How Go does it

In Java, the type decides. A variable of a class type holds a reference to an object, and an `int` holds the number itself. You can't choose.

In Go, every variable holds the value itself, also for structs. If you want to refer to a value that lives elsewhere, you use a **pointer**, and you can see it in the code:

- `*Book` is the type "pointer to a `Book`".
- `&novel` gives you a pointer to `novel`.
- `*stock` is the value that the pointer `stock` points to.

A function always gets a copy of its arguments. `raise` gets a copy of the pointer, which still points to the caller's book. That is exactly what Java does with a reference.

For fields, Go follows the pointer by itself. You write `b.price`, and not `(*b).price`.

`sell` shows something that Java can't do. A pointer to a number lets a function change the caller's variable. In practice, returning the new number, as the Java program does, is often clearer.

`second := novel` copies the whole struct. In Java, you would have to write that yourself.

A pointer without a value is `nil`, like `null` in Java. Using its fields stops the program.

Pointers are safe here. You can't calculate with them, and a garbage collector frees the memory. A function may also return a pointer to its own local variable, because the variable lives as long as something points to it.

## Watch out for

- **Don't use pointers everywhere to be fast.** Copying a small struct costs little. Use a pointer when a function should change the value, or when "no value" must be possible.
- **`==` on two pointers asks whether they point to the same variable,** like `==` on two objects in Java. `*a == *b` compares the contents.
- **Slices and maps rarely need a pointer.** They already refer to shared memory. Lesson 7 shows the one exception, a slice that grows.

## Try this

1. Change `raise` to take `b Book`, and call it with `raise(novel, 10)`. The book keeps its old price.
2. Add `fmt.Println(gift.price)` at the end. Go's message is the counterpart of a `NullPointerException`.
3. After `same.price = 95`, print `same == &novel`. Then print `second == novel`, once before and once after its price changes.

Read more: [pointers in "A Tour of Go"](https://go.dev/tour/moretypes/1) and [pass by value in the Go FAQ](https://go.dev/doc/faq#pass_by_value).

---
title: "Interfaces without implements"
slug: interfaces
section: modeling
summary: Compare delivery prices through an interface that no type mentions.
---

## The task

Find the cheapest way to deliver a parcel: a bike costs more for each kilometer, and the post has a fixed price.

## How Go does it

A Go interface lists methods, as in Java. The difference is on the other side. `Bike` and `Post` don't say that they implement `Delivery`. They have the method `Price` with the right parameters and result, and that is enough.

The compiler checks this where you use a `Bike` as a `Delivery`. So it is as strict as Java, but there is no `implements` that ties the two types together.

This changes how interfaces are used. In Java, whoever writes a class decides which interfaces it has. In Go, whoever *needs* something can write the interface, even for types from other packages that they can't change.

Go interfaces are therefore usually small, often with a single method, and they are declared next to the code that uses them. You also write them later: first the types, and an interface when a function has to work with several of them.

You already use one. `fmt.Println` checks whether a value has this method, and prints its result if so:

```go
String() string
```

The interface is called `fmt.Stringer`, and it plays the role of `toString`. `Bike` never mentions it.

An interface without methods fits every value. It is written `any`, and comes closest to Java's `Object`.

To get from an interface back to the type inside, use a **type assertion**. Its second result says whether it worked:

```go
bike, ok := best.(Bike)
```

## Watch out for

- **A typing mistake in a method name shows up elsewhere.** Java's `@Override` complains at the method. Go complains where the type is used, or never, if nothing uses it that way.
- **With pointer receivers, only the pointer fits.** If `Price` belongs to `*Bike`, then `&Bike{}` is a `Delivery`, and `Bike{}` isn't.
- **Don't write an interface for each type,** such as `UserService` with a single `UserServiceImpl`. Wait until a second type needs it.

## Try this

1. Rename the method of `Bike` to `Cost`. Which line does the compiler complain about?
2. Undo that, and change the receiver of `Bike`'s `Price` to `(*Bike)`. Read the error, then repair it with `&Bike{}`.
3. Remove the `String` method of `Post`. The program still compiles, but the output changes.

Read more: [interfaces in "A Tour of Go"](https://go.dev/tour/methods/9) and [interfaces in "Effective Go"](https://go.dev/doc/effective_go#interfaces).

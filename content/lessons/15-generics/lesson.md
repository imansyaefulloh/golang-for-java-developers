---
title: "Generics"
slug: generics
section: modeling
summary: Write one function and one stack that work for many types.
---

## The task

Find the largest of some numbers and the last of some words with the same function. Then wash a stack of plates from top to bottom.

## How Go does it

Type parameters stand in square brackets after the name:

```go
func largest[T cmp.Ordered](…) T
type Stack[T any] struct { … }
```

Each one has a **constraint**, which says what the type must be able to do. It takes the place of Java's `extends`. `any` allows every type. `cmp.Ordered` from the standard library allows all types with `<` and `>`, which are numbers and strings. `comparable` allows types with `==`, for example as map keys.

Constraints are interfaces. They can list methods, as in lesson 12, or types:

```go
type Number interface {
	~int | ~float64
}
```

The `~` also includes types that are stored that way, such as `type Celsius float64`.

When you call `largest(17, 42, 8)`, Go works out `T` by itself, as Java does. For a type, you write it down: `Stack[string]`.

There are two differences to Java's generics:

- **No boxing.** `Stack[int]` stores numbers directly. Java needs `Stack<Integer>`.
- **No type erasure.** The type parameter still exists at run time, so a `Stack[int]` and a `Stack[string]` are different types there, too.

Go has no wildcards such as `? extends Number`, and a `[]Bike` is never a `[]Delivery`. You have to copy the elements into a new slice.

`var zero T` gives you the zero value of any type. Together with a second result, that replaces Java's `Optional` here.

## Watch out for

- **You don't need generics as often as in Java.** Slices and maps are generic already, and `slices` and `maps` have the usual functions. For different behavior, an interface is the better tool.
- **Older texts say that methods can't have type parameters of their own.** They can since Go 1.27. Methods in interfaces still can't.
- **`largest` needs at least one value.** That's why its first parameter is separate. With only `others ...T`, passing an empty slice, as in `largest(empty...)`, would compile and then crash.

## Try this

1. Call `largest(true, false)`. The error names the constraint.
2. Call `largest(17, 4.5)`, and print the result with `%T`. Which type did Go choose?
3. Print `fmt.Printf("%T\n", plates)`. In Java, `plates.getClass()` knows only `Stack`.

Read more: [an introduction to generics](https://go.dev/blog/intro-generics) and [when to use generics](https://go.dev/blog/when-generics).

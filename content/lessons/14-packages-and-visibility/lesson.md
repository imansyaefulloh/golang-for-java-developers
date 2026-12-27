---
title: "Packages and visibility"
slug: packages-and-visibility
section: modeling
summary: Split a tea shop into packages, and hide what others shouldn't use.
---

## The task

A shop keeps its prices to itself. Fill a cart, ask for something that the shop doesn't sell, and print the total.

This lesson has several files. Use the tabs above the code to switch between them.

## How Go does it

A Go package is a folder. All files in it start with the same `package` line, and together they form one unit. How you spread the code over the files is up to you, because one file can hold many types and functions. `cart.go` uses `prices` from `prices.go` without an import.

Visibility depends on the first letter of a name:

- **Uppercase:** other packages can use it. Go calls this **exported**.
- **Lowercase:** only this package can use it.

That applies to types, functions, variables, fields and methods alike. `Customer` and `Add` are exported, while `total` and `prices` aren't. You can therefore see at every use whether something belongs to the public part.

These are only two levels. Java's `private` has no equivalent, because everything in a package can reach everything else in it. Lowercase names correspond to Java's default visibility. There is no `protected` either.

An import names a folder, not a type:

```go
import "program/shop"
```

`program` is the name of the **module**, which stands in the file `go.mod`. This site creates that file for you. Real modules are named after the place of their code, such as `github.com/rani/teashop`.

In the code, you use the name from the `package` line, which is usually the last part of the path: `shop.Cart`. It is always there, so good names don't repeat it. It's `shop.Cart` and not `shop.ShopCart`.

## Watch out for

- **Packages can't import each other in a circle.** Java allows it, but Go refuses to compile. Move what both need into a third package.
- **Don't create a package for each type.** A Go package is usually larger than a Java one, and it is named after what it provides.
- **Avoid names such as `utils` or `common`.** `utils.Format` says nothing about what is formatted.

## Try this

1. In `main.go`, print `cart.total` instead of `cart.Total()`, and read the error.
2. Undo that, and try to print `shop.prices`.
3. Rename `prices` to `Prices` in both files of the package. Now `main` can read the prices, and also change them. That's why the map is hidden.

Read more: [names in "Effective Go"](https://go.dev/doc/effective_go#names) and [how to organize a Go module](https://go.dev/doc/modules/layout).

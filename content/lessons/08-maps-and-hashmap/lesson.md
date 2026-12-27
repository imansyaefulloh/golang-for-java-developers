---
title: "Maps compared with HashMap"
slug: maps
section: basics
summary: Count votes for ice cream, and learn how Go treats missing keys.
---

## The task

Count the votes for each flavor of ice cream, and print them in alphabetical order. Then remove one flavor.

## How Go does it

Maps are part of the language. `map[string]int` has strings as keys and numbers as values. You read and write with square brackets, and `delete` and `len` are built-in functions.

```go
votes := map[string]int{}
votes["mango"] = 3
```

A missing key gives you the zero value of the value's type, here `0`. In Java, `get` returns `null`. That makes counting short: `votes[flavor]++` also works the first time.

If you need to know whether a key exists, ask for a second result. By convention, it's called `ok`:

```go
count, ok := votes["durian"]
```

This form is known as **comma ok**, and you will meet it in other places. `ok` is `false` if the key is missing.

Keys can be of any type that `==` can compare, such as numbers, strings, and structs made of them. There is no `hashCode` or `equals` to write. Slices can't be keys.

The order of a map is not defined, and Go even changes it from one loop to the next. For a sorted list, sort the keys: `maps.Keys` goes through them, and `slices.Sorted` collects them in order. The standard library has no equivalent of `TreeMap` or `LinkedHashMap`.

If you pass a map to a function, both work with the same map, as in Java.

## Watch out for

- **A missing key is silent.** A typing mistake in a key gives `0`, not an error. Use comma ok where the difference matters.
- **A map without a value is `nil`.** After `var votes map[string]int`, reading works, but writing stops the program. Create the map with `{}` or `make`.
- **Never rely on the order.** Java's `HashMap` promises none either, but usually repeats the same one, so such mistakes stay hidden longer there.

## Try this

1. Replace the second loop with this one, and run it several times:

   ```go
   for flavor, n := range votes {
   	fmt.Println(flavor, n)
   }
   ```

   Remove the imports of `maps` and `slices`, or Go refuses to compile.
2. Declare the map with `var votes map[string]int`, and read the message.
3. Print `votes["Mango"]` with a capital letter, then use comma ok to find out why it's `0`.

Read more: [Go maps in action](https://go.dev/blog/maps) and [the `maps` package](https://pkg.go.dev/maps).

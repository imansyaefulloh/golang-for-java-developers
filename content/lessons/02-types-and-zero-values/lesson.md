---
title: "Types, conversions and zero values"
slug: types-and-zero-values
section: basics
summary: Calculate the speed of a hike, and convert numbers on purpose.
---

## The task

A hike was 12,500 meters long and took 165 minutes. Print the distance, the time and the speed, and how many breaks were recorded.

## How Go does it

Most of Go's basic types will look familiar. The usual ones are `int`, `float64`, `bool` and `string`, written in lowercase. `int` has 64 bits on today's servers and laptops, so it is closer to Java's `long`. There are also types with a fixed size, such as `int32` and `int64`, and types without negative numbers, such as `uint8`. `byte` is another name for `uint8`, while Java's `byte` can be negative.

All of them hold plain values. There is no difference like the one between `int` and `Integer`, and none of them can be `nil`.

Go never converts between number types by itself. Java turns an `int` into a `double` where it needs to. In Go, you write the conversion like a function call:

```go
km := float64(meters) / 1000
```

`1000` needs no conversion. A number that you write directly in the code has no fixed type yet, and takes the one it needs here.

`int(km)` cuts off everything after the decimal point, like `(int) km` in Java.

A variable without a value gets its **zero value**: `0` for numbers, `false` for `bool`, and `""` for strings. This is true for every variable, so there are no uninitialized ones. A string is never `nil`, and you don't have to check for that.

## Watch out for

- **`int` and `int64` are different types,** even where both have 64 bits. You can't add them without a conversion.
- **Dividing two integers cuts off the rest,** as in Java. `float64(meters / 1000)` is `12`, because the division happens first.
- **A zero can mean "nobody set this".** You can't tell whether `breaks` was forgotten or really is `0`. If that matters, record it separately.
- **Large numbers wrap around silently,** also when you convert them to a smaller type.

## Try this

1. Remove the first `float64`, so the line is `km := meters / 1000`. Which line does the compiler complain about, and why that one?
2. Move the conversion: `km := float64(meters / 1000)`. The program runs, but where are the missing 500 meters?
3. Add these lines at the end of `main`:

   ```go
   small := uint8(meters)
   fmt.Println(small)
   ```

Read more: [basic types in "A Tour of Go"](https://go.dev/tour/basics/11) and [conversions in the Go specification](https://go.dev/ref/spec#Conversions).

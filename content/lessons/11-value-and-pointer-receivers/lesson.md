---
title: "Value and pointer receivers"
slug: value-and-pointer-receivers
section: modeling
summary: Choose the right receiver, so that changes don't get lost.
---

## The task

Make two rooms 1.5 degrees warmer, and show their temperatures in Celsius and Fahrenheit.

## How Go does it

Lesson 9 used `*Account` as a receiver. The `*` is a choice, and the program here uses both forms: `Fahrenheit` has the receiver `(c Celsius)`, and `Warmer` has `(t *Thermostat)`.

With a **value receiver**, the method works on a copy. That fits `Celsius`: a temperature is a plain value, and `Fahrenheit` only reads it.

With a **pointer receiver**, the method works on the original. `Warmer` has to change the thermostat, so it needs one.

Java has only the second form. A record comes closest to the first, because its methods can't change it either.

How do you choose? Use a pointer receiver if one of these is true:

- The method changes the receiver.
- The struct is large, so copying it on each call would be a waste.
- Another method of the type already has a pointer receiver. Don't mix the two forms in one type.

That last rule is why `Show` has a pointer receiver, although it changes nothing. For small values that never change, use a value receiver.

`Celsius` also shows that methods don't need a struct. You can add them to any type that you declare in your own package, even if it is stored as a number. You can't add methods to `float64` itself, or to types from other packages.

You call both kinds of methods in the same way. In `home[i].Warmer(1.5)`, Go takes the address of the element for you.

## Watch out for

- **`for _, t := range home` gives you copies.** If you call `t.Warmer(1.5)` there, only the copy gets warmer. The compiler doesn't warn you, so loop over the index, as the program does.
- **Elements of a map have no address.** With a `map[string]Thermostat`, `rooms["Bath"].Warmer(1)` doesn't compile. Store pointers in the map instead: `map[string]*Thermostat`.

## Try this

1. Write the first loop as `for _, t := range home`, and call `t.Warmer(1.5)`. The rooms stay cold.
2. Undo that, and remove the `*` from the receiver of `Warmer`. The result is the same, for another reason.
3. Make the list a `[]*Thermostat`. Now the loop from step 1 works, because it copies only pointers.

Read more: [choosing a value or pointer receiver](https://go.dev/tour/methods/8) and [the same question in the Go FAQ](https://go.dev/doc/faq#methods_on_values_or_pointers).

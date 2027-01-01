---
title: Rules that always hold
slug: rules
section: unexpected-input
summary: Check a rule for thousands of values, and find a bug that no example showed.
mode: test
---

## What you build

Tests without examples. A table contains only the cases that you thought of. But sometimes you know a **rule** that holds for every input, and the computer can try many:

- If somebody types one digit wrong, the check digit changes. That is its purpose.
- Of all letters, `Parse` accepts only `R`, `S` and `I` in front of the digits, large or small.

In Java, libraries such as jqwik do this, under the name property-based testing.

## Build it

### Random numbers

```go file=parcel/digit_rules_test.go
```

- **No expected digit** appears here. The test doesn't know whether 2 is right. It knows that two digits must differ. The table from chapter 5 knows the digits, so the two belong together.
- **The seed** is different each time, and every run tries other numbers. `t.Logf` shows it if the test fails. If you put this seed into the test, you get the same numbers again.

The algorithm has one gap: it can't tell `09` from `90`. The rule says so, which makes it a good description of the code.

The programs here always use the same seed, so that their output doesn't change.

### All characters

There are about 1.1 million characters. That is few enough to try each of them, without luck:

```go file=parcel/number_rules_test.go
```

Run it, and it fails:

```
Parse("RſI123456782"): accepted true, want false
```

`ſ` is an old form of the letter s, and its capital is `S`. Also, `ı`, the Turkish i without a dot, becomes `I`. `strings.ToUpper` is right, but `Parse` shouldn't accept such a number. Another program in the shop would compare the text, and not find the parcel.

We didn't plan this bug for the course. It was in our code since chapter 3, and the table looked complete. Here is the repair:

```go file=parcel/number.go change
```

### How to find a rule

Ask what must be true for every input:

- **There and back:** if you write something and read it again, it is the same.
- **Twice is like once:** a cleaned number doesn't change if you clean it again.
- **Something stays:** a sorted list has the same elements as before.
- **A simple version agrees:** a slow and obvious solution gives the same result as the fast one.

## Try it

1. Run both programs here. Then change `digit -= 9` to `digit -= 8` in Go, and read which two numbers the test found.
2. In your project, remove the condition with `'0'` and `'9'` from `TestSwappedDigitsAreFound`. The test finds the gap at once.
3. Run the tests with `-v` several times. Each time, there is another seed.

Go has a package `testing/quick` for random values. It is frozen, which means that it gets no new features. A loop like the one above is often clearer, and the next chapter shows what Go offers today.

Read more: [`math/rand/v2`](https://pkg.go.dev/math/rand/v2).

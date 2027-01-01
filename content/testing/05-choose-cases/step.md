---
title: Choose the cases
slug: choose-cases
section: many-cases
summary: Find the few cases that matter, and check the last digit of a number.
mode: test
---

## What you build

The last digit of a tracking number is a **check digit**. It is calculated from the other eight, so `Parse` can find typing errors. Bank cards use the same calculation, the **Luhn algorithm**:

1. Start at the right. Double the first digit, the third, and so on.
2. If a doubled digit is above 9, subtract 9.
3. Add up everything. The check digit is what is missing to the next multiple of 10.

There are 100 million numbers with eight digits. You can't write them all into a table, so you have to choose.

## Build it

### Start with the cases

Look for places where the code has to do something else, and take a case from each side:

- **Nothing to add:** `00000000`.
- **Each rule alone:** one digit that is doubled, one that isn't, and one that gets above 9. If such a case fails, you know which rule is wrong.
- **All together:** `12345678`.
- **The edge of the last rule:** a sum that already ends in 0. Nothing is missing, so the digit is 0 and not 10.

Write the test first. It doesn't compile yet, because `checkDigit` is missing:

```go file=parcel/digit_test.go
```

Calculate the wanted digits by hand, or take them from a source that you trust. If you copy them from the output of your code, the test only says that the code does what it does.

Now write the function:

```go file=parcel/digit.go
```

Its name starts with a small letter. Only this package needs it, and tests in the same package can call it.

### Limits

`Parse` uses it:

```go file=parcel/number.go change
```

Its table gets better cases, too:

```go file=parcel/number_test.go change
```

`RSI1234` was five digits too short. It would be refused even if `Parse` accepted eight digits. Errors are most likely at the **limits**, so the cases there are one digit missing and one digit too many.

### One reason for each case

The old cases had another problem. `ABC123456782` has no `RSI`, but is also too long. If you delete the check for `RSI`, `Parse` still refuses it, and no test fails. `123456782` has only one thing wrong.

The letter is harder, because a letter usually makes the check digit wrong too. In `RSIx23456783`, the last digit is chosen so that it would fit. You find such cases by trying: take out a check, and see whether a test fails.

## Try it

1. Run both programs here. Then remove the outer `% 10` in both languages. The two cases whose sum ends in 0 fail. In Go, the digit becomes `:`, the character after `9`.
2. In your project, change `digit > 9` to `digit > 10`. Only `a double above 9` fails. The case with all positions doesn't notice it, because no double in it is 10.
3. Change `len(digits) != 9` to `len(digits) < 9`. Which case finds it? Would `RSI1234` have found it?
4. Change `if !found` to `if !found && false`, so that the check never does anything. Now `no RSI` fails. With `ABC123456782` in its place, all tests pass. Undo all changes.

Read more: [the Luhn algorithm](https://en.wikipedia.org/wiki/Luhn_algorithm).

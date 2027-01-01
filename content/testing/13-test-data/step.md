---
title: Test data that shows what matters
slug: test-data
section: helpers
summary: Start each case with a label that is fine, and change only one thing.
---

## What you build

`Check` finds all problems of a label before it is printed. A label has two addresses, a number and a weight. If each case wrote all of that down, you couldn't see why it is there.

## Build it

```go file=parcel/check.go
```

`errors.Join` puts several errors into one, and `errors.Is` finds each of them. Without errors, it returns `nil`.

Now add a helper that returns a label without problems. Its parameters are functions that change it:

```go file=parcel/helpers_test.go change
```

With it, each case is one line, and the line says what is special:

```go file=parcel/check_test.go
```

`{"heaviest", …, nil}` and `{"too heavy", …}` are the two sides of a limit, as in chapter 5. The case `usual` checks the helper itself. If its label had a problem, the other cases could pass for the wrong reason.

`errors.Is(err, nil)` is true only if `err` is `nil`. So the same line works for cases without an error.

### Say what matters, hide the rest

The other tests get simpler, too:

```go file=parcel/archive_test.go change
```

```go file=parcel/label_test.go change
```

If a test depends on a value, the value must be **in the test**. `heavier` sets its weight there. If you had to know that `newLabel` weighs 1200 g, somebody could change the helper and break a test without knowing why.

In Java, you may know this as a **test data builder**, with methods such as `aLabel().withGrams(0)`. Functions as parameters do the same without a class.

## Try it

1. In `Check`, change `l.Grams > 30_000` to `l.Grams >= 30_000`. Only `heaviest` fails. Undo it.
2. Replace `if !l.To.complete()` by `if false`. Only the case with the recipient fails, so the one with the sender wasn't enough. Undo it.
3. A label without a country is fine today. Suppose that `Label` needs one tomorrow. How many lines of your tests would change?

Read more: [`errors.Join`](https://pkg.go.dev/errors#Join).

## Bug hunt

A scanner puts files into a folder. `Import` reads all files that end in `.txt`, returns the tracking numbers in the order of the file names, and moves each file to the folder `done`. An empty file stays where it is, because the scanner may still be writing. If the folder doesn't exist, `Import` returns an error.

The code is in `hunts/05-help-for-tests`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 5
```

Start with a helper that creates a folder with some files. Then look at the result **and** at the folder.

```go solution=05-help-for-tests/inbox_test.go
```

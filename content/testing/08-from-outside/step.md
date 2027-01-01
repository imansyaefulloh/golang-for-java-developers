---
title: Test from outside the package
slug: from-outside
section: explaining-tests
summary: Use your package in tests as others do, so that you can change its inside.
---

## What you build

Tests in two places: those for `Parse` and `Price` see only the public part of the package, and the one for `checkDigit` stays inside.

## Build it

All files in a folder must belong to the same package, with one exception: tests may be in a second package with `_test` at the end. It is a real package, so it must import yours, and sees only names with a capital letter.

Move the tests of `Parse` there:

```go file=parcel/number_test.go change
```

And those of `Price`:

```go file=parcel/price_test.go change
```

`digit_test.go` stays as it is, in the package `parcel`. Both kinds can be in the same folder, and one command runs them all.

In Java, a test in the same package sees everything that isn't `private`, and most tests are written like this:

```java java=TrackingNumberTest.java region=package
```

### Which one to use

- **From outside** is a good habit for everything public. The test uses the package as others do, and fails only if something changes for them. You can rewrite the inside, and the tests tell you whether it still works.
- **From inside** is right for a part that is difficult on its own, such as `checkDigit`. Through `Parse`, each case would need a whole number, and a failure would say less.

If you often need the inside, the difficult part may want to be a package of its own.

### A door for tests

Sometimes a test from outside needs one thing from inside. Then a file with the usual name `export_test.go` can open a door:

```go
package parcel

var CheckDigit = checkDigit
```

Because its name ends with `_test.go`, it exists only while the tests of this package run. Other packages can't use `CheckDigit`. You find this in Go's own standard library. Your project doesn't need it yet.

## Try it

1. Run all tests:

   ```bash
   go test ./...
   ```

2. In `number_test.go`, call `parcel.checkDigit`. The compiler says `undefined: parcel.checkDigit`. Undo it.
3. Look at your package with the eyes of others. `checkDigit` doesn't appear:

   ```bash
   go doc ./parcel
   ```

This is the end of the first three sections. Your package can check numbers and calculate prices, and its tests have names, good cases and useful messages.

Read more: [test packages](https://pkg.go.dev/testing).

## Bug hunt

`Log` remembers what happened to a parcel. `Add` puts an event at the end, but ignores it if it is the same as the last one. `Last` returns the latest event, or an empty text. `All` returns all events, the oldest first, and callers may change the result without changing the log.

The code is in `hunts/03-tests-that-explain`. This time, **test from outside**, in the package `history_test`. The harmless change stores the events in another way, so a test that uses the field `events` doesn't even compile there. The import is:

```go
import history "resi-workshop/hunts/03-tests-that-explain"
```

Three bugs are hidden. In `projects/resi-workshop`, run:

```bash
go run ./hunt 3
```

An example is a good start, because it shows the whole story of a parcel in a few lines.

```go solution=03-tests-that-explain/history_test.go
```

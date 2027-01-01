---
title: Messages that explain the failure
slug: messages
section: first-tests
summary: Write messages that tell you what went wrong without opening the test.
---

## What you build

`Valid` says only yes or no. A person who types a number wants to know what is wrong with it, and may type spaces. So `Parse` takes its place. It returns the clean number, or an error.

Its tests need better messages too. In a few months, you will read them in a log, and not remember the code.

## Build it

```go file=parcel/number.go
```

Now there are two results to test:

```go file=parcel/number_test.go
```

### What belongs in a message

A good message answers three questions: what was called, what came out, and what you wanted. Go developers write them in this order, **got before want**:

```
Parse("rsi 1234 5678 2") = "RSI1234", want "RSI123456782"
```

- **`%q`** puts text in quotation marks. Without them, you can't see a space at the end, or that a text is empty.
- **`t.Errorf`** and `t.Fatalf` fill in values like `fmt.Printf`.

In JUnit, `assertEquals` writes such a message for you, but it takes the wanted value first. AssertJ adds what you describe with `as`:

```java java=TrackingNumberTest.java region=messages
```

### Stop or continue

`t.Errorf` continues after a failure, and `t.Fatalf` ends the test. Use `Fatalf` if the rest makes no sense any more. After an error, the number is empty, so comparing it would only add a second message about the same problem.

In other cases, continue. Two messages often show a pattern that one doesn't.

## Try it

1. In `Parse`, change `"RSI"` to `"RXI"`, and run the tests:

   ```
   number_test.go:9: Parse("rsi 1234 5678 2") returned an error: a number starts with RSI
   ```

   Change `t.Fatalf` to `t.Errorf` and run them again. The second message says nothing new. Undo both.

2. Change `strings.ToUpper(number)` to `strings.ToUpper(text)`, so that the spaces are back. The message of `Parse` itself tells you what happened. Undo it.
3. Look at the tests in a project of yours. Which messages would you understand without the code?

Read more: [useful test failures](https://go.dev/wiki/TestComments).

## Bug hunt

Your shop puts parcels on shelves. The last digit but one of a tracking number is the shelf, and the last digit is the place: `RSI123456782` is on shelf 8, at place 2. `Find` returns both, and an error if the text is too short or doesn't end with two digits.

The code is in the folder `projects/resi-workshop/hunts/01-first-tests` of the repository that you copied in chapter 1. It is correct. Write its tests next to it, in a file such as `shelf_test.go` with `package shelf`.

Then go to the folder `projects/resi-workshop`, and let the command try your tests on three versions with bugs:

```bash
go run ./hunt 1
```

It also tries **a harmless change**, which is another correct version. If your tests fail there, they expect something that the description doesn't promise, such as the words of an error.

The bugs are in the folder `bugs`. Don't look at them before you have found them.

```go solution=01-first-tests/shelf_test.go
```

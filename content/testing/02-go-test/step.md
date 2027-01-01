---
title: The same check with go test
slug: go-test
section: first-tests
summary: Move the code into a package, and let Go find and run its tests.
deletes: main.go
mode: test
---

## What you build

A package `parcel` with two tests. Lesson 28 introduces `go test`. Here you also see how it finds tests, and when it doesn't run them.

## Build it

Tests usually check packages, not programs. Delete `main.go`, and create the folder `parcel` with the function. It starts with a capital letter now, so that other packages can use it:

```go file=parcel/number.go
```

Its tests are next to it:

```go file=parcel/number_test.go
```

Go needs no annotations, because names decide:

- **The file** ends with `_test.go`. `go build` ignores such files, so tests never get into your program.
- **The function** starts with `Test`, and the next letter isn't a small one. Its only parameter is `t *testing.T`.

A test passes if nothing calls `t.Error` or a similar method. There is no list of checks that passed, as in the last chapter. `t.Error` marks the test as failed and continues, so `TestValidRefuses` reports all of its problems at once.

In JUnit, you would use `assertTrue` and `assertFalse`. The first one that fails ends the test, so you don't see the others.

## Try it

1. Run both programs here. Then run your tests:

   ```bash
   go test ./...
   ```

   `./...` means this folder and all folders in it.

2. Run the command again. The line now ends with `(cached)`: neither the code nor the tests changed, so Go repeats the last result. This runs them anyway:

   ```bash
   go test -count=1 ./...
   ```

3. Show the names of the tests, or run only some of them. The text after `-run` is a regular expression:

   ```bash
   go test -v ./...
   go test -v -run Refuses ./...
   ```

4. Rename `TestValid` to `Testvalid`. Go refuses it and says `first letter after 'Test' must not be lowercase`. Now call it `checkValid`. Nothing complains, and the test doesn't run any more. Undo both.

Read more: [the package `testing`](https://pkg.go.dev/testing) and [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages).

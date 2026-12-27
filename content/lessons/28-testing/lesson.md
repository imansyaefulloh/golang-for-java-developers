---
title: "Testing"
slug: testing
section: web-service
summary: Test the price of a parcel with a table of examples.
mode: test
---

## The task

Sending a parcel costs 3, 7 or 12, depending on its weight. Test the limits between the prices, and a parcel without a weight.

In this lesson, **Run** starts the tests. Use the tabs to switch between the code and its tests.

## How Go does it

Java needs a library for tests, usually JUnit, and a build tool that runs them. Go brings both: the package `testing` and the command `go test`.

The rules are simple:

- Tests stand in files whose names end with `_test.go`, next to the code.
- A test is a function whose name starts with `Test`, with one parameter, `t *testing.T`.
- The test belongs to the same package, so it can also use lowercase names.

There are no assertions such as `assertEquals`. You write an ordinary `if`, and report a problem with `t`:

- `t.Errorf` marks the test as failed and continues.
- `t.Fatal` also ends this test at once. Use it if the rest makes no sense any more.

Because nothing is printed for you, a good message says what was called, what came out, and what you wanted: `Cost(501) = 3, want 7`.

For several examples, Go developers write a **table test**: a slice of structs with one line per case, and a loop. It does the same as `@ParameterizedTest` with `@CsvSource`, but the table is ordinary Go code, so the compiler checks its types.

`t.Run` makes each line a test of its own with a name. All cases run, even if one of them fails, and you can run a single one:

```bash
go test -run 'TestCost$/medium'
```

The `$` marks the end of the name. Without it, `TestCostWithoutWeight` would run too.

`go test ./...` tests all packages of a module. A test can also measure speed, or try random input. The documentation calls these benchmarks and fuzz tests.

## Watch out for

- **A test without `t.Error` or `t.Fatal` always passes,** as long as it doesn't panic.
- **`t.Fatal` must run in the goroutine of the test.** In other goroutines, use `t.Error`.
- **There is no `@BeforeEach`.** Call a helper function at the start of the test, and use `t.Cleanup` for what must happen at the end.

## Try this

1. In `shipping.go`, change `grams <= 500` to `grams < 500`. Which case notices it, and what does the message say?
2. Undo that, and add a case for the other limit, 2000 grams.
3. Give one case a wrong price in both languages, and compare the messages.

Read more: [the package `testing`](https://pkg.go.dev/testing) and [table-driven tests](https://go.dev/wiki/TableDrivenTests).

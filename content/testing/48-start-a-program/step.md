---
title: Test code that starts a program
slug: start-a-program
section: other-programs
summary: Let the program with the tests play the printer, with and without paper.
---

## What you build

Labels are printed by another program. In chapter 36, you saw that no test reaches this code. A test shouldn't need the real printer, and it can't ask the real one to run out of paper.

You could write a second small program for the tests. But then it must be compiled before them, on each system. There is a nice trick instead: the program with your tests **is** a program. Let it play the printer.

## Build it

```go file=shop/printer_test.go
```

`go test` compiles your tests into a program, and `os.Executable` returns its path. If `SHOP_TEST_PRINTER` is set, `TestMain` doesn't run any tests. It behaves like a printer: a good one, one without paper, or one that is stuck. The standard library tests its package `os/exec` in the same way.

`t.Setenv` is fine here, although it rules out `t.Parallel`. The environment is the way to talk to the new process.

### The code

```go file=shop/printer.go
```

- **`CombinedOutput`** starts the program, waits for its end, and returns what it wrote. A status other than 0 is an error.
- **The words of the program** are in the error. `exit status 1` alone doesn't help anybody.
- **The time limit** is there because a visitor waits for the page. A printer that is stuck must not keep it forever.

The app gets a function, and not the name of a program. So the test of the page needs no process at all:

```go file=shop/app.go change
```

```go file=shop/main.go change
```

```go file=shop/handlers.go change
```

Before the last change, `TestPrintLabelPage` said:

```
without paper: status 200, want 502
```

**The sixth and last bug.** The old code ignored the error of `cmd.Run()`, so the page said "printed" whatever happened. In the shop, a parcel without a label stays where it is.

### In Java

`ProcessBuilder` starts a program. An exit status that isn't 0 is no exception there, so you must ask for it:

```java java=Printer.java region=print
```

Its test uses the same trick. It starts `java` again, with the class path of the tests.

## Try it

1. Replace `exec.CommandContext(ctx, program)` by `exec.Command(program)`, and run `go test -timeout 10s -run Stuck ./shop`. The test never ends by itself. Undo it.
2. Start the shop with the variable `PRINTER_IS_EMPTY=1`. Our printer then has no paper. Print a label, and look at the page and the log.

Read more: [`os/exec`](https://pkg.go.dev/os/exec).

## Bug hunt

`Run` starts a program, gives it a text as its input, and returns what it wrote to its standard output. Its comment says what happens with warnings, failures, and programs that don't end.

The code is in `hunts/18-other-programs`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 18
```

Use the trick of this chapter. Your tests must also work on Windows, so don't start programs such as `cat`. A stuck program should sleep for 20 seconds, and not for an hour.

```go solution=18-other-programs/program_test.go
```

---
title: A main that can be tested
slug: small-main
section: no-globals
summary: Move everything out of main, so that a test can start and stop the whole program.
---

## What you build

No test can call `main`. It reads the real environment, it ends the program with `log.Fatal`, and it only returns when somebody presses Ctrl+C. So `main` should do almost nothing. The rest goes into `run`, a normal function that returns an error.

## Build it

```go file=shop/main.go
```

```go file=shop/app.go change
```

`run` gets everything that belongs to the process as a parameter:

- **`ctx`** ends the program. In `main`, that is Ctrl+C, or the signal `SIGTERM`. `docker stop` and most servers send that one. In a test, it is a function call.
- **`getenv`** has the same type as `os.Getenv`. A test passes its own settings, without touching the environment.
- **`out`** is the place for the address.

Two things are better than before:

- **Missing settings are an error,** and all of them are named at once. Before, the app started without a password in `SHOP_PASSWORD`. An empty password was then the right one.
- **The port is opened with `net.Listen`** before the address is printed. So whoever reads the address can use it at once. Port 0 lets the system choose a free port.

### The tests

The app and the program need the same empty database, so this part gets a function of its own:

```go file=shop/start_test.go change
```

```go file=shop/main_test.go
```

`startShop` runs the program in a goroutine, and reads the address from what it prints. It doesn't wait "long enough" with `time.Sleep`. It waits for the line. `t.Cleanup` makes sure that the shop has ended before the next cleanup, even if a test forgets `stop`.

The first two tests need no database, so everybody can run them.

## Try it

1. Start the app with `go run ./shop` in a new terminal, without any settings. You see all five names.
2. In `run`, join only the first problem: `errors.Join(problems[:min(1, len(problems))]...)`. No test fails. Which case is missing? Add it, and undo the change.

Read more: [`net.Listen`](https://pkg.go.dev/net#Listen) and [`signal.NotifyContext`](https://pkg.go.dev/os/signal#NotifyContext).

## Bug hunt

`Load` reads the settings of a program with a function, like `run` above. It fills in what is missing, or returns an error that names everything that is wrong. The error must never contain a value.

The code is in `hunts/14-no-globals`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 14
```

```go solution=14-no-globals/config_test.go
```

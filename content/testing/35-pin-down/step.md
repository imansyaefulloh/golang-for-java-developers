---
title: Pin down what it does today
slug: pin-down
section: take-over
summary: Write down all answers of the app, so that no change stays unnoticed.
---

## What you build

You want to change the code without changing what it does. But nobody wrote down what it does. So you ask the app itself: you send it requests, and keep all of its answers in a golden file, as in chapter 10.

Such a test is called a **characterization test**. It doesn't say what is right. It says what is.

## Build it

### One small change first

A test must be able to send requests. The app registers its functions inside `main`, which no test can call. So move these five lines into a function of their own:

```go file=shop/main.go change
```

You have no tests yet, so keep such a first change as small as you can. Moving five lines is safe enough.

### The test

```go file=shop/today_test.go
```

- **The database** is real. All tables of the test are in a schema called `today`, which is like a folder. Your own parcels are in another one, `public`, so they stay.
- **The courier** is a server in the test, as in chapter 17. It always says the same.
- **The same page is visited twice.** Apps remember things, so the second visit may differ.
- **Two things change from day to day:** the dates in the list, which the test replaces, and the time zone of the computer. `TestMain` runs before all tests, and sets the zone to UTC for all.

Tell the test where the database is, and let it write the file:

```bash
export TEST_DATABASE_URL=postgres://postgres:practice@127.0.0.1:5433/postgres
go test ./shop -update
```

```text file=shop/testdata/today.txt
```

Without `TEST_DATABASE_URL`, the test is skipped. So `go test ./...` still works for somebody without a database.

Read the file once from start to end. One page shows something strange. Leave it. If you repaired it now, you would change the code and its description at the same time, and nothing would check you.

### What is missing

The test doesn't print, because it has no printer. It doesn't try what happens without a courier or a database. You will add that when the code allows it.

## Try it

1. Run `go test ./shop` several times. A test that pins things down must be boring.
2. In `home`, change `Our parcels` into `All our parcels`. The message shows the line. Undo it.
3. Did you find the strange page? It is the second visit to `/parcels/RSI123456782`.

Read more: [approval tests, which is another name](https://approvaltests.com/).

---
title: Which tests to keep
slug: which-tests
section: whole-app
summary: Throw away a test that has done its work, and look back at the whole course.
deletes: shop/today_test.go shop/testdata/today.txt
---

## What you build

A test has a price. It must be read, kept up to date, and run. `today_test.go` was the most important test of this part. You had to update its golden file in chapters 41, 45 and 47, and each time it was right. But its work is done: the app isn't being rebuilt any more, and a new word on a page would break it.

Can it go?

## Build it

### Ask what only this test knows

First look at the coverage, with and without it. For us, both times it is 87.6%. So no line depends on this test.

But chapter 6 said that coverage shows what runs, and not what is checked. So we also made mistakes in the code on purpose, and ran the tests without `today_test.go`. Two kinds of mistakes stayed unnoticed:

- **The list can show any date.** Only the golden file had looked at it.
- **The pages can show the time zone of the server.** Here even the golden file was weak. It would notice it in CI, but not on a computer in Bandung.

Both are rules that the shop needs. So they get a small test of their own, which works in every zone:

```go file=shop/pages_test.go change
```

Now delete `shop/today_test.go` and `shop/testdata/today.txt`. They are still in Git, if you ever need them.

### What is left

- **The package `parcel`** has most cases, because rules are cheap to test. They need nothing but a function call.
- **The client and the store** are tested against the real thing, or against something that passes the same tests.
- **The pages** are tested in memory.
- **One story** goes through everything.

Without a database, all tests together take two seconds, and say what they skip. That isn't a rule about numbers. Each test is simply as small as its question allows.

### When to write no test

- For code that does nothing by itself, such as a struct or a simple `main`.
- For what the compiler already checks.
- For the inside of a function. If a harmless change breaks a test, it is in the way. Each bug hunt had such a change.

### The six bugs

Compare your list from chapter 34 with `projects/resi-rescue/BUGS.md`. Some bugs can be seen by reading. But two of them only appear at the wrong moment: when the database fails, or before seven in the morning. You had to ask for these moments, and tests let you ask.

## Try it

1. In `main.go`, replace `time.Now` by a clock that stands still: `func() time.Time { return time.Time{} }`. No test fails. Is that worth one? Decide, and have a reason.
2. Choose a project of your own. Which one test would you write first?

This is the end of the course. You started with a function that printed `ok`. Now you can take over an app that nobody understands, and change it without fear.

Read more: [tests that the Go team writes, and how](https://go.dev/wiki/TestComments).

## Bug hunt

The last hunt is a whole service. The shop keeps parcels for its customers on a shelf, and the service knows which ones are there. After seven days, a parcel isn't there any more. The comment above `New` describes all requests and answers.

Test it only through HTTP. The clock is a parameter, so a week is over as soon as you want.

The code is in `hunts/19-whole-app`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 19
```

```go solution=19-whole-app/counter_test.go
```

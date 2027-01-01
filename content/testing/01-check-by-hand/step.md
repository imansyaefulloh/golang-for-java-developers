---
title: A check without any tool
slug: check-by-hand
section: first-tests
summary: Write a function and a small program that checks it.
---

## What you build

In this course, you learn to write tests that you can trust. The program is **Resi**, which is Indonesian for the tracking number of a parcel. It has three parts:

- **A package** that checks tracking numbers and prints labels.
- **A client** that asks a courier where a parcel is.
- **An app without tests.** You get it finished, with bugs, and make it safe to change.

Each section ends with a **bug hunt**: you write tests for a small program, and a command tells you which bugs they find.

You need [Go 1.27](https://go.dev/dl/) or newer. It helps to know the lessons on this site. The [URL shortener](/project/setup) and [Pigura](/web-app/first-page) aren't required.

This chapter starts without any tool for tests, to show what a test is: code that calls other code, and compares the result with what you expect.

*The topics were inspired by [Test with Go](https://testwithgo.com/) by Jon Calhoun. This site isn't affiliated with that course, and the programs, the bugs and the texts are our own.*

## Build it

Create a folder with a module:

```bash
mkdir resi
cd resi
go mod init example.com/resi
```

Then create this file:

```go file=main.go
```

- **`valid`** is the code that you check. A tracking number is `RSI` and nine digits. The last digit has a special meaning, which comes in chapter 5.
- **`check`** calls it, compares, and prints what came out and what you wanted.
- **`os.Exit(1)`** tells other programs that something is wrong. Without it, a script would continue as if all were fine.

Three of the four checks expect `false`. Checks that only use correct numbers would also pass if `valid` always returned `true`.

## Try it

1. Run both programs here. Then run yours:

   ```bash
   go run .
   ```

2. In `valid`, change `"RSI"` to `"RS"`. The first line now starts with `WRONG`, and the program ends with `exit status 1`. Undo it.
3. Put `return false` into the first line of `valid`. Which checks still pass? They would never tell you that `valid` is broken, so one check alone says little. Undo it.
4. For the bug hunts, get a copy of this site's repository. Put it next to your folder, not inside it:

   ```bash
   git clone --depth 1 https://github.com/imansyaefulloh/golang-for-java-developers.git
   ```

This works, but each program would need its own `check`, and a name for each check, and a way to run only one of them. Go has all of that, and the next chapter uses it.

Read more: [`os.Exit`](https://pkg.go.dev/os#Exit).

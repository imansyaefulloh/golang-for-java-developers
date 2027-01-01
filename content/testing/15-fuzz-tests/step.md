---
title: Fuzz tests
slug: fuzz-tests
section: unexpected-input
summary: Let Go search for input that breaks a rule, and keep what it finds.
---

## What you build

Random numbers were easy to make. Random texts mostly look like noise, and `ReadAddress` refuses them at once. A **fuzz test** is smarter: it starts with your examples, changes them, and keeps the changes that reach new lines of code.

## Build it

```go file=parcel/fuzz_test.go
```

- **`f.Add`** gives Go examples to start with, the **seeds**. Take good ones, with special characters and odd spaces.
- **`f.Fuzz`** gets a function with a `t` and one parameter for each value of `f.Add`. It contains the rule.
- **`return`** skips input that the rule isn't about. Keep these conditions small. If they skip too much, the test checks nothing.

Both rules are from the last chapter: an address goes there and back, and a label is never wider than the paper.

### Two ways to run it

A normal `go test ./...` tries only the seeds, so it stays fast and gives the same result each time. With `-fuzz`, Go searches until it finds something or the time is over:

```bash
go test -fuzz=FuzzReadAddress -fuzztime=10s -fuzzminimizetime=10x ./parcel
```

It uses all processors, and searches one fuzz test of one package at a time.

When Go finds an interesting input, it also looks for a shorter one that does the same. Normally, this may take a minute for each input, and a short search does little else. `-fuzzminimizetime=10x` stops after ten tries. In our searches of 15 seconds, `FuzzLabelText` then tried about ten times as many inputs.

### What it finds

`cut` counts runes. Many people would first write this, which counts bytes:

```go
func cut(text string, most int) string {
	if len(text) <= most {
		return text
	}
	return text[:most-1] + "…"
}
```

Try it. All tests pass, also both seeds and the golden files. Then start the search:

```bash
go test -fuzz=FuzzLabelText -fuzztime=30s -fuzzminimizetime=10x ./parcel
```

After a moment, it reports a damaged character, because the cut went through the middle of an `é`. Your input will look different from ours, as Go searches at random.

Go writes the input into a file in `testdata/fuzz/FuzzLabelText`. From now on, **every** `go test` tries it. Commit this file with the repair, and the bug can't come back unnoticed.

## Try it

1. Repair `cut` again, and run `go test ./...`. The file from the search is now an ordinary case that passes. `go test -v -run FuzzLabelText ./parcel` lists it after the seeds.
2. In `ReadAddress`, replace `strings.TrimSpace(line)` by `strings.TrimSuffix(line, "\n")`. `TestReadAddress` fails, but `FuzzReadAddress` passes, and a search finds nothing. An address with outer spaces also goes there and back. So a rule doesn't replace your examples. Undo it.
3. Think about a place for the long search. A pull request shouldn't wait for it, but a server could run it every night.

Read more: [fuzzing](https://go.dev/doc/security/fuzz/).

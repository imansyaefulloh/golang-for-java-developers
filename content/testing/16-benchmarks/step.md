---
title: Benchmarks
slug: benchmarks
section: unexpected-input
summary: Measure time and memory, and test only what stays the same everywhere.
---

## What you build

Measurements for `Parse` and the label, and one test that protects a result. In Java, you would take JMH for this. In Go, benchmarks are a part of `testing`.

## Build it

```go file=parcel/bench_test.go
```

- **The name** starts with `Benchmark`, and the parameter is `b *testing.B`. `b.Run` names cases, as in a test.
- **`b.Loop()`** repeats the code until the measurement is good enough. What is before the loop isn't measured. In older code, you see `for i := 0; i < b.N; i++`, which needs more care.
- **`b.ReportAllocs()`** also counts how often the code asks for memory. That is often the reason why something is slow.

`go test` alone doesn't run benchmarks. This does, and `-run '^$'` leaves out the tests:

```bash
go test -run '^$' -bench . ./parcel
```

```
BenchmarkParse/clean-16   17473617    69.67 ns/op     0 B/op   0 allocs/op
BenchmarkParse/typed-16    7219178   183.7 ns/op     32 B/op   2 allocs/op
BenchmarkLabelText-16       617534  2164 ns/op      992 B/op  19 allocs/op
```

The columns are the number of repetitions, the time, the memory and the number of allocations. Your times will differ.

### Is that fast enough?

A label takes about two millionths of a second here. No shop will ever notice, so don't change it. Measure before you make code faster, and stop when it is fast enough. Most benchmarks end with this result, and that is a good one.

### Don't test the time

A test such as "faster than 100 ns" fails on a slow or busy computer, and nobody knows why. The number of allocations doesn't depend on the computer. So the last test checks that: `Parse` needs no memory for a clean number. It would fail if somebody added a copy by accident.

Write such a test only if the number matters to somebody. Another version of Go may change it.

### Compare two versions

One measurement says little, because other programs disturb it. Repeat it, and let the tool `benchstat` compare. It tells you whether the difference is real or only noise:

```bash
go test -run '^$' -bench Parse -count 10 ./parcel > old.txt
# Change the code, and measure again into new.txt.
go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt
```

## Try it

1. Run the benchmarks twice. How much do the times differ without any change?
2. In `Parse`, write `number = strings.TrimSuffix(strings.ToUpper(number+" "), " ")`. The result is the same, so all other tests pass. Only `TestParseCleanNumberNeedsNoMemory` fails, because the longer text is a copy. Undo it.
3. Add `-cpuprofile cpu.out` to the command, and open the result with `go tool pprof -http=: cpu.out`. Delete the files afterwards, also `parcel.test`.

This is the end of the first part. Your package reads numbers and addresses, prints labels and keeps them, and you know why you can trust it. In the second part, it gets a partner that you can't control: the computer of a courier.

Read more: [`B.Loop`](https://go.dev/blog/testing-b-loop) and [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

## Bug hunt

`Pack` puts several texts into one barcode, and `Unpack` returns them, whatever they contain. What the barcode looks like isn't promised. A scanner can send anything, so `Unpack` may return an error, but it never panics.

The code is in `hunts/06-unexpected-input`, with three bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 6
```

There is no table of expected barcodes, because the harmless change writes them in another way. Which rule holds for every input? The command runs only the seeds of a fuzz test. So search first, in the folder of the hunt, and the files that Go writes help you afterwards.

```go solution=06-unexpected-input/barcode_test.go
```

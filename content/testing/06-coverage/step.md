---
title: What coverage says, and what it doesn't
slug: coverage
section: many-cases
summary: Measure which lines your tests reach, and find a bug in a line that they do.
---

## What you build

The price of a parcel, and a report that shows which lines your tests run. Java projects often use JaCoCo for this. In Go, it is a part of `go test`.

## Build it

A parcel costs 5 for each kilogram that was started. A first version could look like this:

```go
func Price(grams int) int {
	return (grams/1000 + 1) * 5
}
```

With one case, 1500 g for 10, the test passes, and the report says `coverage: 100.0% of statements`. All is tested, it seems.

But 1000 g cost 10 with this code, and should cost 5. The line ran, and it is still wrong. Coverage only knows that a line **ran**. It doesn't know whether a test looked at the result, or which values it tried.

Here is the correct version:

```go file=parcel/price.go
```

The cases are on both sides of the limit:

```go file=parcel/price_test.go
```

```java java=PriceTest.java region=limits
```

### Read the report the other way round

- **A line without coverage** is a fact: no test would notice if it were wrong. Look at it, and decide whether it matters.
- **A line with coverage** is only a maybe.

So use the report to find what you forgot, and not as a goal. If a team must reach 100%, it soon has tests that run code and check nothing.

## Try it

1. Measure the package:

   ```bash
   go test -cover ./...
   ```

2. Write the details into a file, and open them in the browser. Green lines ran, and red ones didn't:

   ```bash
   go test -coverprofile=cover.out ./...
   go tool cover -html=cover.out
   ```

   Remove the case `wrong check digit` from the tests of `Parse`, and do it again. Now one line is red. Put the case back.

3. Use the first version of `Price` with the new tests. The cases for 1 kg and 2 kg fail. Undo it.
4. Delete `cover.out`. Files like this don't belong in a repository.

Read more: [coverage](https://go.dev/blog/cover).

## Bug hunt

`Days` says how long a parcel takes: up to 50 km 1 day, up to 500 km 2 days, and above that 4 days. Express takes half of the time, rounded up to whole days. A distance of 0 km is fine, and a negative one is an error.

The code is in `hunts/02-many-cases`, and four bugs wait for you. In `projects/resi-workshop`, run:

```bash
go run ./hunt 2
```

One case for each line of code can give you a coverage of 100% and still find none of the bugs. Look at the limits.

```go solution=02-many-cases/delivery_test.go
```

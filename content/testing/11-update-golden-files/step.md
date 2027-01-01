---
title: Update golden files with care
slug: update-golden-files
section: comparing
summary: Let the test write its golden files, and don't trust them blindly.
---

## What you build

A second label with long names, and a flag that writes all golden files again. If the shop wants another design, you don't edit each file by hand.

## Build it

```go file=parcel/label_test.go change
```

- **`flag.Bool`** adds a flag to `go test`. The tests start after all flags are read, so `*update` has its value.
- **The table is a map** from the file's name to the label. Maps have no order, and that is fine here. Tests must not depend on their order anyway.
- **`checkGolden`** compares, or writes. Everything about golden files is in this function.

Create the second file with the flag:

```bash
go test ./parcel -update
```

Now compare it with this one:

```text file=parcel/testdata/long.txt
```

The last line of the address has exactly 26 characters, so it just fits and must not be cut. This is a limit, as in chapter 5. In a golden file, nobody sees such a reason, so mention it in the commit, or give the case a name that says it.

### The danger

With `-update`, the test always passes. It writes down what the code does, right or wrong. The moment that counts is when **you read the file**. If you only run the command and commit, the golden file protects a bug.

So make this a habit:

1. Change the code.
2. Run the tests **without** the flag, and read the differences. Are they the ones that you wanted, and no others?
3. Run them with the flag.
4. Look at the golden files in `git diff` before you commit. In a review, they show the result of a change better than the code.

## Try it

1. Change `"…"` in `cut` to `"..."`, and run the tests. Only `long` fails. The lines are now too wide by two characters. Would you have noticed it with `-update`? Undo it.
2. Run `go test -v ./parcel -update`. The report lists the files that it wrote.
3. The flag exists only in this package. If your module gets a second one, `go test ./... -update` fails there with `flag provided but not defined: -update`.

Read more: [`flag`](https://pkg.go.dev/flag).

## Bug hunt

`Plan` puts parcels for the same city into one tour. The tours are sorted by city, and the numbers of a tour are in the order of the parcels. A tour knows the weight of all its parcels together. Without parcels, there are no tours. The list that you pass stays as it is.

The code is in `hunts/04-compare-results`, with four bugs. You can use `cmp.Diff`, because the workshop already has the module. In `projects/resi-workshop`, run:

```bash
go run ./hunt 4
```

If the harmless change fails, think about the difference between no list and an empty one. Does the description promise one of them?

```go solution=04-compare-results/route_test.go
```

---
title: Examples that are checked
slug: examples
section: explaining-tests
summary: Write examples for the documentation that fail when they are no longer true.
---

## What you build

Examples for `Parse` and `Price`. Examples in Javadoc are text, and nobody notices when they get old. In Go, they are code, and `go test` runs them.

## Build it

```go file=parcel/example_test.go
```

An example is a function whose name starts with `Example`. It has no parameter and no `t`. Instead, Go compares what it prints with the comment **`// Output:`** at its end.

The name decides where the documentation shows it:

- **`ExampleParse`** belongs to the function `Parse`.
- **`ExampleParse_typo`** is another example for it. The part after `_` starts with a small letter.
- **`Example`** alone belongs to the whole package. `ExampleLog_Add` would belong to the method `Add` of a type `Log`.

Websites such as [pkg.go.dev](https://pkg.go.dev/strings#example-Cut) show examples below the function.

### The package has another name

The file says `package parcel_test`, and imports `parcel` like any other package. So readers see `parcel.Parse(…)`, exactly as they would write it. The next chapter uses this for tests too.

### Example or test?

An example is for people. It shows the usual way, perhaps one surprise, and prints little. All special cases belong in a table. If an example needs long explanations, the function may be hard to use, and that is worth knowing.

## Try it

1. Run the examples. They appear in the list like tests:

   ```bash
   go test -v -run Example ./...
   ```

2. Change the last line of the last example to `// 1200 g cost 5`. The report shows what it got and what you wanted. Undo it.
3. Remove the line `// Output: the check digit is wrong`. The example no longer runs, and is only compiled. That is useful for code that needs a network. Put the line back.
4. Rename `ExamplePrice` to `ExampleCost`. Go says `ExampleCost refers to unknown identifier: Cost`, so an example can't outlive its function. Undo it.

If the order of the lines can change, for example with a map, write `// Unordered output:` instead.

Read more: [testable examples](https://go.dev/blog/examples).

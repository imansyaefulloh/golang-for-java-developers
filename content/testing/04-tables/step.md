---
title: A table with named cases
slug: tables
section: many-cases
summary: Put many cases into one test, and give each of them a name.
mode: test
---

## What you build

`Parse` has only two tests. More cases would mean more copies of the same lines. With a **table**, a new case is one line.

## Build it

Replace the tests by two tables, one for numbers that are fine and one for the others:

```go file=parcel/number_test.go
```

- **The table** is a slice of structs without a name for their type. `name, text string` declares two fields, because all cases want the same number.
- **`t.Run`** makes each case a test of its own, a **subtest**. `t.Fatalf` then ends only this case, and the others still run.
- **The inner `t`** hides the outer one on purpose. A failure must belong to the case.

JUnit needs `@ParameterizedTest` and a source for the values. With `@CsvSource`, they are text that JUnit converts. In Go, they are ordinary values, so the compiler finds a wrong type.

### One table or two?

It is tempting to add a field such as `wantErr bool` and use one table for everything. Then the loop needs an `if`, and with each new kind of case another one. Two simple loops are easier to read than one clever loop. The code of a test has no tests, so it should have nothing that can be wrong.

### Names

A name says what is special about the case, not what is in it: `lowercase letters` instead of `rsi123456782`. In reports and after `-run`, Go replaces spaces with `_`.

## Try it

1. Run both programs here. Then give a case the wrong number, and compare the reports.
2. Run only the cases whose names contain `spaces`. The part before the slash chooses the test, and the part after it the case:

   ```bash
   go test -v -run 'TestParse$/spaces' ./...
   ```

3. Give two cases the same name. Go calls the second one `spaces#01`. That works, but a report doesn't tell you which case it was.
4. In `Parse`, remove the line with `strings.ToUpper`. Exactly one case fails, and its name says why. Undo it.

Read more: [subtests](https://go.dev/blog/subtests).

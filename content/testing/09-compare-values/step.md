---
title: Compare structs, slices and errors
slug: compare-values
section: comparing
summary: Compare whole results at once, and get a message that shows only the difference.
mode: test
---

## What you build

A label needs addresses. `ReadAddress` turns a text with several lines into a struct with a name and a slice of lines. Until now, your tests compared numbers and texts with `!=`. That doesn't work here.

## Build it

```go file=parcel/address.go
```

```go file=parcel/address_test.go
```

The test needs a module from the Go team:

```bash
go get github.com/google/go-cmp@v0.7.0
go mod tidy
```

### Structs and slices

In Java, a record compares its parts with `equals`, and so does a list. Go has no `equals`. What `==` can do depends on the type:

- **Structs** can be compared if all of their fields can.
- **Slices and maps** can't. An `Address` contains a slice, so the compiler refuses `got == want`.

There are three ways out:

- **`slices.Equal`** and `maps.Equal` compare one slice or map.
- **`reflect.DeepEqual`** from the standard library compares everything, and answers only yes or no.
- **`cmp.Diff`** from `go-cmp` returns a text with the differences, or an empty one. Lines with `-` are missing, and those with `+` are too many.

Your project uses `cmp.Diff`, because its message tells you what to do next. The programs here have only the standard library, so they use `DeepEqual`.

Compare the whole struct, not one field after another. Then the test also notices fields that are added later.

### Errors

Never compare the words of an error. They are for people, and somebody will improve them. A test should ask the same question as the code that handles the error: **`errors.Is`**, as in lesson 18. It looks through everything that was wrapped with `%w`.

## Try it

1. Run both programs here. Then return `lines` instead of `lines[1:]`, and compare the messages of `assertEquals` and `DeepEqual`.
2. Make the same change in your project. One line with `+` shows the problem:

   ```diff
   Lines: []string{
   + 	"Sari Dewi",
     	"Jalan Melati 5",
   ```

3. In `ReadAddress`, change `%w` to `%v`. The words of the error stay the same, but `errors.Is` no longer finds `ErrIncomplete`. Undo both changes.

Two surprises: for `DeepEqual` and `cmp.Diff`, a slice that is `nil` differs from an empty one. And `cmp.Diff` panics if it meets a field with a small letter, because such fields are none of its business.

Read more: [`cmp`](https://pkg.go.dev/github.com/google/go-cmp/cmp) and [`errors.Is`](https://pkg.go.dev/errors#Is).

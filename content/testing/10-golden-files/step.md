---
title: A label as a golden file
slug: golden-files
section: comparing
summary: Keep a large expected result in a file, where you can look at it.
---

## What you build

The label itself: a text for a printer with 32 characters in a line.

The expected result has ten lines. In the test, it would be a long string that nobody reads. So it goes into a file of its own, a **golden file**.

## Build it

```go file=parcel/label.go
```

`%*s` takes the width from the arguments. `cut` works with runes, so it never cuts through a letter such as `é`, which has two bytes (lesson 6).

This is the label that you want. Create the file by hand:

```text file=parcel/testdata/standard.txt
```

```go file=parcel/label_test.go
```

- **`testdata`** is a special name. Go never looks for packages there, so you can put any file into it.
- **The path** is short, because `go test` runs the tests of a package in its folder.
- **The file** shows the label as it is printed. A person from the shop could check it, without knowing Go.

Java projects put such files into `src/test/resources`, and some use a library for approval tests.

### When to use them

Golden files are good for results that are long and that a person can judge: labels, pages, emails, reports. For a small result, the expected value belongs in the test. There the reader sees input and output together. `TestLabelWeight` does that: only the end of the label matters to it, and a file for each weight would hide the point.

They also have a weakness. Each small change to the label breaks the test, even one on purpose. The next chapter is about that.

## Try it

1. Run the tests. Then change `"Weight"` to `"Weight:"` in `label.go`, and read the message. `cmp.Diff` shows the place and leaves out most of what is equal. Undo it.
2. Delete the `…` from `cut`. No test fails, because the names on this label are short. What would you add?
3. Add an empty line at the end of `standard.txt`. Golden files are compared byte by byte, so your editor must not change them when it saves. Undo it.

If others work on Windows, Git may change the line endings of golden files there. A file `.gitattributes` with the line `**/testdata/** -text` prevents it.

Read more: [the folder `testdata`](https://pkg.go.dev/cmd/go#hdr-Test_packages).

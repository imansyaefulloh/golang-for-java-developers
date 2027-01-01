---
title: Helpers and cleaning up
slug: helpers
section: helpers
summary: Move the preparation out of the tests, and leave nothing behind.
---

## What you build

An archive that keeps the labels of sent parcels as files. Its tests need a folder, an open archive, and a lot of `if err != nil`. Helpers take care of that, so that each test shows only its story.

## Build it

```go file=parcel/archive.go
```

`os.Root` can't leave its folder, so a number such as `../x` is refused. `O_EXCL` makes saving fail if the file is already there.

The tests read like a description:

```go file=parcel/archive_test.go
```

And this does the work:

```go file=parcel/helpers_test.go
```

- **`t.Helper()`** marks a function as a helper. If it reports a failure, the message shows the line of the test that called it, and not the line in the helper.
- **`t.TempDir()`** creates an empty folder for this test, and deletes it afterwards.
- **`t.Cleanup`** runs a function when the test ends, also after `t.Fatal`. Several of them run in reverse order, so the archive is closed before its folder is deleted. On Windows, it wouldn't work the other way round.

Helpers don't return errors. They call `t.Fatal` themselves, because a test can't continue without an archive. In the test, one line is enough.

`checkGolden` from the last chapter is a helper, too:

```go file=parcel/label_test.go change
```

### No @BeforeEach

JUnit prepares fields before each test:

```java java=ArchiveTest.java region=folder
```

In Go, each test calls what it needs. `TestArchiveUnknownNumber` needs an empty archive, and says so. Nothing happens that you can't see in the test, and no field is shared by accident.

Go has something for a whole package, `TestMain`. It runs once around all tests, for example to start a database. Use it rarely, because all tests then depend on it.

## Try it

1. In `OpenArchive`, change `folder` to `folder + "x"`. The message names a line in `archive_test.go`. Now remove `t.Helper()` from `openArchive`: all failures name the same line in `helpers_test.go`, and you don't see which test it was. Undo both.
2. Change `os.O_EXCL` to `os.O_TRUNC`. `TestArchiveKeepsTheFirstLabel` reports two problems. With `t.Fatalf`, you would see only the first. Undo it.
3. Print `t.TempDir()` in a test, and run it with `-v`. Look for the folder afterwards.

Read more: [`T.Cleanup`](https://pkg.go.dev/testing#T.Cleanup) and [`os.Root`](https://go.dev/blog/osroot).

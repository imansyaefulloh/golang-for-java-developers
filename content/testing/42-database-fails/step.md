---
title: When the database fails
slug: database-fails
section: database
summary: Let single calls fail, and find out what happens to a parcel in between.
---

## What you build

A new parcel needs two steps: the courier takes it, and then the shop saves it. What if the second step fails? The courier comes for a parcel that the shop has never heard of.

It is hard to let a real database fail at the right moment. A stand-in does it easily.

## Build it

For that, the app must accept something else than `*store`. It gets an interface with the methods that it needs:

```go file=shop/app.go change
```

```go file=shop/start_test.go change
```

Now write the tests. They need no database:

```go file=shop/broken_test.go
```

- **`brokenStore`** contains the interface `storage`, which is empty. So it has all methods, and only `Add` works. If the code calls another one, the test panics. That is good, because then your idea of the code is wrong.
- **`patientStore`** is about a visitor who closes the page too early. Then `r.Context()` ends, and a real database refuses to save anything.

Both tests fail:

```
--- FAIL: TestParcelThatIsNotSaved
    status 303, want 500
    the page doesn't say the number:
--- FAIL: TestVisitorLeavesEarly
    the courier has the parcel, but the shop didn't save it
```

**This is the second bug.** The old code ignored the error of `INSERT`, and sent the visitor to the list as if all was well. In Java, an exception would have made noise. In Go, an ignored error is silent. The tool [errcheck](https://github.com/kisielk/errcheck) finds such lines.

```go file=shop/handlers.go change
```

- **The error** is now in the log, and the page names the number. So somebody can write it down. That isn't pretty, but nothing gets lost.
- **`context.WithoutCancel`** makes a context that doesn't end with the visitor. From here on, the parcel exists, so the shop must finish.

## Try it

1. Use `r.Context()` in `create` again. Only `TestVisitorLeavesEarly` fails. Undo it.
2. In `TestParcelThatIsNotSaved`, visit `GET /` instead. Look at the panic: it names the line that needs more than `Add`. Undo it.

Read more: [`context.WithoutCancel`](https://pkg.go.dev/context#WithoutCancel).

## Bug hunt

A `Shelf` knows which parcels wait in the shop for their customers, and keeps them in PostgreSQL. `Put` puts several parcels there, or none of them. `Take` gives one to its customer. `Waiting` lists the parcels of a customer.

This hunt needs the database, so set `TEST_DATABASE_URL` as in chapter 35.

The code is in `hunts/15-database`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 15
```

`testdb.New(t)` from `resi-workshop/testdb` gives your test an empty place in the database.

```go solution=15-database/shelf_test.go
```

---
title: One place that renders pages
slug: render-pages
section: views-package
deletes: internal/handlers/render.go
summary: Send a page only when it is complete.
---

## What you build

In chapter 12, a mistake in a template stopped the page halfway, with the status `200`. Now visitors get either the whole page or an error message. The code for that moves to a package of its own, `views`.

## Build it

### Fill first, then send

`Execute` writes while it fills the template. If it finds a mistake in the middle, the first part is already on its way, and the status with it. You can't take back either of them.

So the template first writes into memory. Move the file:

```bash
mkdir internal/views
mv internal/handlers/render.go internal/views/
```

`internal/handlers/render.go` is gone, and the new one looks like this:

```go file=internal/views/render.go
```

- **`bytes.Buffer`** collects bytes, like `ByteArrayOutputStream`. `Execute` accepts it, because it only needs an `io.Writer` (lesson 12).
- **`fill`** returns the page or an error, never half of it. Only then does `Render` choose the status.
- **`Render`** starts with a capital letter, because `handlers` needs it. `fill` stays inside.

This costs a little memory for each page, for as long as it takes to send it. For pages of a few kilobytes, that doesn't matter. Photos will be sent in another way.

### Use the package

```go file=internal/handlers/pages.go change
```

```go file=internal/handlers/galleries.go change
```

Now `handlers` knows `views` and `models`, and these two know nothing of each other.

### The tests

The test of the missing template belonged to `render`. It moves to the new package, and gets company:

```go file=internal/views/render_test.go
```

`t.TempDir()` creates a folder that disappears after the test. The case `broken.html` contains the reason for this chapter: the text before the mistake must not arrive.

```go file=internal/handlers/routes_test.go change
```

## Try it

1. In `gallery.html`, change `{{range .Photos}}` to `{{range .Pictures}}`, and open <http://localhost:4000/galleries/1>. Compare the page with what you saw in chapter 12.
2. Look at the status in the log. It's `500` now, so monitoring can notice the mistake.
3. Undo the change, and run `go test ./...`.

Read more: [`bytes.Buffer`](https://pkg.go.dev/bytes#Buffer).

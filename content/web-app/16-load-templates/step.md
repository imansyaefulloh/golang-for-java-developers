---
title: Find broken templates at the start
slug: load-templates
section: views-package
summary: Read all templates once, and don't start with a broken one.
---

## What you build

The app reads a template whenever somebody opens the page. So nobody notices a broken one until then. Now the app reads all of them when it starts, and refuses to start if one is broken.

## Build it

### Read all of them

```go file=internal/views/load.go
```

- **`filepath.Glob`** finds the files. A new page needs no entry in a list.
- **`%w`** wraps the original error, so the message says what the app was doing and what went wrong (lesson 18).
- **`pages = loaded`** comes last. So there is never half a list.

`fill` now only looks into the map:

```go file=internal/views/render.go change
```

This also saves work, because reading and parsing happens only once. Many requests can use the same template at the same time. The map needs no lock, because nobody changes it after the start.

### Stop at the start

```go file=main.go change
```

`log.Fatal` prints the error and ends the program with the exit code 1. That sounds harsh, but it's the best moment for it: you are still there, and nobody uses the app yet. A Spring application does the same if it can't create a bean.

### What it doesn't find

Loading finds mistakes in the language of the templates, such as a missing `{{end}}`. A misspelled field only shows when the template meets data. For that, you have the tests of the routes.

### The tests

```go file=internal/views/load_test.go
```

```go file=internal/views/render_test.go change
```

The tests of the handlers load the real templates:

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/log_test.go change
```

Why not once in `TestMain`, as before? `go test` doesn't repeat tests if nothing has changed, and shows `(cached)`. It remembers which files the tests have read, but only starts to watch when `m.Run()` is called. A changed template would go unnoticed.

## Try it

1. In `gallery.html`, delete one brace of `{{if .Photos}}`, and start the app. The message has the file and the line.
2. Run `go test ./...` twice, and find `(cached)`. Then change a word in a template and run it again.
3. With `air`, change a template and reload the page. `air` also watches HTML files, so it restarts the app for you.

Read more: [how `go test` caches results](https://pkg.go.dev/cmd/go#hdr-Test_packages).

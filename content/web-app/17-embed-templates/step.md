---
title: Templates inside the program
slug: embed-templates
section: better-views
summary: Compile the templates into the app, so that it runs from any folder.
---

## What you build

So far, the app only finds its templates if you start it in the right folder. Now they become a part of the program. In the end, Pigura is a single file that you can copy to a server.

## Build it

### Embed the files

Java puts such files into the JAR, and reads them with `getResource`. In Go, you name them in a comment:

```go file=templates/embed.go
```

`//go:embed` isn't an ordinary comment. The compiler reads it, and fills the variable below it with the files. There must be no space after `//`, and the package `embed` must be imported.

The files must be in the folder of the Go file or below it. `../` isn't allowed. That's why the folder `templates` becomes a small package.

### Load them from there

```go file=internal/views/load.go change
```

`embed.FS` is a file system that can only be read. `load` accepts the interface `fs.FS`, so it doesn't matter where the files come from.

`pages` is now filled before `main` starts. Go does that with all variables of a package, and in the right order across packages. An error can't be returned there, so `must` panics. That's fine for a mistake that is part of the program itself, and that no visitor can cause (lesson 19). `must` works for every type, because it's generic (lesson 15).

`main` gets its old form back, and so do the tests of the handlers:

```go file=main.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/log_test.go change
```

### Files that exist only in the test

`fs.FS` also helps in the tests. `fstest.MapFS` is a file system in memory:

```go file=internal/views/load_test.go change
```

```go file=internal/views/render_test.go change
```

## Try it

1. Compile the app, and start it from another folder:

   ```bash
   go build -o /tmp/pigura .
   ```

   ```bash
   cd / && /tmp/pigura
   ```

2. Change a template while this program runs, and reload the page. Nothing happens, because the program contains the old version.
3. Break a template, and run `go test ./...`. All packages that use it fail at once.

Read more: [`embed`](https://pkg.go.dev/embed).

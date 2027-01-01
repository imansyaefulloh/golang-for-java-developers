---
title: See changes at once
slug: live-reload
section: pages
summary: Restart the app whenever you save a file, and put the project under version control.
---

## What you build

So far, you stop and start the server after every change. From now on, a small tool does that when you save a file. You also start a Git repository, so you can always go back.

## Build it

### Restart by itself

Go compiles so fast that a restart takes about as long as a hot reload in Java. Spring's DevTools restart the app too. In Go, a separate program does it, and [`air`](https://github.com/air-verse/air) is the best known one.

Stop your server, and start `air` instead of `go run .`:

```bash
go run github.com/air-verse/air@v1.69.0
```

`go run` can start any program from its address and version. It downloads and compiles it, which takes a while the first time, and keeps the result for the next time. Your `go.mod` stays as it is, because the app itself doesn't need `air`.

`air` watches your files, compiles into the folder `tmp`, and starts the new program. If the code doesn't compile, you see the error, and the old version keeps running.

### Keep a history

Git shouldn't keep the folder `tmp`. Create this file:

```gitignore file=.gitignore
```

Then save what you have:

```bash
git init
git add .
git commit -m "Start Pigura"
```

`go.mod` belongs in Git. A compiled program doesn't.

From now on, commit at the end of every chapter. If something breaks, `git diff` shows what you changed.

## Try it

1. Leave `air` running, and open <http://localhost:4000>. Change the text in `home`, save, and reload the page in the browser.
2. Delete a closing bracket and save. Read the message of `air`, and reload the page: it still works. Then put the bracket back.
3. Look at `git diff`, and undo your change with `git restore main.go`.

Read more: [`go run`](https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program).

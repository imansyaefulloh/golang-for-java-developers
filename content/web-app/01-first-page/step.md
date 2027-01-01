---
title: A page in the browser
slug: first-page
section: first-steps
summary: Start the project, and answer the first request with HTML.
---

## What you build

In this project, you build **Pigura**, a photo gallery. In the end, people can sign up, upload photos, and publish a gallery or keep it private. You use a few small libraries, but no framework, so you see every part of a web app.

You write the app on your own computer. You need [Go 1.27](https://go.dev/dl/) or newer, and later Docker. It helps to know the lessons on this site, up to number 28. The [URL shortener](/project/setup) isn't required.

After this chapter, a page of your own is in the browser.

*The order of topics was inspired by [Web Development with Go](https://www.usegolang.com/) by Jon Calhoun. This site isn't affiliated with that course, and the app, the code and the texts are our own.*

## Build it

Create a folder with a module:

```bash
mkdir pigura
cd pigura
go mod init example.com/pigura
```

This writes `go.mod`, which has the job of `pom.xml`. Then create the first file. The name above the block is its path in your folder:

```go file=main.go
```

```java spring=HomeController.java region=home
```

Three things happen here:

- **`HandleFunc`** connects a path with a function. Spring finds `@GetMapping` by itself, but here you make the connection in `main`.
- **`ListenAndServe`** waits for requests until something goes wrong. The server is part of your program, so there is no Tomcat to add.
- **`home`** answers. `r` is the request, and `w` takes the answer. `Fprint` works like `Print`, but writes to its first argument.

Handlers return nothing. What the browser gets is what you wrote to `w`.

Each request runs in its own goroutine. So handlers run at the same time, like the threads of a servlet container, and variables that they share need protection (lesson 24).

## Try it

Start the server:

```bash
go run .
```

Then open <http://localhost:4000>. Ctrl+C stops the server.

If Go says `address already in use`, another program has port 4000. Choose another number, and use it in the whole project.

1. Open <http://localhost:4000/anything>. The same page appears, because the path `/` stands for everything that has no better match. Chapter 5 changes this.
2. Remove `localhost` from `ListenAndServe`, so that the address is `":4000"`. Now other devices in your network can open the page too. Put it back, because nobody else needs an unfinished app.

Read more: [`net/http`](https://pkg.go.dev/net/http).

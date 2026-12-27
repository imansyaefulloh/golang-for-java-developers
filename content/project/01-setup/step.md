---
title: Project setup and layout
slug: setup
summary: Create a module, choose a folder layout, and answer the first request.
---

## What you build

In eight steps, you build a URL shortener: a small web service that stores links in PostgreSQL. You write it on your own computer. Some steps also have a small program that runs here.

You need [Go 1.27](https://go.dev/dl/) or newer. From step 5 on, you also need Docker.

After this step, a server answers your browser.

## Build it

Create a folder and a module in it:

```bash
mkdir url-shortener
cd url-shortener
go mod init example.com/url-shortener
```

This writes `go.mod`. It does the job of `pom.xml`: it names the module and lists what it depends on. There are no plugins, because the `go` command already builds, tests and formats. Real modules are named after the place of their code, such as `github.com/rani/url-shortener`.

Then create the first file. The name above each block is its path in your folder:

```go file=main.go
```

```java spring=ShortenerApplication.java region=main
```

A Go web service contains its server. `ListenAndServe` only returns when something goes wrong, and `log.Fatal` then prints the error and ends the program.

### The layout

This is where the app is going:

```
url-shortener/
  go.mod
  main.go              settings, start and shutdown
  internal/
    link/              what a link is, codes, and checking URLs
    memory/            keeps links in memory
    postgres/          keeps links in a database
    web/               answers requests
```

Each folder is a package. Java projects often have packages for layers, such as `controller` and `service`. In Go, a package is named after what it offers, and few packages are enough.

`internal` is a special name: only code of this module can import what is inside. There is no `src/main` folder, and tests stand next to the code.

## Try it

Start the server:

```bash
go run .
```

In a second terminal, or in your browser:

```bash
curl http://localhost:8080
```

You see `Hello from the URL shortener`. Ctrl+C stops the server.

If Go says `address already in use`, another program has port 8080. Then use another number, such as 8090, everywhere in this project.

Now ask for `http://localhost:8080/anything`. The answer is the same, because the pattern `GET /` matches every path. Change it to `GET /{$}`, which matches only `/`, start the server again, and compare.

Read more: [organizing a Go module](https://go.dev/doc/modules/layout).

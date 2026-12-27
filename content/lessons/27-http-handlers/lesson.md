---
title: "HTTP handlers"
slug: http-handlers
section: web-service
summary: Answer questions about the stock over HTTP, and ask them yourself.
---

## The task

Write a small web server that tells how many pieces of a product are in stock. Programs here can't use the internet, so the same program also asks the questions.

## How Go does it

Java developers usually reach for a framework such as Spring. The JDK has a small server of its own, `HttpServer`, which the Java program uses. In Go, many real services are built on the standard library alone, with the package `net/http`.

A **handler** is a function with two parameters:

- `w`, an `http.ResponseWriter`, is where you write the answer.
- `r`, a `*http.Request`, contains the question.

`ResponseWriter` has a method `Write`, so all functions that write to a file or to the screen can write an answer, too. Here, it's `fmt.Fprintf`. If you don't set a status, it is 200.

The **mux** decides which handler answers which request. A pattern can contain the method and parts that vary:

```go
"GET /stock/{product}"
```

`r.PathValue("product")` gives you that part. The mux answers all other requests itself: with 404 if no path fits, and with 405 if only the method is wrong. The JDK's server compares just the beginning of the path. The rest is up to you.

`httptest.NewServer` starts a server on a free port, and is meant for tests. A real program uses a fixed port and runs until it is stopped:

```go
http.ListenAndServe(":8080", mux)
```

You don't configure any threads. The server handles each connection in a goroutine of its own.

On the other side, `http.Get` sends a request. A status such as 404 is not an error for it, because the server did answer.

## Watch out for

- **`http.Error` doesn't end the function.** Without the `return` after it, the handler goes on and writes a second answer behind the first.
- **Handlers run at the same time.** `stock` is only read here. As soon as a handler changes it, you need a mutex, as in lesson 24.
- **Close the body of each response,** with `defer resp.Body.Close()` after checking the error. Otherwise, connections stay open.
- **There are no time limits by default.** For a public server, create an `http.Server` and set fields such as `ReadHeaderTimeout`.

## Try this

1. Remove the `return` after `http.Error`, and look at the second answer.
2. Undo that, and change `GET` to `POST` in the pattern. The mux now refuses both requests.
3. Add a handler for `GET /stock` that prints how many products there are, and ask it.

Read more: [the package `net/http`](https://pkg.go.dev/net/http) and [routing in Go 1.22](https://go.dev/blog/routing-enhancements).

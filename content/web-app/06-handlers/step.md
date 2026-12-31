---
title: What a handler is
slug: handlers
section: pages
summary: Turn pages into values, and wrap all of them to log every request.
---

## What you build

Pages become values of one type, and the app logs each request. Both use the smallest and most important interface of `net/http`.

The programs here call three handlers: a value, a function, and one that wraps another.

## Build it

Everything that answers requests in Go is an `http.Handler`:

```go
type Handler interface {
	ServeHTTP(
		ResponseWriter, *Request,
	)
}
```

Any type with this method is a handler, and doesn't have to say so (lesson 12). Java's `HttpHandler` next to it plays the same role.

### A type as a handler

In your project, a page is now a struct:

```go file=pages.go
```

In Spring's world, the servlet is closest to it. `DispatcherServlet` is one, and it calls your controllers:

```java spring=PageServlet.java region=servlet
```

### A function as a handler

`showRequest` is a function and has no methods. `http.HandlerFunc(showRequest)` converts it to a type that has one. This isn't a call, but a conversion, like `float64(x)`. The type is this short:

```go
type HandlerFunc func(
	ResponseWriter, *Request,
)

func (f HandlerFunc) ServeHTTP(
	w ResponseWriter, r *Request,
) {
	f(w, r)
}
```

In Go, even a function type can have methods. Java does this conversion by itself, when you pass a lambda for an interface with one method.

`http.HandleFunc` from chapter 1 makes the conversion for you. `http.Handle`, without `Func`, expects a handler.

### A handler around another

Because everything is a handler, one can wrap another. That's called **middleware**, and it's what a servlet filter does:

```go file=log.go
```

`%q` puts the path between quotes and writes special characters as `\n`. Otherwise, a visitor could send a line break in the path, and write lines of their own into your log.

Now connect the parts:

```go file=main.go
```

`ListenAndServe` takes a handler too. Until now it was `nil`, and Go used the paths from `http.HandleFunc`.

## Try it

1. Run both programs here. Then wrap the last page twice: `logged(logged(…))`.
2. In your project, open some pages and watch the log. Most browsers also ask for `/favicon.ico`.
3. Send a line break: `curl "http://localhost:4000/a%0Ab"`. Then replace `%q` with `%s`, and send it again.

Read more: [`http.Handler`](https://pkg.go.dev/net/http#Handler).

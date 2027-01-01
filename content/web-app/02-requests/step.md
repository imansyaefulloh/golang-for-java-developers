---
title: What a request contains
slug: requests
section: first-steps
summary: Look at the method, path, query, headers and body that a browser sends.
---

## What you build

A page that shows you your own request. It helps you in the next chapters, and you delete it when you no longer need it.

The programs here send three requests to a handler, and print what arrives.

## Build it

A request is text: a method, a path, some headers and perhaps a body. `*http.Request` contains them already taken apart:

- **`r.Method`** is `GET`, `POST` or another method.
- **`r.URL.Path`** is the path without the query. `%C3%A9` has already become `é`.
- **`r.URL.Query()`** reads what follows the `?`. `Get` returns the first value, or `""` if there is none.
- **`r.Header`** is a map from names to lists of values. `Get` accepts names in any case, as Java does.
- **`r.Body`** can be read only once, like an `InputStream`. The server closes it for you.

In your project, create this file:

```go file=request.go
```

The headers are in a map, which has no order. So `slices.Sorted` sorts their names first. `r.Host` stands apart, because Go takes the header `Host` out of the map.

Then add a path for it:

```go file=main.go change
```

`request.go` belongs to the same package, so there is nothing to import.

## Try it

1. Run both programs here. Then send a request with the query `tag=a&tag=b`, and print `r.URL.Query()["tag"]` in Go.
2. In your project, stop the server with Ctrl+C and start it again. Open <http://localhost:4000/request?color=blue>. Your browser sends far more headers than you may expect.
3. Compare with `curl`, which sends only a few:

   ```bash
   curl "http://localhost:4000/request?color=blue"
   ```

4. Send another method with `curl -X DELETE http://localhost:4000/request`. The handler answers all of them, until chapter 7.

Read more: [`http.Request`](https://pkg.go.dev/net/http#Request).

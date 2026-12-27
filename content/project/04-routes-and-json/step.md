---
title: HTTP routes and JSON
slug: routes-and-json
summary: Create links, follow them, and look at their visits.
---

## What you build

Three routes make the app useful:

- `POST /api/links` creates a link.
- `GET /{code}` sends the visitor to the URL, and counts the visit.
- `GET /api/links/{code}` shows the link and its visits.

After this step, you can shorten a real URL. The links are still in memory.

## Build it

First a small helper that writes a value as JSON:

```go file=internal/web/json.go
```

The order matters. Headers come first, then `WriteHeader` with the status, then the body. A header that you set after `WriteHeader` is ignored.

Now the routes:

```go file=internal/web/web.go
```

```java spring=LinkController.java region=create
```

What Spring does with annotations is ordinary code here:

- **The handler is a struct** with what it needs: the store, the address and a function for new codes. You pass them in when you create it. That's all the dependency injection that this app needs.
- **`routes` lists all routes** in one place.
- **Each handler reads the request and writes the answer.** After an error, it must `return`, or it continues.
- **The JSON types stand apart from `link.Link`.** The names in the tags belong to the API, so changing the inside of the app doesn't change them by accident.

`showResponse(l)` converts a `Link`, which works because both structs have the same fields in the same order. Tags don't matter for this.

`fail` writes an unexpected error to the log, and tells the visitor only that something went wrong. Error texts can contain secrets.

The redirect uses status `302`, `http.StatusFound`. Browsers remember a `301`, and then later visits wouldn't reach the app or be counted.

A `GET` pattern also matches `HEAD` requests, which ask only for the headers. So `curl -I` with a short URL counts as a visit too.

Finally, connect the parts:

```go file=main.go
```

## Try it

```bash
go run .
```

```bash
curl -i -d '{"url": "https://go.dev/doc"}' http://localhost:8080/api/links
```

Open the `shortUrl` from the answer in your browser. Then look at the visits, with your own code:

```bash
curl http://localhost:8080/api/links/k3X9aQz
```

Now stop the server and start it again. Your link is gone, which step 5 changes. Also try to shorten `hello`. The app accepts it, which step 6 changes.

Read more: [routing in `net/http`](https://go.dev/blog/routing-enhancements).

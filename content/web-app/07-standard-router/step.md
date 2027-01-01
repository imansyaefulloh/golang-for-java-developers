---
title: Patterns of the standard router
slug: standard-router
section: routers
summary: Replace the switch with ServeMux, which knows methods and parameters.
---

## What you build

`ServeMux` from the standard library replaces your `switch`. It also checks the method, so a `POST` to the contact page no longer gets an answer meant for `GET`. And there is a new page with questions.

The programs here send six requests to a router.

## Build it

A pattern consists of a method and a path:

- **`GET /contact`** matches this path only. `GET` includes `HEAD`.
- **`GET /galleries/{id}`** has a parameter for one part of the path. `r.PathValue("id")` returns it.
- **`GET /{$}`** matches only `/`.
- **`/`** at the end stands for everything below. So `/` alone matches all paths, and `/static/` all that start with it.

If several patterns match, the most specific one wins, no matter which came first. `/galleries/new` is more specific than `/galleries/{id}`. The small Java router takes the first match instead, so there the order matters.

If two patterns overlap and none is more specific, the program panics when it starts. You notice it at once, not when a visitor comes.

In your project, add the new page:

```go file=pages.go change
```

Then replace the `switch`:

```go file=main.go change
```

`NewServeMux` creates a router. `http.HandleFunc` used a global one until now, to which any imported package can add paths. Your own router has only your routes.

`page` is a handler, so `mux.Handle` takes it as it is. `logRequests` doesn't change either, because the router is a handler too.

### What you get for free

If the path is known but the method isn't, `ServeMux` answers `405`, as the program here shows. Your app doesn't do that yet. Its pattern `/` catches everything else, also a `POST` to `/contact`, and answers `404`. The next chapter solves this.

## Try it

1. Run both programs here. In Go, move the line with `/galleries/new` to the top. Nothing changes. Then swap the two lines with `/galleries` in Java.
2. In Go, add a pattern `GET /{name}/new`, and read the message.
3. In your project, open <http://localhost:4000/questions>. Then compare these two:

   ```bash
   curl -i http://localhost:4000/contact
   ```

   ```bash
   curl -i -X POST http://localhost:4000/contact
   ```

Read more: [patterns of `ServeMux`](https://pkg.go.dev/net/http#hdr-Patterns-ServeMux).

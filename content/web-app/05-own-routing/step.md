---
title: Choose the page yourself
slug: own-routing
section: pages
summary: Write a small router with a switch, and answer unknown addresses with 404.
---

## What you build

The app shows the home page for every unknown address. Now it chooses the page itself, and answers with "Page not found" and the status `404`.

The programs here do the same for six addresses.

## Build it

**Routing** means choosing the code for a request. Libraries make it comfortable, but at its heart it's a `switch` over the path. In your project, one function gets all requests:

```go file=main.go change
```

A `case` in Go ends by itself, so there is no `break`. The functions for the pages stay as they were, except that `writePage` now gets a status.

`WriteHeader` sends the status and the headers. So it comes after `Header().Set` and before the body. Without it, the status is `200`.

### Why the status matters

People see the same page with either status. Programs don't: search engines keep pages with `200`, and monitoring counts `404`. Constants such as `http.StatusNotFound` say what the number means.

### Paths are compared exactly

The output shows what this router thinks of similar addresses. The query isn't part of the path. But `/Contact` and `/contact/` are other paths than `/contact`, in both languages.

## Try it

1. Run both programs here. Then let `/contact/` show the contact page too. In Go, a `case` can have several values, as in Java.
2. In your project, open <http://localhost:4000/nope>, and look at the status:

   ```bash
   curl -i http://localhost:4000/nope
   ```

3. Open `/%63ontact`. It works, because `%63` is a `c`, and `r.URL.Path` is already decoded. `r.URL.EscapedPath()` returns the path as it was sent. You need it when a name in the path can contain a slash, written as `%2F`.

Read more: [`url.URL`](https://pkg.go.dev/net/url#URL).

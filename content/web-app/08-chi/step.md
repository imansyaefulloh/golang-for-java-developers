---
title: "chi: parameters, groups and middleware"
slug: chi
section: routers
deletes: request.go
summary: Add the first library, and give a group of routes its own middleware.
---

## What you build

The app gets a page for each gallery, for now without photos. It uses `chi`, a small router from outside the standard library, and survives a handler that panics.

## Build it

### Why another router?

`ServeMux` is enough for many apps. Pigura will have about thirty routes, and whole groups of them need the same middleware, for example a check that the user is signed in. `chi` has groups, and a separate handler for unknown addresses.

It also fits what you have. Its handlers and middleware are those of `net/http`, so you could replace it later.

Add it to the project:

```bash
go get github.com/go-chi/chi/v5@v5.5.0
```

This adds the version to `go.mod`, and checksums to the new file `go.sum`. Both belong in Git. `v5` is part of the address, because version 5 isn't compatible with version 4. So a program can even contain both.

### A page with a parameter

```go file=galleries.go
```

```java spring=GalleryController.java region=gallery
```

`URLParam` returns text, and you convert it yourself. Spring converts it to `long` for you, and answers `400` for `/galleries/cats`. Here you decide, and such a gallery doesn't exist, so `404` fits better.

The page contains a number that you have checked. Never put other text from a request into HTML like this. Section 4 shows why, and what to do instead.

### The routes

```go file=main.go change
```

- **`Use`** adds middleware. The first one is the outermost, so your log comes first.
- **`Recoverer`** catches a panic, logs it and answers `500`. Without it, `net/http` also survives the panic, but the browser gets no answer.
- **`GetHead`** lets `GET` routes answer `HEAD` too. `ServeMux` does that by itself, and `chi` doesn't.
- **`NotFound`** is for unknown paths only. A wrong method now gets `405`.
- **`Route`** starts a group with a common path. Its middleware `noStore` is only for galleries.

`home.ServeHTTP` without brackets is the method of this one value, as a function. Java writes `home::handle`.

In Spring, a filter knows nothing of controllers, so it has to check the path itself:

```java spring=NoStoreFilter.java region=filter
```

Finally, delete `request.go`. The log and your browser's tools now show what you need. Then clean up `go.mod`:

```bash
go mod tidy
```

## Try it

1. Open <http://localhost:4000/galleries/7>, `/galleries/0` and `/galleries/cats`.
2. Compare the headers of a gallery with those of the home page. Only one has `Cache-Control`:

   ```bash
   curl -I http://localhost:4000/galleries/7
   ```

3. Add the line `panic("oh no")` at the start of `showGallery`, and open a gallery. The log shows where it happened, the browser gets `500`, and the app keeps running.

Read more: [`chi`](https://go-chi.io).

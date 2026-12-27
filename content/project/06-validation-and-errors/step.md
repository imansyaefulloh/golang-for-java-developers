---
title: Validation and error responses
slug: validation-and-errors
summary: Refuse what isn't a web address, and explain every error in the same way.
---

## What you build

So far, the app shortens any text, even `javascript:alert(1)`. Now it accepts only web addresses, limits the size of requests, and describes all errors as JSON.

The programs here check five URLs.

## Build it

Bean Validation uses annotations. Go's standard library has nothing like it, and an ordinary function is enough:

```go file=internal/link/url.go
```

```java spring=LinkController.java region=request
```

`url.Parse` accepts almost everything, also `go.dev/doc`, which it takes for a path. So the function also checks the scheme and the host.

`RuneCountInString` counts characters. `len` would count bytes, and `é` has two of them.

### One format for errors

`application/problem+json` is a standard format for errors, [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457). Spring has `ProblemDetail` for it:

```go file=internal/web/json.go
```

```java spring=ErrorAnswers.java region=notfound
```

### The routes

Every `http.Error` becomes `problem`:

```go file=internal/web/web.go
```

New are also:

- **`MaxBytesReader`** stops reading after 8 KB. Without it, one request could fill the memory.
- **`errors.AsType`** finds that error among others, so the app can answer `413` instead of `400`.
- **`IsCode`** avoids a query for texts that can't be a code.
- **The pattern `/`** catches all other requests, so they also get an answer in the same format. This has a price: `DELETE /api/links` now gets `404`. Without this pattern, Go would answer `405`, because the path exists and only the method is wrong.

The statuses differ on purpose. `400` means that the app can't read the request, and `422` that it can, but refuses the URL.

## Try it

1. Run both programs here. Then add a URL with a space in the host, such as `https://go .dev`, to both lists. Both programs refuse it. With a space in the path, such as `https://go.dev/a b`, they differ: `url.Parse` accepts it, and Java's `URI` doesn't.
2. In your project, start the app as in step 5 and send a bad URL:

   ```bash
   curl -i -d '{"url": "javascript:alert(1)"}' http://localhost:8080/api/links
   ```

3. Send something that isn't JSON, and ask for a code that doesn't exist.

Read more: [`net/url`](https://pkg.go.dev/net/url).

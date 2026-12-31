---
title: Lists and public pages
slug: gallery-pages
section: galleries
summary: Show private galleries to their owner, and published ones to everybody.
---

## What you build

Users see a list of their galleries, and can publish them. Everybody can look at the published ones.

## Build it

### One rule for who sees what

```go file=internal/models/galleries.go change
```

- **`VisibleTo`** is the whole rule in one line. Every page asks it, so no page can have its own version.
- **`BelongsTo`** works with `nil`, which means that nobody is signed in.
- **`list`** puts a condition into the SQL text. That's safe only because each condition is written in this file. Values still go through `$1`.
- **`LIMIT`** keeps the public list short. A bigger site would have pages to turn.

### The handlers

```go file=internal/handlers/galleries.go change
```

For a private gallery, strangers get "not found", and not "forbidden". Otherwise, the numbers would tell them which private galleries exist.

A browser doesn't send a checkbox that isn't checked. So a missing `published` means "private".

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

### The pages

```html file=templates/galleries.html
```

```html file=templates/your-galleries.html
```

```html file=templates/gallery.html change
```

```html file=templates/edit-gallery.html change
```

```html file=templates/account.html change
```

```html file=templates/layout.html change
```

```html file=templates/home.html change
```

The public list doesn't say who owns a gallery. The app knows only the email address, and that's nobody's business.

### The tests

```go file=internal/handlers/galleries_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/user_test.go change
```

```go file=internal/models/galleries_test.go change
```

## Try it

1. Create a gallery, and open its page in a second browser without an account. Publish it, and reload the page there.
2. Take it back, and reload again.

Read more: [status codes `403` and `404`](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/403).

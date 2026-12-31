---
title: Load the user for every request
slug: load-the-user
section: current-user
summary: Let every page know who is signed in.
---

## What you build

The navigation shows "Your account" to users, and "Sign in" to everybody else. For that, every page must know who is there.

## Build it

### Find the user once

```go file=internal/handlers/user.go
```

- **`loadUser`** is a middleware. It runs before every handler, and puts the user into the context of the request.
- **`r.WithContext`** returns a copy of the request with the new context.
- **No cookie** means no query. Strangers cost the database nothing.
- **`currentUser`** returns `nil` if nobody is signed in. That's the only place that knows the key.
- **`no-store`** now belongs to every page of a user, because each one shows who is signed in.

```go file=internal/handlers/routes.go change
```

### Every page gets the same two things

```go file=internal/views/render.go change
```

The layout needs `SignedIn`, and the content needs its own data. `Page` has room for both. `render` in `user.go` fills it, so the handlers don't have to think about it.

```html file=templates/layout.html change
```

`{{template "content" .Data}}` gives the content only its own part. That's why none of the other templates change.

### The handlers get shorter

```go file=internal/handlers/session.go change
```

```go file=internal/handlers/pages.go change
```

```go file=internal/handlers/galleries.go change
```

```go file=internal/handlers/signin.go change
```

```go file=internal/handlers/signup.go change
```

### The tests

```go file=internal/handlers/user_test.go
```

```go file=internal/views/render_test.go change
```

## Try it

1. Sign in, and visit several pages. Then sign out, and watch the navigation.
2. Stop the database with `docker compose stop`. As a stranger, you can still read the home page. With a session, you get an error. Start it again with `docker compose up -d --wait`.

Read more: [`Request.WithContext`](https://pkg.go.dev/net/http#Request.WithContext).

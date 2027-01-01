---
title: Pages only for signed-in users
slug: protected-pages
section: current-user
summary: Protect a group of routes, and sign out on all devices.
---

## What you build

All pages below `/account` need a user. A new button there ends every session, for example after losing a phone.

## Build it

### Two guards

```go file=internal/handlers/user.go change
```

- **`requireUser`** sends strangers to the form.
- **`strangersOnly`** does the opposite. Somebody who is signed in doesn't need the form.

They don't ask the database. `loadUser` has already done that.

### Groups of routes

```go file=internal/handlers/routes.go change
```

Everything inside `r.Route("/account", …)` gets the guard. A new page can't forget it, if you put it into the group. `r.Group` does the same without a common path.

In Spring Security, the paths are in the configuration, and the controller gets the user as a parameter:

```java spring=SecurityConfig.java region=security
```

```java spring=AccountController.java region=account
```

There, the rule and the page are in different files. In Go, the guard stands next to the route.

### Sign out everywhere

```go file=internal/models/sessions.go change
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/session.go change
```

`currentUser(r).ID` would crash for a stranger, because `currentUser` returns `nil`. It's safe here, because the route is behind `requireUser`.

```html file=templates/account.html change
```

This works because Pigura keeps its sessions in the database. With signed tokens (chapter 35), a server can't take them back.

### The tests

```go file=internal/handlers/user_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/sessions_test.go change
```

## Try it

1. Sign in with two browsers. Choose "Sign out everywhere" in one of them, and reload the page in the other one.
2. Open <http://localhost:4000/account> without a session, and <http://localhost:4000/sign-in> with one.

Read more: [groups of routes in chi](https://pkg.go.dev/github.com/go-chi/chi/v5#Router).

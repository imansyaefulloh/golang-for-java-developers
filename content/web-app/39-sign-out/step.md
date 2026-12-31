---
title: Recognize the user, and sign out
slug: sign-out
section: sessions
summary: Give each user a page of their own, and a way out.
deletes: templates/signed-up.html
---

## What you build

After signing up, people are signed in at once. They have a page for their account, which nobody else can see, and a button to sign out.

## Build it

### End a session

```go file=internal/models/sessions.go change
```

### The account and the way out

```go file=internal/handlers/session.go change
```

- **`showAccount`** sends strangers to the form. Section 17 finds a way to do that for many pages.
- **`signOut`** deletes the session in the database, and then the cookie. The cookie alone wouldn't be enough: somebody may have a copy, and it would still work.
- **An age in the past** is how a server deletes a cookie. There is no other command for it.

```html file=templates/account.html
```

`{{.CreatedAt.Format "January 2, 2006"}}` calls a method in the template. Go describes the format with a fixed example date, not with letters such as `yyyy`.

Signing out is a form with `POST`, and not a link. It changes something, and browsers may load a link in advance, before you click on it.

### The routes

```go file=internal/handlers/routes.go change
```

`r.With(noStore)` uses the middleware for one route only. The browser must not keep this page. Otherwise, the next person at the computer could go back to it after you have signed out.

```go file=internal/handlers/app.go change
```

```html file=templates/home.html change
```

### Signed up means signed in

```go file=internal/handlers/signup.go change
```

`templates/signed-up.html` isn't needed any more. Delete it.

### The tests

```go file=internal/handlers/session_test.go
```

`TestSignOut` keeps the old cookie, and tries it again after signing out.

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/signup_test.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/models/sessions_test.go change
```

## Try it

1. Sign up with a new address, and look at your account. Then sign out, and press the back button of the browser.
2. Sign in with two browsers, and sign out in one of them. The other one stays signed in, because each has a session of its own.
3. Copy the cookie before you sign out, and use it afterwards with `curl -i -b session=<token> http://localhost:4000/account`.

This is the end of the third stage. Pigura knows its users, and keeps their passwords and sessions safe. Next come relations between tables, a better way to change them, and emails.

Read more: [`Time.Format`](https://pkg.go.dev/time#Time.Format).

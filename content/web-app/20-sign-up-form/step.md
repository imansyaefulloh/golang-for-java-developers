---
title: A form and its route
slug: sign-up-form
section: sign-up-page
summary: Send an email address and a password to the app, and answer.
---

## What you build

People can fill in a form to sign up. For now, the app only answers with the email address that it received. It stores nothing yet.

## Build it

### The form

```html file=templates/sign-up.html
```

- **`method` and `action`** say how and where the browser sends the form.
- **`name`** is the name under which the app finds the value. An input without it isn't sent.
- **`label`** with `for` belongs to the input with this `id`. A click on the text selects the input, and screen readers announce it.
- **`autocomplete="new-password"`** lets password managers suggest a new password.
- **`autofocus`** puts the cursor into the first input.

### One path, two methods

`GET` shows the form, and `POST` receives it. Both can use the same path:

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/signup.go
```

`PostFormValue` reads the body of the request, and returns the value or `""`. The similar `FormValue` also looks at the address. Data that belongs into a form shouldn't come from there.

In Spring, `@RequestParam` would find the value in both places.

```html file=templates/signed-up.html
```

The navigation gets a link:

```html file=templates/layout.html change
```

### Why not GET?

With `GET`, the browser puts all inputs into the address. The password would be visible, and would end up in the history and in log files. `GET` is also only meant for requests that change nothing.

`POST` alone doesn't protect the password on its way, though. That takes HTTPS, which comes in section 23. Until then, the app only answers to your own computer.

### The tests

```go file=internal/handlers/signup_test.go
```

`url.Values` is a map from names to lists of values, because a form can contain a name more than once. `Encode` writes it in the way that browsers send it.

```go file=internal/handlers/routes_test.go change
```

## Try it

1. Sign up at <http://localhost:4000/sign-up>. Then reload the page. The browser asks whether it should send the form again. Chapter 22 changes that.
2. Send the form without a browser:

   ```bash
   curl -d "email=dewi@mail.example" http://localhost:4000/sign-up
   ```

3. Change `method="post"` to `method="get"`, send the form with an invented password, and look at the address. Then change it back.

Read more: [`Request.PostFormValue`](https://pkg.go.dev/net/http#Request.PostFormValue).

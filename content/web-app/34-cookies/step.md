---
title: Set and read a cookie
slug: cookies
section: cookies
summary: Let the browser remember who signed in, and find the hole in it.
deletes: templates/signed-in.html
---

## What you build

After signing in, the home page greets you. The browser sends your email address with every request, in a cookie. That works, but it isn't safe yet, and you will see why.

The programs here show the headers that go back and forth.

## Build it

### How a cookie works

HTTP has no memory. Each request stands alone, and the server can't know that two of them come from the same person.

A **cookie** is a small text that the server gives to the browser, in the header `Set-Cookie`. From then on, the browser sends it back to the same server with every request, in the header `Cookie`. Run the programs, and look at both.

### Give the browser a cookie

```go file=internal/handlers/signin.go change
```

`Path: "/"` sends the cookie to all pages. Otherwise, it would depend on the address that has set it.

Now the answer is a redirect, as after signing up. So a reload doesn't send the password again, and `templates/signed-in.html` isn't needed. Delete it.

### Read it

```go file=internal/handlers/pages.go change
```

`r.Cookie` returns an error if there is no such cookie. That's normal here, and means that nobody is signed in.

```go file=internal/handlers/routes.go change
```

```html file=templates/home.html change
```

### The hole

Look at the last request in the output. Somebody has written another name into the cookie, and the server believes it. A cookie is under the control of the visitor, like every other part of the request.

So this version is only for your computer, and only for a few chapters. The next one shows two ways out.

### The tests

```go file=internal/handlers/signin_test.go change
```

```go file=internal/handlers/database_test.go change
```

`open` takes the cookies from an earlier answer, as a browser does.

## Try it

1. Sign in, and find the cookie in the developer tools of your browser. In Chrome, it's under Application, and in Firefox under Storage.
2. Change its value there to another address, and reload the page. You are now somebody else, without a password.
3. Do the same without a browser:

   ```bash
   curl -b user=budi@mail.example http://localhost:4000/
   ```

Read more: [MDN on cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Cookies).

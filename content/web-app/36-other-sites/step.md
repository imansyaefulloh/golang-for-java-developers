---
title: Stop requests from other sites
slug: other-sites
section: cookies
summary: Attack your app from a page of your own, and refuse such forms.
---

## What you build

A form can send its data to any site, not only to its own. You use that to attack Pigura, and then stop it with a few lines.

## Build it

### The attack

Save this as `attack.html`, somewhere outside of the project. Use an account that you have created:

```html
<!doctype html>
<h1>You have won!</h1>
<form method="post" action="http://localhost:4000/sign-in">
  <input type="hidden" name="email" value="budi@mail.example">
  <input type="hidden" name="password" value="correct horse">
  <button>Get your prize</button>
</form>
```

Open the file in your browser, and click the button. You are now signed in to Pigura as `budi`. If you upload photos next, they belong to Budi's account, and Budi can see them.

This is **cross-site request forgery**, or CSRF. Other forms are worse, such as "delete my gallery". The page never sees the answer, but it doesn't have to.

`SameSite: Lax` already helps with those. The browser doesn't send your cookie with a form from another site, so you aren't signed in there. But signing in needs no cookie. And a **site** is larger than you may think: `localhost:4001` and `localhost:4000` are the same site, like `blog.pigura.example` and `pigura.example`.

### The defense

Browsers say where a request comes from. The header `Sec-Fetch-Site` contains `same-origin` only if the page has the same address, including the port. A page can't change this header.

```go file=internal/handlers/origin.go
```

```go file=internal/handlers/routes.go change
```

- **`GET` and `HEAD`** are always allowed. A link from another site must work. So requests with `GET` must never change anything.
- **Old browsers** don't send this header. For them, Go compares `Origin` with the address of the server.
- **Programs like `curl`** send neither, and are allowed. They don't have the cookies of your visitors, so they can't act in their name.

### In Spring

Spring Security refuses such forms as soon as it's there. It uses an older way: each form contains a secret value in a hidden field, which other sites can't know.

```java spring=SecurityConfig.java region=security
```

Thymeleaf adds the hidden field to every form with `th:action`. In Go, your templates stay as they are.

### The tests

```go file=internal/handlers/origin_test.go
```

`null` is what a browser sends for a file on your disk.

## Try it

1. Restart the app, and click the button in `attack.html` again. Then look at the log.
2. Pretend to be a browser on another site:

   ```bash
   curl -i -H "Sec-Fetch-Site: cross-site" -d "email=x" http://localhost:4000/sign-in
   ```

3. Look at the header of a normal sign-in, in the network tab of the developer tools.

Read more: [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection), and [OWASP on CSRF](https://owasp.org/www-community/attacks/csrf).

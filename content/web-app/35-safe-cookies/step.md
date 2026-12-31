---
title: Cookies that are hard to steal or change
slug: safe-cookies
section: cookies
summary: Protect a cookie from scripts, and recognize a changed one.
---

## What you build

Every cookie of Pigura gets the same protection. And you see how a server recognizes a changed cookie.

## Build it

### Hard to steal

Who has your cookie can act as you. All cookies now go through one function, so that none of them misses a protection:

```go file=internal/handlers/cookies.go
```

- **`HttpOnly`** hides the cookie from scripts. If somebody gets a script into your page after all (chapter 11), it can't read the cookie.
- **`Secure`** sends the cookie only through HTTPS, so nobody in the same network can read it. Your computer has no HTTPS yet, so the server must switch it on.
- **`SameSite: Lax`** keeps the cookie at home when a form on another site sends a request to yours. The next chapter needs that.

```go file=internal/handlers/app.go change
```

```go file=main.go change
```

```go file=internal/handlers/signin.go change
```

### Hard to change

Nothing stops visitors from changing a cookie. But the server can notice it, with a **signature**. That's what the programs here do.

HMAC mixes a value with a secret key, and returns a hash. The server puts the value and this signature into the cookie. When it comes back, the server calculates the signature again. Who changes `dewi` to `budi` would also have to change the signature, and can't do that without the key.

`hmac.Equal` always takes the same time. With `==`, the time could show how many of the first characters are right.

Tokens with a signature, such as JWT, work like this. They have a disadvantage: the server can't take them back. If somebody steals one, it works until it expires.

### What Pigura does

Pigura takes the other way. Its cookie will contain a long random text that means nothing by itself, and the database knows whose it is. Nobody can guess another one, so it needs no signature. And the app can end it at any time. Section 14 builds that. Until then, the hole from the last chapter stays open.

### The test

```go file=internal/handlers/cookies_test.go
```

## Try it

1. In the program, change the key after the cookie is signed. Which lines change?
2. Sign in to Pigura, open the console of the browser, and type `document.cookie`. The result is empty. Remove `HttpOnly`, sign in again, and compare.
3. Look at the header with `curl -i`, with an account that you have created:

   ```bash
   curl -i -d "email=dewi@mail.example&password=correct horse" http://localhost:4000/sign-in
   ```

Read more: [`http.Cookie`](https://pkg.go.dev/net/http#Cookie).

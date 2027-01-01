---
title: Read and check the form
slug: check-the-form
section: sign-up-page
summary: Refuse wrong input, and say what is wrong next to the field.
---

## What you build

The app checks what it gets. If something is wrong, the form appears again, with a message next to the field and without losing the email address. If all is well, the browser goes to a new page.

## Build it

### The rules

Rules belong to the model, because they have nothing to do with HTTP:

```go file=internal/models/signup.go
```

- **`mail.ParseAddress`** also accepts `Dewi <dewi@mail.example>`. The comparison refuses that. Whether the address really exists, only an email can show.
- **`RuneCountInString`** counts characters, and `len` counts bytes (lesson 6). People think in characters.
- **72 bytes** is the most that the method for storing passwords reads. Section 11 explains it.

There is no rule for digits or symbols. Length helps more, and such rules mostly lead to `Password1!`.

### The handler

```go file=internal/handlers/signup.go
```

- **`MaxBytesReader`** stops reading after 10,000 bytes. Without it, somebody could send gigabytes.
- **`ParseForm`** returns an error, which `PostFormValue` hides. `r.PostForm` contains only the values from the body.
- **`422 Unprocessable Entity`** says that the app understood the request, but doesn't accept the content.
- **`303 See Other`** sends the browser to another page with `GET`. So reloading that page doesn't sign up a second time.

The password never goes back into the page. Browsers and caches could store it.

```go file=internal/handlers/routes.go change
```

### The messages

```html file=templates/sign-up.html change
```

- **`.Problems.email`** reads the entry `email` of the map. If there is none, `if` and `with` leave their part out.
- **`with`** is like `if`, and also makes the value the dot.
- **`aria-describedby`** connects the input with its message, so screen readers read both.
- **`required` and `minlength`** let the browser check before it sends anything. That's quicker for people, but no protection: `curl` ignores it. The app must always check again.

```html file=templates/signed-up.html change
```

### In Spring

The rules are annotations, and `@Valid` checks them:

```java spring=SignUpController.java region=valid
```

`BindingResult` must come right after the form. Otherwise, Spring throws an exception instead of calling the method. `@Size` counts the length of a Java string, so here 72 isn't the number of bytes.

### The tests

```go file=internal/models/signup_test.go
```

```go file=internal/handlers/signup_test.go change
```

```go file=internal/handlers/routes_test.go change
```

## Try it

1. Send the empty form in the browser. The message comes from the browser, and nothing appears in the log.
2. Now go around the browser, and look for the two messages in the answer:

   ```bash
   curl -i -d "email=dewi&password=secret" http://localhost:4000/sign-up
   ```

3. Sign up with valid data, and reload the page. The browser no longer asks, and the number on the home page stays the same.
4. Send a script as the email address, and look at the attribute `value` in the answer:

   ```bash
   curl -d 'email="><script>alert(1)</script>' http://localhost:4000/sign-up
   ```

This is the end of the second stage. The app has a design and a form, but forgets everything when it stops. Section 9 brings the database.

Read more: [`http.MaxBytesReader`](https://pkg.go.dev/net/http#MaxBytesReader).

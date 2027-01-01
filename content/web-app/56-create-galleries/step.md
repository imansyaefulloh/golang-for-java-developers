---
title: Create and rename a gallery
slug: create-galleries
section: galleries
summary: Two forms that share their rules.
---

## What you build

Signed-in users create a gallery, and change its title.

## Build it

### Rules for a title

```go file=internal/models/galleries.go change
```

`TitleProblem` says what is wrong, and the form shows it. The database has the same limit as a second lock. `utf8.RuneCountInString` counts characters, as `char_length` does in PostgreSQL. `len` would count bytes, and an `é` has two.

### Read a form

Signing in already reads a form with a limit for its size. That part becomes a function of its own:

```go file=internal/handlers/form.go change
```

### Two pages, four routes

```go file=internal/handlers/galleries.go change
```

- **`galleryForm`** is what both pages show: the gallery as it was typed, and the problem.
- **After saving**, the user goes back to the page for editing. In the next chapters, it also gets the photos.

```go file=internal/handlers/routes.go change
```

Both `/galleries/new` and `/galleries/{id}` fit the address `/galleries/new`. chi chooses the route without a parameter, whatever the order.

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/notice.go change
```

### The pages

```html file=templates/new-gallery.html
```

```html file=templates/edit-gallery.html
```

```html file=templates/account.html change
```

`maxlength` in the browser helps honest people. Others send what they want, so the server checks again.

### A hole that stays open

`updateGallery` finds the gallery by its number, and saves it. It never asks **whose** gallery it is. Every user can rename every gallery. Can you already see how? Chapter 58 attacks it, and closes it.

### The tests

```go file=internal/handlers/galleries_test.go
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/galleries_test.go change
```

## Try it

1. Create a gallery from your account page, and rename it.
2. Use the title `<b>Sea</b>`. The page shows it as text (chapter 11).
3. Send an empty title past the browser's check. Sign in with `curl` first, which keeps the cookie in a file:

   ```bash
   curl -c jar -d "email=dewi@mail.example&password=correct horse" http://localhost:4000/sign-in
   ```

   ```bash
   curl -i -b jar -d "title=" http://localhost:4000/galleries
   ```

Read more: [strings, bytes and runes in Go](https://go.dev/blog/strings).

---
title: Forms and pages
slug: forms-and-pages
section: pages
summary: Test what a page shows, and what happens to text that looks like HTML.
---

## What you build

The handlers write HTML with `Fprintf`. So what happens if a customer's name contains HTML? And what happens to a form with a mistake?

## Build it

Ask both questions first:

```go file=shop/pages_test.go
```

Both tests fail. A name with a script is a script in the page, and every browser would run it. **This is the fourth bug,** and the most dangerous one. It is called cross-site scripting. Whoever can choose a name can use the shop with the password of its owner.

The second test isn't about a bug. Until now, a wrong form gave a white page with one sentence, and everything that was typed was gone. So it describes what you would like to have.

### Templates

The package `html/template` escapes text by itself, and it knows the place: inside a tag, in an address, or in a script. You know it from [Pigura](/web-app/first-page).

```go file=shop/pages.go
```

```html file=shop/pages/top.html
```

```html file=shop/pages/home.html
```

```html file=shop/pages/parcel.html
```

```html file=shop/pages/late.html
```

```html file=shop/pages/printed.html
```

`writePage` fills a buffer first. If a template has a mistake, the visitor gets a clean error, and a test sees the status 500.

```go file=shop/handlers.go change
```

Run the tests. In the golden file, only the two wrong forms are different. All other pages are the same, byte by byte, although each of them is now made in another way:

```text file=shop/testdata/today.txt change
```

### How much of a page should a test check?

- **Little,** in a test for one rule: is this text there, and is that one not? `strings.Contains` is enough.
- **Everything,** in a golden file, as long as you rebuild the code.
- **The look:** never here. Whether a page is nice, a person must see.

With Spring, MockMvc does the same without a server. `@WebMvcTest` creates only the controller, and `@MockitoBean` the stand-ins:

```java java=ShopControllerTest.java region=escape
```

## Try it

1. In `pages.go`, import `text/template` instead of `html/template`. It compiles, and one test saves you. Undo it.
2. In `late.html`, write `{{.Nummer}}`. What does the test say, and what the log? Undo it.

Read more: [`html/template`](https://pkg.go.dev/html/template).

## Bug hunt

`Page` is a handler with a form that searches for parcels by the name of a customer. Its comment says which names are allowed, when it searches, and what the page shows. Names and parcels can contain any text.

The words on the page aren't promised, except for "No parcels".

The code is in `hunts/16-pages`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 16
```

```go solution=16-pages/search_test.go
```

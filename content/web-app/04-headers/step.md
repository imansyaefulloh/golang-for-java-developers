---
title: A contact page and response headers
slug: headers
section: pages
summary: Add a second page, and tell the browser what it gets.
---

## What you build

A contact page. On the way, you find out why the browser sometimes shows HTML as plain text, and how to prevent it.

## Build it

Try it the short way first. Add this function to `main.go`:

```go
func contact(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `Questions? Write to <a href="mailto:hello@pigura.example">hello@pigura.example</a>.`)
}
```

Text between backquotes can contain `"` without a backslash, similar to a text block in Java. Then connect it in `main`:

```go
http.HandleFunc("/contact", contact)
```

Open <http://localhost:4000/contact>. The browser shows the tags instead of a link.

### What happened

The header `Content-Type` tells the browser what the body is. If you don't set it, Go looks at the first 512 bytes and guesses. The home page starts with `<h1>`, so Go guessed HTML. The contact page starts with a word, so Go guessed plain text.

A guess isn't good enough. It would also be dangerous the other way around, if text from a user were taken for HTML. So the app says what it sends:

```go file=main.go change
```

`writePage` is used by both pages, so none of them can forget the header.

### The order matters

An answer goes out in this order: status, headers, body. The first write to `w` sends the status and the headers. A header that you set after that is ignored, without an error.

## Try it

1. Reload the contact page. Now it has a link.
2. Look at the headers. `-i` shows them, and `Date` and `Content-Length` come from Go:

   ```bash
   curl -i http://localhost:4000/contact
   ```

3. In `writePage`, swap the two lines, and look at the headers of the contact page again. Then swap them back.

Read more: [`http.ResponseWriter`](https://pkg.go.dev/net/http#ResponseWriter).

---
title: Why templates escape text
slug: escaping
section: templates
summary: Let a script into your page, and then keep it out.
---

## What you build

"Page not found" also says which address is missing. That sounds harmless, but the address comes from a stranger. You first build it the unsafe way, attack your own page, and then repair it.

The programs here put four texts into a page. In Java, a small function escapes them. In Go, `html/template` does.

## Build it

### The unsafe way

The page now needs the request, so `notFound` becomes a function. Two files use it:

```go file=routes.go change
```

```go file=galleries.go change
```

`galleries.go` also gets shorter, because its last part moves to a function `render`, which follows below.

In `pages.go`, delete the variable `notFound`, and add this for now:

```go
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprintf(w, "<h1>Page not found</h1><p>There is no page at %s.</p>", r.URL.Path)
}
```

The second user of templates is on its way, so the steps from the last chapter get a file of their own:

```go file=render.go
```

`any` accepts every value, like `Object` in Java. Each template gets different data.

Now open this address:

```text
http://localhost:4000/<script>alert("Hello")</script>
```

The browser runs the script, because it can't know that it came from the address and not from you. This attack is called **cross-site scripting**, or XSS. A link is enough to send it to somebody else. The script then runs as part of your site, and can do what that person can do there.

### The safe way

Put the text into a template:

```html file=templates/not-found.html
```

```go file=pages.go change
```

Open the address again. Now you see the script as text. The template has replaced `<` with `&lt;`, which browsers show as `<`. That's called **escaping**.

### One rule isn't enough

Look at the last text in the output, `javascript:steal()`. It contains nothing that the Java function replaces. But in a link, it runs when somebody clicks on it.

`html/template` knows where in the page a gap is. In a paragraph, it escapes for HTML. In a link, it also checks the start of the address, and writes `#ZgotmplZ` instead of a dangerous one. If you ever see that word in a page, look for the reason in your data.

Two things turn this protection off:

- **The wrong import.** `text/template` has the same functions, but escapes nothing.
- **The type `template.HTML`.** It says that a text is already safe HTML. Never convert text from users to it.

Thymeleaf escapes with `th:text`, but not with `th:utext`.

### A test that stays

```go file=routes_test.go change
```

`%3C` and `%3E` are `<` and `>` in an address. If somebody turns off escaping later, this test fails.

## Try it

1. Run both programs here. Then change the import in Go to `text/template`, and compare the output.
2. In your project, look at the page source of the attack in the browser, and find `&lt;`.
3. Change the import in `render.go` to `text/template` too, and run `go test ./...`. Then change it back.

Read more: [`html/template`](https://pkg.go.dev/html/template), and [OWASP on cross-site scripting](https://owasp.org/www-community/attacks/xss/).

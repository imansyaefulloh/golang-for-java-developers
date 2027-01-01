---
title: All pages as templates
slug: all-templates
section: templates
summary: Turn every page into a complete HTML document, outside the Go code.
---

## What you build

Until now, your pages were only pieces of HTML, and three of them were still inside Go code. Now each page is a complete document in `templates`, with a title in the browser's tab and links between the pages.

## Build it

### The pages without data

Create these three files:

```html file=templates/home.html
```

```html file=templates/contact.html
```

```html file=templates/questions.html
```

- **`<!doctype html>`** makes browsers follow today's rules. Without it, they imitate the browsers of the 1990s.
- **`lang`** tells screen readers how to pronounce the text.
- **`viewport`** makes the page as wide as a phone's screen. Without it, phones shrink a wide page until it fits.

### The pages with data

The other two get the same frame, and their old lines move into `<body>`:

```html file=templates/gallery.html
```

```html file=templates/not-found.html
```

A gap works in the title as well, and is escaped there too.

All five files now repeat the same first lines. That's a nuisance when one of them changes. Section 7 moves them to one place.

### A name is enough

A page without data is now only the name of its template. So the type `page` changes from a struct to a string:

```go file=pages.go change
```

You can define methods on almost any type of your own, not only on structs. Here a `string` becomes a handler. `string(p)` converts it back, because `page` and `string` are different types.

`routes.go` stays as it is. It uses `home.ServeHTTP`, and doesn't care what `home` is.

### The tests

```go file=routes_test.go change
```

The first new test finds pages that stop halfway. That can happen: when `Execute` finds a mistake, it has already sent the lines above it, with the status `200`. Section 6 solves this.

The second one calls `render` directly, with a template that doesn't exist.

## Try it

1. Open <http://localhost:4000>, and use the links. Look at the titles in the tabs.
2. In `gallery.html`, change `{{range .Photos}}` to `{{range .Pictures}}`, and open gallery 1. The page stops after the number of photos, and the reason is in the log.
3. Run `go test ./...` with this mistake. Which tests find it? Then repair the file.
4. Commit your work. All HTML is now in one folder.

Read more: [`Template.Execute`](https://pkg.go.dev/html/template#Template.Execute).

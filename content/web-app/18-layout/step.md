---
title: A shared layout and navigation
slug: layout
section: better-views
summary: Write the frame of all pages once, and put a navigation into it.
---

## What you build

All pages repeat the same first and last lines. These lines move to one file, the **layout**. Then a navigation for all pages is only one change.

## Build it

### The layout

```html file=templates/layout.html
```

`{{template "content" .}}` inserts another template. The dot at the end passes the data on. Without it, the other template gets nothing.

### The pages

A page now only defines the two parts that the layout asks for:

```html file=templates/home.html
```

```html file=templates/contact.html
```

```html file=templates/questions.html
```

```html file=templates/gallery.html
```

```html file=templates/not-found.html
```

`define` gives a piece a name, and shows nothing by itself.

### Put both together

Every page has a template with the name `content`. In one common set, the last one would win. So each page gets a set of its own, which consists of the layout and the page:

```go file=internal/views/load.go change
```

`ParseFS` names the result after the first file. So `Execute` starts with the layout, and the layout calls the parts of the page.

If a page forgets its title, the layout can't be filled, and visitors get the status `500`. The new test opens every page, so you notice it first:

```go file=internal/handlers/routes_test.go change
```

```go file=internal/views/load_test.go change
```

```go file=internal/views/render_test.go change
```

### In Spring

Thymeleaf calls such pieces fragments. The layout is a fragment with two parameters:

```html spring=layout.html
```

The page replaces itself with the layout, and passes on its title and its element `main`:

```html spring=questions.html
```

In Thymeleaf, the page names its layout. In your app, the Go code brings them together, and the pages know nothing of it.

## Try it

1. Use the navigation, and look at the titles in the browser's tabs.
2. In `contact.html`, delete the line with `title`. Run the tests, and read the message in the output.
3. In the layout, change `{{template "content" .}}` to `{{template "content"}}`, and open a gallery. The page has lost its data.

Read more: [nested templates](https://pkg.go.dev/text/template#hdr-Nested_template_definitions).

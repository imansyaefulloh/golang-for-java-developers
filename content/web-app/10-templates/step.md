---
title: Data in a page
slug: templates
section: templates
summary: Fill a page with data, repeat a part of it, and leave parts out.
---

## What you build

The page of a gallery shows its title and its photos, for now only their names. Its HTML moves out of the Go code into a file of its own.

The programs here build the same page for two galleries. One of them is empty.

## Build it

A **template** is text with gaps. Go's standard library has two packages for them, `text/template` and `html/template`. For pages, always use the second one. The next chapter shows why.

The gaps are between double braces:

- **`{{.Title}}`** inserts a field. The dot is the value that you pass to `Execute`, here a gallery.
- **`{{range .Photos}}`** repeats everything up to its `{{end}}`. Inside, the dot is the current photo.
- **`{{if .Photos}}`** checks for a value. An empty slice, `0`, `""`, `false` and `nil` count as false.
- **`{{len .Photos}}`** calls a function. There are no brackets and no commas between arguments.

A minus sign, as in `{{- end}}`, removes the spaces and line breaks on its side. Browsers don't need that, but the output here is easier to read.

Java's standard library has no templates, so the Java program puts text blocks together.

### The template

In your project, create the folder `templates` with this file:

```html file=templates/gallery.html
```

### The handler

There is no database yet, so two example galleries are in the code. All other numbers now lead to "Page not found".

```go file=galleries.go change
```

`ParseFiles` reads the template, and `Execute` fills it and writes the result to `w`. The first part can fail if the file is missing. The visitor then gets a short message with the status `500`, and the details go to the log.

Fields in a template must start with a capital letter, because the package `template` can't see the others (lesson 14).

The path `templates/gallery.html` starts at the folder in which you run the program. So start the app in the project's folder, as before. Section 7 puts the templates into the program itself.

### The tests

```go file=routes_test.go change
```

### In Spring

In Spring Boot, Thymeleaf usually does this job. The method returns the name of the template, and Spring finds and fills it:

```java spring=GalleryPageController.java region=page
```

```html spring=gallery.html
```

Thymeleaf puts its instructions into attributes. So a browser can also open the file without the app, and shows the words between the tags as examples.

## Try it

1. Run both programs here. In Go, write `{{$.Title}}: {{.}}` in the list. `$` is always the value from `Execute`, also inside `range`.
2. In Go, change `{{.Title}}` to `{{.Titel}}`. The program compiles, and the mistake only shows when it runs.
3. In your project, open <http://localhost:4000/galleries/1>, and then number 2 and 3.
4. Change `gallery.html` and reload the page. The app reads the file for every request.

Read more: [the language of both packages](https://pkg.go.dev/text/template).

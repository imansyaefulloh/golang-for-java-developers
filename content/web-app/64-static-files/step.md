---
title: Static files and small styles
slug: static-files
section: production
summary: Replace the script for styles with a small file, and forbid all scripts.
---

## What you build

Until now, every browser has loaded a large script that creates the styles. Now you create them once. The result is a file of about 8 kB, and the pages need no script any more.

## Build it

### The program of Tailwind

Tailwind also exists as a single program, without Node. Download it into the folder of the project. This is the one for Linux on a usual PC:

```bash
curl -L -o tailwindcss https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.5/tailwindcss-linux-x64
```

```bash
chmod +x tailwindcss
```

For a Mac, the name ends with `macos-arm64` or `macos-x64`, and for Windows with `windows-x64.exe`. All files are on the [page of the release](https://github.com/tailwindlabs/tailwindcss/releases/tag/v4.3.5).

The rules from `layout.html` move into a file:

```css file=styles/app.css
```

`@source` tells the program where to look for classes. It writes only those that it finds.

```gitignore file=.gitignore change
```

Git doesn't keep the program, and also not the finished styles, because everybody can create them again.

### Files inside the program

```go file=static/static.go
```

```html file=static/files/icon.svg
```

`//go:embed files` takes the whole folder. So the app also compiles without `app.css`, but it warns you:

```go file=main.go change
```

Each file has a **version**, made from its content. The address contains it, for example `/static/app.css?v=9dd7691242aa`. If the content changes, the address changes too, and so browsers may keep a file for a whole year.

```go file=internal/views/load.go change
```

```html file=templates/layout.html change
```

`Funcs` makes the function `static` known to all templates. This must happen before they are parsed.

### Send them

```go file=internal/handlers/static.go
```

A map from names to files can't show a folder, and no `../` gets out of it. `http.FileServer` would also list the content of folders.

```go file=internal/handlers/routes.go change
```

The static files don't go through `loadUser` any more. Otherwise, each of them would ask the database who is signed in.

### No scripts, not even foreign ones

`onlyOwnFiles` sends a **Content Security Policy**. It says that the browser may load styles and images from your own app, and nothing else. If somebody ever finds a way to put a script into a page, the browser refuses to run it. That's a second lock behind the escaping of the templates.

### The tests

```go file=internal/handlers/static_test.go
```

## Try it

1. Create the styles, and let the program watch your templates:

   ```bash
   ./tailwindcss --watch -i styles/app.css -o static/files/app.css
   ```

2. In a second terminal, start `air`. It must now also watch the other kinds of files:

   ```bash
   go run github.com/air-verse/air@v1.69.0 --build.include_ext "go,html,css,svg,sql"
   ```

3. Add the class `text-fuchsia-700` to the heading in `home.html`, and reload the page. Look at the address of the styles in its source.
4. Write `<script>alert(1)</script>` into `home.html`. The console of the browser says why nothing happens.

Read more: [Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP).

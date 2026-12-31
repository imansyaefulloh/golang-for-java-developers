---
title: Tailwind, and questions from a list
slug: tailwind
section: better-views
summary: Give the pages a design, and build one from a list.
---

## What you build

The pages get a simple design. And the questions come from a list in Go, so a new one is a single line.

## Build it

### Styles as classes

**Tailwind CSS** has many small classes, and each does one thing: `p-4` adds space inside, `font-bold` makes text bold. You combine them in the HTML, and rarely write CSS of your own.

For now, a script in the browser turns these classes into CSS. It needs no installation, but it's meant for development only: it's large, and every browser has to do the work again. Before Pigura goes to a server, section 23 creates a small file instead.

```html file=templates/layout.html change
```

- **`integrity`** has a checksum of the script. If the file on that server ever changes, the browser refuses to run it.
- **`@layer base`** sets the look of plain elements. Tailwind removes the browser's own styles, so headings look like ordinary text until you do that.
- **`max-w-3xl`** limits the width, because long lines are hard to read. `mx-auto` centers the page.
- **`flex-wrap`** lets the navigation continue in a second line on a phone.

You don't have to learn the classes by heart. The documentation has a search.

### Questions from a list

```go file=internal/models/questions.go
```

Within the slice, you can leave out the name of the type before each pair of braces.

```html file=templates/questions.html
```

Inside `range`, the dot is one question. `details` opens and closes without any JavaScript, and also works with the keyboard.

The page now needs data, so a function takes the place of the constant:

```go file=internal/handlers/pages.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/routes_test.go change
```

The tests contain no classes. So you can change the design as often as you like, and they still pass.

## Try it

1. Open all pages, and make the window as narrow as a phone.
2. Add a question of your own to the list.
3. Change `teal` to another color, for example `rose`, and `700` to `500`. Is the text still easy to read?
4. Put a tag such as `<b>` into an answer. It appears as text, because the template escapes it (chapter 11).

Read more: [Tailwind CSS](https://tailwindcss.com/docs/styling-with-utility-classes), and [its script for the browser](https://tailwindcss.com/docs/installation/play-cdn).

---
title: Check what a file really is, and delete it
slug: check-and-delete
section: photos
summary: Look at the content, not at the name.
---

## What you build

The app looks into each file before it saves it. And owners can delete single photos.

## Build it

### The first bytes

The name of a file is only a claim, and so is the `Content-Type` that the browser sends. But most formats begin with fixed bytes. A PNG file begins with `\x89PNG`, and a GIF with `GIF89a` or `GIF87a`.

```go file=internal/photos/photos.go change
```

- **`http.DetectContentType`** compares the first 512 bytes with a list of known formats.
- **`io.MultiReader`** puts the bytes back in front of the rest. Otherwise, each photo would lose its beginning.
- **The ending** now comes from the content. A PNG file called `boat.jpg` is saved as `.png`.
- **SVG** isn't in the list on purpose. It's a drawing, but it can contain scripts.

This doesn't prove that the photo is intact. A file can begin like a photo and continue with something else. But the app only ever sends it as an image, with `nosniff`, so no browser runs it as a page.

```go file=internal/handlers/upload.go change
```

### Delete photos

```go file=internal/handlers/photos.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/notice.go change
```

```html file=templates/edit-gallery.html change
```

Each photo has a small form. Without `aria-label`, a screen reader would read "Delete, Delete, Delete".

### Delete the folder with the gallery

```go file=internal/handlers/galleries.go change
```

A transaction covers the database, but not the files. So the order matters: first the row, and then the folder. If the second step fails, some files are left that nobody can see. The other way around, a gallery could be left without its photos.

### The tests

```go file=internal/photos/photos_test.go change
```

```go file=internal/handlers/upload_test.go change
```

```go file=internal/handlers/photos_test.go change
```

```go file=internal/handlers/galleries_test.go change
```

### What is still missing

- Photos from a phone often contain the **place** where they were taken. Pigura sends them as they are. A public service should remove such data.
- Nobody limits how many photos a user has.
- Pages load the photos in full size. Small versions would be faster.
- A public service also needs a way to report photos, and people who look at the reports.

## Try it

1. Upload the text file `cat.jpg` from the last chapter again.
2. Rename a PNG file to `.jpg`, upload it, and look at its new name in `uploads`.
3. Delete a photo, and then the whole gallery. Look at the folder each time.

This is the end of the fifth stage. Pigura does what it was made for: people upload photos, and decide who may see them. Next, it gets ready for a real server.

Read more: [`http.DetectContentType`](https://pkg.go.dev/net/http#DetectContentType), and [OWASP about uploads](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html).

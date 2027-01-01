---
title: Show the files of a gallery
slug: show-photos
section: photos
summary: Read a folder, and send the photos to the browser.
---

## What you build

A gallery shows the photos in its folder. There is no upload yet, so you copy the first photos by hand.

## Build it

### Files, not rows

Photos are large, and the database never searches in them. So they stay outside of it, as files:

```text
uploads/
  1/          the photos of gallery 1
    boat.jpg
    harbor.png
  2/
```

The number of the gallery connects the folder with the row.

```go file=internal/photos/photos.go
```

- **`Store`** needs only a folder. A test gives it a temporary one, so there is no interface and no fake.
- **`List`** skips everything that isn't a photo. A missing folder isn't an error: this gallery has no photos yet.
- **`possible`** refuses names that no file can have. Otherwise, the system would report another error than "not found", and the visitor would get a `500` for a wrong address.
- **`Path`** prepares a name for an address, for example `boat%20%281%29.jpg` for `boat (1).jpg`.

### Send a photo

```go file=internal/handlers/photos.go
```

- **The rule for galleries** also holds for each photo. Otherwise, the address of a private photo would work for everybody who gets it.
- **`http.ServeContent`** sends the file, and also answers questions such as "has it changed since yesterday?" with `304 Not Modified`, without the file.
- **`nosniff`** tells the browser to believe the `Content-Type`, and not to guess.
- **`no-cache`** has a misleading name. The browser may keep a copy, but must ask before it uses it. So a photo disappears when its gallery becomes private. Private photos keep the `no-store` of their group.

`photoName` deals with a special case. If an address contains unusual escapes such as `%28`, chi gives you the parameter as it was sent.

```go file=internal/handlers/galleries.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

```go file=main.go change
```

### The page

```html file=templates/gallery.html change
```

`$` is the data of the whole page. Inside `range`, the dot is one photo.

`loading="lazy"` loads a photo only when it's near the visible part. The text in `alt` is for people who can't see the photo. "Photo 1" isn't a good description, but the app doesn't ask for a better one.

### Keep photos out of Git

```gitignore file=.gitignore change
```

```properties file=.env.example change
```

### The tests

```go file=internal/photos/photos_test.go
```

```go file=internal/handlers/photos_test.go
```

```go file=internal/handlers/routes_test.go change
```

## Try it

1. Create a gallery, and look at its number in the address. Create the folder, here for number 1, and copy some photos of your own into it:

   ```bash
   mkdir -p uploads/1
   ```

2. Open the page of the gallery. Then open a photo, and look at its headers in the developer tools of the browser.
3. Copy the address of a photo of a private gallery, and open it in another browser.

This version has a hole. The next chapter shows it, so don't put it on a server.

Read more: [`http.ServeContent`](https://pkg.go.dev/net/http#ServeContent).

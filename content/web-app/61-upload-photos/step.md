---
title: Upload photos
slug: upload-photos
section: photos
summary: Receive several files, with limits, all or nothing.
---

## What you build

The page for editing gets a form for photos. You can choose several at once. If one of them is wrong, none is saved.

## Build it

### Save a file

```go file=internal/photos/photos.go change
```

- **The new name** contains the time and a random part. The app chooses it, so two photos called `boat.jpg` don't meet, and no strange name reaches the disk.
- **`io.LimitReader`** stops after `MaxSize` and one more byte. If that byte arrives, the photo is too big.
- **`.part`** marks a file that isn't complete. `Rename` gives it the final name in one step, so the gallery never shows half a photo.

### A form with files

A form with files needs `enctype="multipart/form-data"`. The browser then sends each file as a part of its own:

```html file=templates/edit-gallery.html change
```

`accept` helps to choose the right files. It protects nothing.

### Receive it

```go file=internal/handlers/upload.go
```

- **`MaxBytesReader`** limits the whole request. Without a limit, one visitor could fill your disk.
- **`MultipartReader`** gives you one part after the other, straight from the network. `ParseMultipartForm` would first store everything, in memory or in temporary files.
- **All or nothing** is easier to understand than "3 of 7 photos were saved". So after a problem, the photos of this form are deleted again.
- **`io.Copy(io.Discard, …)`** reads the rest and forgets it. Many browsers show the answer only when they have sent everything. Otherwise, they may report a broken connection.
- **The name of the file** appears only in the message. The template escapes it.

```go file=internal/handlers/galleries.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/notice.go change
```

### With Spring

Spring reads the whole request before your method runs, and gives you a list:

```java spring=UploadController.java region=upload
```

The limits are settings, such as `spring.servlet.multipart.max-file-size`. By default, a file may have 1 MB. The name from the browser is in `getOriginalFilename()`, and the warning is the same: don't use it for a path.

### The tests

```go file=internal/handlers/upload_test.go
```

```go file=internal/photos/photos_test.go change
```

## Try it

1. Upload two photos at once, and look into the folder `uploads`.
2. Choose a photo and a text file together. No photo is saved.
3. Give a text file the name `cat.jpg`, and upload it. The app accepts it. That's the topic of the next chapter.

Read more: [`Request.MultipartReader`](https://pkg.go.dev/net/http#Request.MultipartReader).

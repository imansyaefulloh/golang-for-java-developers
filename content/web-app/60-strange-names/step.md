---
title: File names from strangers
slug: strange-names
section: photos
summary: Stop names that lead out of their folder.
---

## What you build

You use a published gallery to read a private photo. Then you make that impossible.

## Build it

### The attack

Put a photo into the folder of a private gallery, here number 2, and publish gallery 1. Then ask for this photo without an account:

```bash
curl -s -o stolen.png -w "%{http_code}" "http://localhost:4000/galleries/1/photos/..%2F2%2Fsecret.png"
```

The answer is `200`, and `stolen.png` is the private photo. `%2F` is a slash, so the name is `../2/secret.png`. The app checks gallery 1, which is public, and then opens `uploads/1/../2/secret.png`. This is called **path traversal**.

### Three names

The programs here try three names, in a careless and in a safe way:

- **`cat.txt`** is harmless.
- **`../diary.txt`** leaves the folder.
- **`link.txt`** looks harmless, but is a link to a file outside. Checking the name isn't enough here.

In Java, `toRealPath` follows all links and dots, and the program compares the result with the folder. `startsWith` alone only compares the beginning, so it lets both strange names pass. With `normalize`, it stops the dots, but not the link. And between the check and the reading, somebody could still exchange the file.

Go has a type for this, `os.Root`. It opens a folder, and all its methods stay inside. The operating system helps to check each step while the file is opened, so there is no gap.

### In Pigura

```go file=internal/photos/photos.go change
```

There are two locks. The first one refuses everything that is a path and not a name. The second one, `os.OpenRoot`, also stops links. It opens the folder of **one** gallery, so not even the neighbor is reachable.

### The tests

```go file=internal/photos/photos_test.go change
```

```go file=internal/handlers/photos_test.go change
```

## Try it

1. Repeat the attack. The answer is `404`.
2. On Linux or macOS, put a link into the public folder, and open it in the browser:

   ```bash
   ln -s ../2/secret.png uploads/1/link.png
   ```

   This time, the answer is `500`, and the log says `path escapes from parent`. That's right: no visitor can create a link, so something is wrong on your server.
3. In the Java program, delete `.toRealPath()` in the first line of `readSafe`. Which names get through now?

Read more: [traversal-resistant file APIs in Go](https://go.dev/blog/osroot).

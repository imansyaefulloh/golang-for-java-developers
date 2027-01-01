---
title: Download safely from an address
slug: safe-downloads
section: web-photos
summary: Let users import a photo, without opening your own network to them.
---

## What you build

Users type the address of a photo, and Pigura downloads it into their gallery.

## Build it

### Why this is dangerous

`http.Get(address)` would be enough, if all users were nice. But now **your server** sends the request, and it stands in places where strangers can't go:

- `http://localhost:4000` and `http://db:5432` are inside of your own system.
- `http://192.168.1.1` is perhaps a router.
- `http://169.254.169.254` gives the secrets of the server away at many cloud providers.

This attack is called **server-side request forgery**, SSRF.

### Checking the address isn't enough

You could refuse all addresses with `localhost` or `127.`. But there are many ways around that:

- A domain of the attacker can point to `127.0.0.1`.
- It can point somewhere else a second later, between your check and the download.
- A harmless address can redirect to a forbidden one.
- Some systems also accept `http://2130706433`, which is `127.0.0.1` as one number.

So don't check the text. Check the number to which the connection really goes, at the last moment:

```go file=internal/download/download.go
```

**`Control`** runs after the name has become a number, and right before the connection, for every single one. So it also sees redirects. And nothing can change in between.

The timeouts and the limit for redirects protect you from servers that answer slowly or never. `Proxy` isn't set. With a proxy, the connection would go there, and the check would see the wrong number.

### What is public

```go file=internal/download/public.go
```

Only the ports of web servers are allowed. Otherwise, somebody could use your server to look for open doors at others.

### Import a photo

```go file=internal/handlers/import.go
```

`Photos.Save` already limits the size, and looks at the content. So a page or a script never becomes a photo.

The visitor reads only "We can't load it", and the log knows why. "Connection refused" and "not allowed" would tell an attacker what exists in your network.

```go file=internal/handlers/galleries.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

```go file=main.go change
```

```html file=templates/edit-gallery.html change
```

### The tests

```go file=internal/download/download_test.go
```

```go file=internal/handlers/import_test.go
```

`TestOpenNeverReachesOurNetwork` starts a real server on your computer, and tries seven ways to it.

## Try it

1. Search the web for a photo that you may use, and copy its address. It must lead to the file, and not to a page with it.
2. Try `http://localhost:4000/health` and `http://169.254.169.254/`. Then read the log.
3. Some domains point to the number in their name. Try `http://127.0.0.1.nip.io/`.

Read more: [OWASP about SSRF](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html).

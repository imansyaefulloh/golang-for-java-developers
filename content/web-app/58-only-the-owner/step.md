---
title: Only the owner may, and deleting
slug: only-the-owner
section: galleries
summary: Attack your own app, and close the hole.
---

## What you build

First, you rename the gallery of somebody else. Then you make that impossible, and add a way to delete galleries.

## Build it

### The attack

Sign up as `budi@mail.example` in the browser. Then sign in as Budi with `curl`, and rename a gallery of Dewi. Use the number of a gallery that isn't Budi's:

```bash
curl -c budi -d "email=budi@mail.example&password=correct horse" http://localhost:4000/sign-in
```

```bash
curl -i -b budi -d "title=Budi was here" http://localhost:4000/galleries/2
```

It works, even if the gallery is private. The page has no link to it, but nobody needs one. This mistake is so common that it leads the OWASP list of the biggest risks: **broken access control**.

### The owner's guard

```go file=internal/handlers/galleries.go change
```

`forOwner` finds the gallery, compares the owner, and only then calls the handler. Look at the handlers: they **receive** the gallery as a parameter, and don't search for it any more. If you forget the guard in `routes.go`, the code doesn't compile. The compiler reminds you.

```go file=internal/handlers/routes.go change
```

### Delete

```go file=internal/models/galleries.go change
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/notice.go change
```

```html file=templates/delete-gallery.html
```

```html file=templates/edit-gallery.html change
```

Deleting can't be undone, so a page asks first. Opening that page changes nothing. Only its form does, with `POST`.

### With Spring

Spring Security asks before a method runs. The rule is a text in an annotation, and calls a bean:

```java spring=GalleryService.java region=service
```

```java spring=GalleryRules.java region=rules
```

Both ways keep the check out of the method itself. But if you forget `@PreAuthorize`, everything compiles, and everybody may delete. The annotation also does nothing without `@EnableMethodSecurity` in the configuration, or if a method of the same class calls it. So test such rules.

### The tests

```go file=internal/handlers/galleries_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/galleries_test.go change
```

`TestOnlyTheOwnerChangesAGallery` is your attack, for every route.

## Try it

1. Repeat the attack. Now the answer is `404 Not Found`, as if the gallery didn't exist.
2. In `routes.go`, replace `a.forOwner(a.deleteGallery)` with `handle(a.deleteGallery)`. What does the compiler say?
3. Delete one of your own galleries.

Read more: [OWASP about broken access control](https://owasp.org/Top10/2021/A01_2021-Broken_Access_Control/).

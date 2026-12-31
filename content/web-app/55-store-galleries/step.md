---
title: Store galleries
slug: store-galleries
section: galleries
summary: Give galleries a table, and show a page from the database.
---

## What you build

Until now, the galleries were two examples in the code. Now they get a table, and the page of a gallery reads it.

## Build it

### The table

```sql file=migrations/00005_galleries.sql
```

- **`user_id`** says who owns the gallery. You know `REFERENCES` and the index from section 15.
- **`published`** is `false` at the beginning. A new gallery is private, until its owner decides otherwise. If somebody forgets to choose, nothing gets out.
- **The photos** get no table. They will be files, one folder per gallery.

### The store

```go file=internal/models/galleries.go change
```

The old examples and `FindGallery` are gone. `pgx.RowToStructByName` fills the struct by the names of the columns, so `UserID` gets `user_id`.

The first comment of the package `models` moves to another file, because each package needs it only once:

```go file=internal/models/questions.go change
```

### "Not found" in one place

```go file=internal/handlers/errors.go change
```

Many handlers will look for a gallery. If there is none, they return `models.ErrNotFound`, and `handle` makes the page "not found" of it.

```go file=internal/handlers/galleries.go change
```

The page shows only published galleries for now. Chapter 57 lets the owner see the others.

### Put it together

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/routes.go change
```

```go file=main.go change
```

```html file=templates/gallery.html change
```

The links to the example go, because nobody knows which galleries your database has:

```html file=templates/home.html change
```

```html file=templates/layout.html change
```

### The tests

```go file=internal/models/galleries_test.go
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/errors_test.go change
```

```go file=internal/handlers/database_test.go change
```

`newUser` writes directly into the table. Hashing a password takes a while, and these tests don't need one.

## Try it

1. Start the app. It creates the table. Then add a gallery by hand. You need an account for it:

   ```bash
   docker compose exec db psql -U pigura -c "INSERT INTO galleries (user_id, title, published) SELECT id, 'A day at the sea', true FROM users LIMIT 1 RETURNING id"
   ```

2. Open <http://localhost:4000/galleries/1>, with the number from the answer.
3. Hide it again, and reload the page:

   ```bash
   docker compose exec db psql -U pigura -c 'UPDATE galleries SET published = false'
   ```

Read more: [`pgx.RowToStructByName`](https://pkg.go.dev/github.com/jackc/pgx/v5#RowToStructByName).

---
title: Joins
slug: joins
section: more-sql
summary: Read rows of several tables with one query.
---

## What you build

You combine tables in one query. Then Pigura uses the same idea to find the user of a session.

## Build it

### Rows that belong together

Open `psql` again, and choose the schema with `SET search_path TO practice;`. This query shows each gallery with the address of its owner:

```sql
SELECT galleries.title, users.email
FROM galleries JOIN users ON users.id = galleries.user_id
ORDER BY galleries.id;
```

`JOIN` pairs the rows of two tables, and `ON` says which pairs you want. Without that condition, every gallery would meet every user.

### Rows without a partner

Citra has no gallery, so a list of users with `JOIN` leaves this user out. **`LEFT JOIN`** keeps every row of the table on the left:

```sql
SELECT users.email, count(galleries.id) AS galleries
FROM users LEFT JOIN galleries ON galleries.user_id = users.id
GROUP BY users.id
ORDER BY users.id;
```

`GROUP BY` makes one row of all rows with the same user, and `count` counts them. `count(galleries.id)` doesn't count empty values, so Citra gets 0.

### One query instead of many

It's tempting to do this in Go: read 50 galleries, and then ask for the user of each one in a loop. That's 51 queries, and each one travels to the database and back. The problem is called **N+1 queries**.

With JPA, it happens easily, because `gallery.getOwner()` looks like a harmless call. `JOIN FETCH` reads both at once:

```java spring=GalleryRepository.java region=join
```

In Go, you write every query yourself, so you see the loop. But nobody stops you from writing it.

### In Pigura

```go file=internal/models/sessions.go change
```

Two tables can have columns with the same name. The name of the table in front of each column makes clear which one you mean.

The function promises the same as before, so the tests stay as they are.

## Try it

1. Show who likes which gallery. You need two joins:

   ```sql
   SELECT galleries.title, users.email AS liked_by
   FROM favorites
   JOIN galleries ON galleries.id = favorites.gallery_id
   JOIN users ON users.id = favorites.user_id
   ORDER BY galleries.id, users.id;
   ```

2. Leave out the condition with `SELECT * FROM galleries, users;`. You get 9 rows, because 3 galleries meet 3 users.
3. Replace `count(galleries.id)` with `count(*)`. Why does Citra now have one gallery?

Read more: [joins between tables](https://www.postgresql.org/docs/18/tutorial-join.html).

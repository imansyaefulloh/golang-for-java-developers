---
title: Relations between tables
slug: relations
section: more-sql
summary: Connect rows with other rows, and let the database protect the connection.
---

## What you build

A gallery belongs to a user, and many users can like many galleries. You build both relations in a small world to practice in, apart from the tables of Pigura.

## Build it

### A place to practice

```sql file=practice/galleries.sql
```

A **schema** is a folder for tables. This one is called `practice`, so its table `users` doesn't touch the real one. `SET search_path` chooses the folder for the commands that follow.

```bash
docker compose exec -T db psql -U pigura < practice/galleries.sql
```

### One to many

One user has many galleries, and each gallery has one user. The many side keeps the connection: `galleries.user_id` contains the `id` of a user.

**`REFERENCES users`** makes it a **foreign key**. The database refuses a gallery whose user doesn't exist.

**`ON DELETE CASCADE`** says what happens when a user is deleted: their galleries go too. Without it, PostgreSQL refuses to delete a user who still has galleries. The sessions of chapter 38 already use both.

### Many to many

One user likes many galleries, and one gallery has many fans. No column can hold that, so the connection gets a table of its own, `favorites`. Each row says "this user likes this gallery".

Its primary key has two columns. Together, they can exist only once, so nobody can like the same gallery twice.

### With Spring

JPA hides the number, and shows an object:

```java spring=GalleryEntity.java region=relation
```

In Go, your struct would contain `UserID int64`, as in the table. If you need the user, you ask for it. The next chapter shows how to do that well.

## Try it

Open `psql` with `docker compose exec db psql -U pigura`, and choose the schema:

```sql
SET search_path TO practice;
```

1. Break the rules. Both commands fail. Which rule does each message name?

   ```sql
   INSERT INTO galleries (user_id, title) VALUES (99, 'Nobody');
   INSERT INTO favorites (user_id, gallery_id) VALUES (2, 1);
   ```

2. Delete a user, and look at what is left. Dewi's two galleries disappear with their favorites. `ROLLBACK` takes it back:

   ```sql
   BEGIN;
   DELETE FROM users WHERE id = 1;
   SELECT * FROM galleries;
   SELECT * FROM favorites;
   ROLLBACK;
   ```

Read more: [foreign keys](https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-FK).

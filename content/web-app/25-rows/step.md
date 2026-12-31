---
title: Read and change rows
slug: rows
section: postgresql
summary: Use the four commands that nearly every web app needs.
---

## What you build

You add, find, change and delete users by hand. Later, the app sends the same commands. This chapter changes no files.

## Build it

Open `psql` as before. Everything happens there.

### Add

```sql
INSERT INTO users (email) VALUES ('budi@mail.example') RETURNING id, created_at;
```

`RETURNING` answers with values of the new row, also with those that the database has chosen. Without it, you would need a second command to learn the `id`.

The number may be higher than you expect. The rows that were refused in the last chapter have used up numbers too. An `id` is only a name, and gaps are normal.

### Find

```sql
SELECT id, email FROM users;
SELECT id, email FROM users WHERE email = 'budi@mail.example';
SELECT email FROM users WHERE created_at > now() - interval '1 hour';
SELECT id, email FROM users ORDER BY id DESC LIMIT 1;
```

- **`WHERE`** chooses the rows.
- **`ORDER BY`** sorts them. Without it, the order isn't defined, and can change at any time.
- **`LIMIT`** stops after so many rows.

`SELECT *` returns all columns. That's handy in `psql`. In a program, name the columns that you need, so that a new column doesn't surprise it.

### Change

```sql
UPDATE users SET email = 'budi@new.example' WHERE email = 'budi@mail.example';
```

PostgreSQL answers `UPDATE 1`. That's the number of changed rows. If it's `0`, no row fits.

### Delete, with a way back

`DELETE` without `WHERE` deletes all rows, and doesn't ask. A **transaction** gives you a way back:

```sql
BEGIN;
DELETE FROM users;
SELECT count(*) FROM users;
ROLLBACK;
SELECT count(*) FROM users;
```

After `BEGIN`, nobody else sees your changes. `ROLLBACK` throws them away, and `COMMIT` keeps them. A transaction also joins several commands, so that either all of them happen or none.

## Try it

1. Add two more users, and list all of them by email address.
2. Set every address to the same value, with an `UPDATE` without `WHERE`. Which rule saves you?
3. Open a second `psql` in another terminal. Start a transaction in the first one, add a user, and count the users in both.
4. Delete one user, and look at the answer.

Read more: [the PostgreSQL tutorial](https://www.postgresql.org/docs/18/tutorial-sql.html).

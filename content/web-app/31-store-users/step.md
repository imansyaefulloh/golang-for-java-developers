---
title: A place for users
slug: store-users
section: users
summary: Store each user with the hash of the password.
---

## What you build

Until now, Pigura has thrown the password away. Now it stores its hash.

## Build it

### A new column

```sql file=internal/models/schema.sql change
```

`NOT NULL` makes sure that no user is without a password.

The table already exists on your computer, so `CREATE TABLE IF NOT EXISTS` doesn't change it. If you start the app now and sign up, the log says:

```text
create a user: ERROR: column "password_hash" of relation "users" does not exist (SQLSTATE 42703)
```

There are only invented users in it, so delete the database together with its data, and start with an empty one:

```bash
docker compose down --volumes
```

```bash
docker compose up -d --wait
```

With real users, you could never do that. Section 16 shows how to change a table and keep its data.

### Create a user

```go file=internal/models/users.go change
```

- **The hash is made here,** and not in the handler. So nobody can store a user without it.
- **`RETURNING`** gives you the number and the time that the database has chosen.
- **`User` has no field for the hash.** What isn't there can't end up in a page or in the log by mistake.

The handler passes the password on:

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/signup.go change
```

### The tests

```go file=internal/models/users_test.go change
```

The last test looks into the table itself, because this mistake would otherwise go unnoticed.

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/signup_test.go change
```

## Try it

1. Sign up, and look at the table:

   ```bash
   docker compose exec db psql -U pigura -c 'SELECT email, password_hash FROM users'
   ```

2. Copy the hash, and check your password with the tool from the last chapter.
3. Look at the time in the log. Signing up is now much slower than other pages. That's bcrypt, and it's what you want.

Read more: [`RETURNING`](https://www.postgresql.org/docs/18/dml-returning.html).

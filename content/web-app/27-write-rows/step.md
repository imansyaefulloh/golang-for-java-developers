---
title: Write rows, and stop SQL injection
slug: write-rows
section: postgresql-from-go
summary: Store users in the database, and attack your own code.
---

## What you build

Users survive a restart. And you see why SQL and data must never be mixed.

## Build it

### Store a user

```go file=internal/models/users.go
```

- **`Exec`** runs a command that returns no rows.
- **`$1`** is a gap for the first value after the command. JDBC uses `?` for that.
- **`QueryRow` and `Scan`** read a single row. `Scan` needs pointers, so that it can fill your variables (lesson 10).

Every method gets a context. If the visitor closes the page, the context of the request ends, and `pgx` stops the query.

The mutex is gone. The database takes care of many users at the same time.

### The handlers

Both methods can now fail, and both need the context of the request:

```go file=internal/handlers/app.go
```

```go file=internal/handlers/signup.go change
```

```go file=internal/handlers/pages.go change
```

`strings.ToLower` is new in `signUp`, because the table refuses capital letters. In `main`, the store gets the database:

```go file=main.go change
```

### Attack it

What if you put the value into the command yourself? Change `Add` for a moment:

```go
_, err := u.DB.Exec(ctx, "INSERT INTO users (email) VALUES ('"+email+"')")
```

Now sign up as `o'brien@mail.example`, which is a valid address. The answer is `500`, and the log says:

```text
add a user: ERROR: syntax error at or near "brien" (SQLSTATE 42601)
```

The apostrophe has ended the text, and PostgreSQL reads the rest as SQL. Somebody can use that on purpose. With the value `x'); delete from users; --`, the command becomes this:

```sql
INSERT INTO users (email) VALUES ('x'); delete from users; --')
```

All users are gone. This is **SQL injection**.

With `$1`, the command and the value travel to the database separately. PostgreSQL has already read the command when it sees the value, so the value can't become SQL. There is nothing to escape, and nothing to forget. Change `Add` back.

Checking the form isn't enough. It stops this attack, but not the address with the apostrophe, and the next field may allow more.

### The tests

```go file=internal/models/users_test.go
```

The handlers still have tests without a database. Their store is a fake:

```go file=internal/handlers/stores_test.go
```

```go file=internal/handlers/signup_test.go change
```

```go file=internal/handlers/routes_test.go change
```

## Try it

1. Sign up, restart the app, and look at the home page. The number is still there.
2. Run the tests of `models` with the unsafe `Add`, and with `TEST_DATABASE_URL` as in chapter 26. How many users are left?
3. Sign up twice with the same address. You get "Something went wrong.", and the log names the rule. A better message follows in section 20.

Read more: [OWASP on SQL injection](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html).

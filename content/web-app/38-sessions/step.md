---
title: Sessions in the database
slug: sessions
section: sessions
summary: Remember who is signed in, and close the hole from chapter 34.
---

## What you build

The cookie no longer says who you are. It contains a token, and the database knows whose it is. You stay signed in for 30 days, also when the app restarts.

## Build it

### A second table

```sql file=internal/models/schema.sql change
```

- **`REFERENCES users`** allows only numbers of users who exist.
- **`ON DELETE CASCADE`** deletes the sessions together with their user.
- **`token_hash`** is the primary key, so the database finds it quickly.

This time, you don't have to delete the database. The table is new, so `IF NOT EXISTS` creates it at the next start.

### Create and find sessions

```go file=internal/models/sessions.go
```

- **`Create`** returns the token once. After that, only the browser has it.
- **`User`** checks the time in the database, too. A browser deletes an old cookie by itself, but a thief wouldn't.
- **Old sessions** are deleted whenever somebody signs in. That's enough for a small app, and needs no extra program.

`User` contains a `SELECT` inside another one. The inner one finds the number of the user, and the outer one the rest. Section 15 shows a second way to write that.

### Use them in the handlers

```go file=internal/handlers/session.go
```

`currentUser` returns `nil` if nobody is signed in. That isn't an error, so the error is `nil` too. Who calls it must check both.

```go file=internal/handlers/cookies.go change
```

`MaxAge` tells the browser how long to keep the cookie. Without it, the cookie disappears when the browser closes.

```go file=internal/handlers/signin.go change
```

Each time somebody signs in, there is a new token. If the old one stayed, somebody could give a victim a token that they know, and wait.

```go file=internal/handlers/pages.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

```html file=templates/home.html change
```

```go file=main.go change
```

### In Spring

`HttpSession` keeps the sessions in the memory of the server. They are lost when it restarts, and a second server doesn't know them. With Spring Session, they go to a database without a change in your code. The dependency `spring-boot-starter-session-jdbc` and a table are enough.

### The tests

```go file=internal/models/sessions_test.go
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/signin_test.go change
```

```go file=internal/handlers/cookies_test.go change
```

```go file=internal/handlers/database_test.go change
```

## Try it

1. Sign in, restart the app, and reload the page.
2. Try the attack from chapter 34 again:

   ```bash
   curl -b user=budi@mail.example http://localhost:4000/
   ```

3. Sign in, and delete all sessions while the page is open. Then reload it:

   ```bash
   docker compose exec db psql -U pigura -c 'DELETE FROM sessions'
   ```

Read more: [OWASP on sessions](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html).

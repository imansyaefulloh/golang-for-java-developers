---
title: Choose a new password
slug: new-password
section: forgotten-passwords
summary: Use up the token, and end all old sessions.
---

## What you build

The link in the email opens a page for a new password. It works once, for one hour. Afterwards, everybody who was signed in to this account is signed out.

## Build it

### All or nothing

```go file=internal/models/resets.go change
```

Three things must happen together, so they are in one transaction:

- **`DELETE … RETURNING`** uses up the token, and says whose it was. If two requests come with the same token, only one of them gets the row.
- **`UPDATE`** stores the hash of the new password.
- **The last `DELETE`** ends all sessions. Perhaps somebody chooses a new password because a stranger is in the account.

`pgx.BeginFunc` commits if the function returns `nil`, and rolls back if it returns an error. In Spring, `@Transactional` does that around a method. By default, it doesn't roll back for checked exceptions.

bcrypt takes a while, so the hash is ready before the transaction begins.

### One rule for passwords

Signing up and this page need the same rule. It moves into a function of its own:

```go file=internal/models/signup.go change
```

### The page

```go file=internal/handlers/reset.go change
```

```html file=templates/new-password.html
```

- **The hidden field** carries the token from the link to the form.
- **`GET` changes nothing.** Some mail programs open every link to check it. If that used up the token, the link would never work.
- **`Referrer-Policy: no-referrer`** keeps the address of the page, and so the token, away from other sites. This page loads a script from one.
- **The log** contains only the path. The part after `?` isn't in it, and we decided that in chapter 14.
- **After the change**, the user signs in with the new password. That also shows that it works.

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/routes.go change
```

These routes aren't in the group for strangers. Somebody may be signed in on this computer, and still have forgotten the password.

### The tests

```go file=internal/models/resets_test.go change
```

```go file=internal/handlers/reset_test.go change
```

```go file=internal/handlers/stores_test.go change
```

The test renames the table `sessions`, so that the last step fails. Then the old password must still work, and so must the token.

## Try it

1. Forget your password, and choose a new one. Then open the link from the email again.
2. Sign in with a second browser first, and reload the page there after the change.
3. Look at the table before and after you use the link. It never contains the token itself:

   ```bash
   docker compose exec db psql -U pigura -c 'SELECT * FROM password_resets'
   ```

One thing is still missing: nothing limits how often somebody can try to guess a password. bcrypt makes it slow, but a real site also counts the attempts.

Read more: [`pgx.BeginFunc`](https://pkg.go.dev/github.com/jackc/pgx/v5#BeginFunc).

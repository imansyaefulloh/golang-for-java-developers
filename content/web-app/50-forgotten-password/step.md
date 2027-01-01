---
title: Ask for a reset by email
slug: forgotten-password
section: forgotten-passwords
summary: Send a secret link to the owner of an email address.
---

## What you build

Who has forgotten the password enters an email address, and gets a link. The page never tells whether the address has an account. The next chapter builds the page behind the link.

## Build it

### The idea

The app can't send the old password, because it only knows the hash. And that's good. It sends a random token instead. Who can read the emails of this address may choose a new password.

So the token is as valuable as a password. The database gets only its hash, as with sessions:

```sql file=migrations/00004_password_resets.sql
```

`user_id` is `UNIQUE`, so each user has at most one link that works.

### Create a token

```go file=internal/models/resets.go
```

One command does all the work:

- **`INSERT … SELECT`** writes a row only if the user exists.
- **`ON CONFLICT`** replaces an older token. You know it from chapter 42.
- **`WHERE`** at the end allows a new token only after a minute. Otherwise, a stranger could fill somebody's mailbox by clicking all day.

If nothing was written, the function returns `ErrNotFound`. It doesn't matter which reason it was. `storable` is the check from chapter 33.

### Work in the background

```go file=internal/handlers/jobs.go
```

A job runs in a goroutine, after the visitor has already got the answer. Three things are different there:

- **The context of the request** ends with the answer, so the job needs its own, with a time limit.
- **A panic** in a goroutine ends the whole program. chi's `Recoverer` only protects handlers. So `Jobs` has a `recover` of its own.
- **Nobody waits**, so nothing slows a visitor down who sends this form a thousand times. Each time would start another goroutine. `Jobs` therefore runs at most `maxJobs` at once, and drops the others with a line in the log. An `atomic.Int64` counts them without a lock, like Java's `AtomicLong`.

During such an attack, other visitors may get no email either, and have to ask again. A big site would also limit how often each visitor may send the form.

`Wait` lets the tests wait. This is a simple solution: if the program stops, the running jobs are lost, and the user must ask again. A bigger app would store its jobs in the database.

### The same answer for everybody

```go file=internal/handlers/reset.go
```

If the page said "unknown address", anybody could find out who has an account. The text is easy to get right. But the **time** also tells something: sending an email takes much longer than doing nothing. Because the work happens in the background, the answer always comes at once.

The link begins with `BaseURL`, a setting, and not with the host of the request. The visitor chooses that header. With a wrong one, the email would contain a link to another site, and the token would go there.

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/routes.go change
```

```go file=main.go change
```

```properties file=.env.example change
```

### The pages

```html file=templates/forgot-password.html
```

```html file=templates/reset-sent.html
```

```html file=templates/sign-in.html change
```

### With Spring

`JavaMailSender` sends emails, and `@Async` runs a method in another thread:

```java spring=ResetMailer.java region=mailer
```

You don't see at the call that it runs in the background. In Go, `a.Jobs.Go` says so.

### The tests

```go file=internal/handlers/reset_test.go
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/models/resets_test.go
```

## Try it

1. Choose "Forgot your password?" on the page for signing in. Enter your address, and look into Mailpit at <http://localhost:8025>. The link leads to a page that doesn't exist yet.
2. Enter an address without an account. The answer is the same, but no email comes.
3. Ask twice within a minute. How many emails do you get?

Read more: [OWASP about forgotten passwords](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html).

---
title: Sign in
slug: sign-in
section: users
summary: Check the password, and tell strangers nothing about your users.
---

## What you build

A second form checks the email address and the password. The app greets you if both are right. On the next page, it has already forgotten you. The next two sections change that.

## Build it

### Check both

```go file=internal/models/users.go change
```

The simple version would first look for the user, return an error if there is none, and then check the password. It has two leaks:

- **The message.** "There is no such user" tells a stranger who has an account. So there is only one error for both cases, `ErrWrongLogin`.
- **The time.** Without a user, there is nothing to hash. On our computer, the answer then took less than 1 millisecond instead of 57. Anybody can measure that. So the app compares the password with `nobodysHash`, and throws the result away.

`nobodysHash` is a hash of a random text that nobody knows. A test makes sure that its cost stays the same as that of real hashes.

`storable` deals with a surprise: a Go string can contain any byte, but PostgreSQL refuses a zero byte in a text. A form can send one as `%00`. Without this check, the visitor would read "Something went wrong" instead of "The email address or the password is wrong". Here, a fast answer tells nothing, because nobody can have such an address.

### The form

Both forms are read in the same way, so that code moves to a function:

```go file=internal/handlers/form.go
```

```go file=internal/handlers/signup.go change
```

```go file=internal/handlers/signin.go
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/routes.go change
```

```html file=templates/sign-in.html
```

`autocomplete="current-password"` lets a password manager fill in the password. Both inputs are marked as wrong, because the app doesn't say which one is.

```html file=templates/signed-in.html
```

```html file=templates/signed-up.html change
```

```html file=templates/layout.html change
```

### In Spring

Spring Security brings the form, and does the comparison. You tell it where the users are:

```java spring=SecurityConfig.java region=users
```

It also hashes the password if there is no user, for the same reason.

### The tests

```go file=internal/models/users_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/handlers/signin_test.go
```

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/database_test.go change
```

## Try it

1. Sign in with the right password, with a wrong one, and with an address that has no account. Compare the times in the log.
2. In `Authenticate`, return `ErrWrongLogin` early if `user.ID` is `0`, and compare the times again. Then change it back.
3. Reload the page after signing in. The browser asks whether it should send the password again. That ends in the next chapter.

Read more: [OWASP on signing in](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html).

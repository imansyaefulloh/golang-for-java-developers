---
title: bcrypt, tried in a small tool
slug: bcrypt
section: passwords
summary: Hash and check passwords with the function that Pigura will use.
---

## What you build

Two functions, and a command that lets you try them.

## Build it

### Two functions

```go file=internal/models/password.go
```

bcrypt is old and well tested, and also the usual choice in Spring Security. `GenerateFromPassword` creates a random salt and returns everything in one text:

```text
$2a$10$ykFjMn1dmiDY0KczgzClW.GB9xutWh5ZawltDYHgyoEy4aMZwZy6K
```

- **`2a`** is the version of bcrypt.
- **`10`** is the **cost**. Each step more doubles the work.
- **The rest** is the salt with 22 characters, and then the hash.

So one column in the database is enough. If you raise the cost later, old hashes still work, because each one contains its own cost.

`CompareHashAndPassword` reads the salt and the cost, does the same work again, and compares. Never compare two hashes with `==`: with a new salt, they always differ.

A wrong password isn't an error of the program, so `CheckPassword` returns `false` for it. An error means that the hash is broken.

bcrypt reads only 72 bytes. The Go version refuses longer passwords, and since chapter 22, the form does too.

### Which cost?

The default, 10, took about 70 milliseconds on our computer. The work should be as slow as your server and your users can bear. For new systems, OWASP recommends Argon2id, which also needs much memory for each guess. It's in the same module, but has more settings to get right.

### A tool to try it

```go file=cmd/password/main.go
```

It reads the password from the input, not from the command line. Your shell remembers commands, and other programs on the computer can see them. The password is still visible while you type, so only use invented ones.

### In Spring

```java spring=SecurityConfig.java region=encoder
```

It uses the same format and the same default cost. We have checked it: Spring accepts a hash that Go has made.

### Add the module, and test

```bash
go get golang.org/x/crypto@v0.62.0
go mod tidy
```

```go file=internal/models/password_test.go
```

`golang.org/x` contains modules from the Go team that aren't part of the standard library.

## Try it

1. Make a hash twice from the same password, and compare them:

   ```bash
   go run ./cmd/password hash
   ```

2. Check one of them. The quotes are important, because the shell would replace `$2a`:

   ```bash
   go run ./cmd/password check '<hash>'
   ```

3. Change `bcrypt.DefaultCost` to `14`, and make another hash. How long does it take now? Then change it back.

Read more: [`bcrypt`](https://pkg.go.dev/golang.org/x/crypto/bcrypt).

---
title: Handlers with dependencies
slug: dependencies
section: sign-up-page
summary: Pass a store for users to the handlers, and replace it in a test.
---

## What you build

The app remembers who signed up, and the home page shows how many there are. For that, a handler needs something that lives longer than a request. Later, this will be the database.

## Build it

### A place for users

```go file=internal/models/users.go
```

Many requests can sign up at the same time, so a mutex protects the list (lesson 24). `Add` can't fail yet. It returns an error anyway, because a database can.

The app doesn't keep the password. It will do that once it can do it safely, in section 11.

### How does a handler get it?

A global variable would work, but tests would then share it, and nobody could see who uses it. Instead, the handlers become methods of a struct that has everything they need:

```go file=internal/handlers/app.go
```

`UserStore` is an interface with only the two methods that the handlers call. It's in the package that uses it, not in the one that implements it. `models.Users` doesn't mention it (lesson 12).

```go file=internal/handlers/signup.go change
```

```go file=internal/handlers/pages.go change
```

`a.signUp` in the routes is a method together with its value, like `controller::signUp` in Java:

```go file=internal/handlers/routes.go change
```

Handlers that need nothing stay functions.

```html file=templates/home.html change
```

### Put it together in main

```go file=main.go change
```

This line does the job of Spring's application context. You create the parts yourself, and pass them on. If one has the wrong type, the program doesn't compile. `&` is needed, because the methods of `Users` have pointer receivers (lesson 11).

### In Spring

Constructor injection is the same idea. Spring looks for a bean that fits the parameter:

```java spring=SignUpController.java region=constructor
```

Spring can find and connect hundreds of beans by itself. In Go, you see each connection in `main`, and write each one yourself.

### A store that fails

In a test, you can pass a store that always has a full disk. You need no library for that, only a type with the two methods:

```go file=internal/handlers/signup_test.go change
```

Each test creates an app of its own, so none of them sees the users of another:

```go file=internal/handlers/routes_test.go change
```

```go file=internal/handlers/log_test.go change
```

```go file=internal/models/users_test.go
```

`wg.Go` starts a goroutine, and `wg.Wait` waits for all of them.

## Try it

1. Sign up a few times, and look at the home page. Then restart the app. The number is gone, because it was only in memory.
2. In `main.go`, delete the `&`, and read the message of the compiler.
3. In `main.go`, write `handlers.App{}` without a store. This does compile. Open the home page and the contact page, and look at the log.
4. Run the tests with `go test -race ./...`. Then delete the two lines with the mutex in `Add`, and run it again.

Read more: [interfaces in Effective Go](https://go.dev/doc/effective_go#interfaces).

---
title: Values in a context
slug: context-values
section: current-user
summary: Give a value to everything that belongs to one request.
---

## What you build

Many parts of a page want to know who sent the request. The programs here show how a value travels through a request without being a parameter of every function.

## Build it

### In Java, the thread knows

A server in Java often gives each request a thread. A `ThreadLocal` is a variable that has another value in every thread. Spring Security uses one for the current user.

This is practical, but it has two traps, and the program shows both:

- **Threads are used again.** Without `USER.remove()`, the next request on this thread would find the old user.
- **Another thread knows nothing.** The last line says `nobody`, because the work runs in a thread of the pool.

### In Go, the context knows

Goroutines have no number and no variables of their own. Go gives the request a `context.Context` instead. Lesson 25 used it to stop work. It can also carry values:

- **`context.WithValue`** doesn't change a context. It returns a new one that contains the old one and the value. So two requests can never mix their users.
- **`ctx.Value`** looks for the key, from the inside to the outside. It returns `any`, so you check the type.
- **The function receives the context** as its first parameter. You always see where the value comes from, and another goroutine can use it too. The last line says `citra`.

### A key that nobody else has

The key is a value of the type `userKey`. The type begins with a small letter, so other packages can't use it. If another package also stores a user, the two keys are different. With the text `"user"` as a key, one would hide the other.

Because nobody else can use the key, the package offers functions, here `withUser` and `currentUser`. They are also the only place that must check the type.

### What belongs into a context

Only what belongs to **one request**, and what many layers need: the user, or a number for the log. The database doesn't belong there, and neither do the normal parameters of a function. The compiler can't check them in a context, and readers don't see them.

Newer versions of Java have `ScopedValue`, which works more like Go's context: the value can't change, and it ends with a block.

## Try it

1. In Java, delete the line with `USER.remove()`, and run the program again. What does the last line say now?
2. In Go, read the value with `ctx.Value("user")` instead. The program compiles, but finds nobody.

Read more: [`context.WithValue`](https://pkg.go.dev/context#WithValue).

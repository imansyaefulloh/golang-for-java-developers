---
title: Generating short codes
slug: short-codes
summary: Choose random letters and digits that nobody can guess.
---

## What you build

Each link gets a code of 7 letters and digits, such as `k3X9aQz`. There are 62⁷ of them, about 3.5 trillion. So two links rarely get the same code, and guessing one is hopeless.

The programs here create 1,000 codes and count the different ones.

## Build it

Go has two packages with random numbers. `math/rand/v2` is fast and good for games. `crypto/rand` can't be predicted, like Java's `SecureRandom`, so the app uses that one.

`rand.Int` returns a `*big.Int`, a number of any size. The app needs only a small one, and `n.Int64()` converts it.

You may be tempted to take a random byte and use `% 62`. That prefers some letters, because 256 isn't a multiple of 62. `rand.Int` avoids this.

In your project, create this file. `IsCode` is for step 6:

```go file=internal/link/code.go
```

Then let the server show a code:

```go file=main.go
```

The import path is the module's name plus the folder. The name of the function starts with a capital letter, so other packages can use it.

## Try it

1. Run both programs here. Then print some codes with `fmt.Println(NewCode())`.
2. Change `codeLength` to 2 and run again. How many different codes are left?
3. In your project, start `go run .` and call `curl http://localhost:8080` a few times.

Read more: [`crypto/rand`](https://pkg.go.dev/crypto/rand).

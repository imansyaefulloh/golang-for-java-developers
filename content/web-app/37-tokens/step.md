---
title: Tokens that nobody can guess
slug: tokens
section: sessions
summary: Guess a weak token in a moment, and make strong ones.
---

## What you build

The cookie will contain a random text, the **token**. Who guesses a token is signed in. The programs here guess a weak one, and Pigura gets a function for strong ones.

## Build it

### Random isn't always random

Most random numbers of a computer are calculated. The generator starts with a number, the **seed**, and everything after it follows from that. The same seed gives the same numbers. That's good for games and tests.

In the programs, the seed is the second in which somebody signed in. The attacker knows only the minute, so there are 60 possible seeds. After a few guesses, the token is found.

For secrets, the numbers must come from the operating system, which collects them from events that nobody can know. In Java, that's `SecureRandom`. In Go, it's the package `crypto/rand`.

### Two packages with one name

`math/rand/v2` and `crypto/rand` are both called `rand` in the code. Look at the import whenever a secret is involved. If you need both, give one another name, as the program does.

### A token for Pigura

```go file=internal/models/token.go
```

`rand.Text` returns at least 26 letters and digits, with at least 128 bits of randomness. Even with a billion guesses per second, the age of the universe isn't long enough to try them all. It returns no error, because Go ends the program if the operating system has no random numbers.

### The database gets only the hash

Whoever reads the table of tokens could use them. So the database stores a hash, as with passwords. When a browser sends its token, the app hashes it and looks for the result.

Here, SHA-256 is right, and bcrypt would be wrong. Passwords need a slow function, because people choose words that can be guessed. Nobody can guess this token, however fast the function is. And the app checks it with every request, so it should be fast.

For the same reason, it needs no salt: no two tokens are equal.

```go file=internal/models/token_test.go
```

## Try it

1. Run each program a few times. Which lines could change, and which can't?
2. In Go, print `a` and `b`.
3. Replace the seconds with a seed that you choose yourself. Does the attacker still find the token?

Read more: [`crypto/rand`](https://pkg.go.dev/crypto/rand).

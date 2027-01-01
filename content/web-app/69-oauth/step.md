---
title: How OAuth works, with a provider of your own
slug: oauth
section: oauth
summary: See both sides of the journey that begins with "Connect".
---

## What you build

Users connect their account with one at another service. You also write that other service, a tiny one, so you see both sides.

## Build it

### The journey

With **OAuth**, somebody proves to Pigura that an account elsewhere is theirs, without telling Pigura its password:

1. Pigura sends the browser to the service, with its own name and a random **state**.
2. The service asks the person. Then it sends the browser back, with the state and a **code**.
3. Pigura asks the service directly, and exchanges the code for a **token**.
4. With the token, Pigura asks whose account it is.

The code travels through the browser, where others could see it. So it's worth nothing alone: it works once, for a minute, and only together with Pigura's secret.

Install the package of the Go team:

```bash
go get golang.org/x/oauth2@v0.38.0
```

### The other side

```go file=internal/provider/provider.go
```

```go file=cmd/provider/main.go
```

Look at `known`. The provider sends codes only to the address that it has on its list. Otherwise, somebody could ask for a code in Pigura's name, and let it be sent to their own site.

### Our side

```go file=internal/oauth/oauth.go
```

- **The verifier** is a second secret, for this one journey. The service first gets only its hash, and the verifier itself in step 3. This is called **PKCE**.
- **The ID** of an account stays the same. Names can change, and later belong to somebody else. So never recognize people by them.
- **The token** is forgotten at once. What you don't keep, nobody can steal.

### The state

```go file=internal/handlers/connect.go
```

Why the state? Budi could start the journey, stop before the last step, and send **that** address to Dewi. If Dewi opened it, Budi's account would be connected to Dewi's galleries. The state is in a cookie of the browser that has started. In Dewi's browser, it's missing or different.

The cookie has `SameSite=Lax`. So the browser sends it when the service leads back to Pigura. With `Strict`, it would be missing there.

### Remember the connection

```sql file=migrations/00006_connections.sql
```

```go file=internal/models/connections.go
```

`UNIQUE (service, account_id)` makes sure that an account belongs to only one user.

### Put it together

```go file=internal/handlers/session.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/notice.go change
```

```html file=templates/account.html change
```

```go file=settings.go change
```

```go file=main.go change
```

```properties file=.env.example change
```

### The tests

```go file=internal/oauth/oauth_test.go
```

```go file=internal/handlers/connect_test.go
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/connections_test.go
```

```go file=settings_test.go change
```

The tests use the real provider, on a free port. `TestNobodyConnectsTheirAccountToOthers` is Budi's trick.

At the end, `go.mod` should list the package as one that you use directly:

```bash
go mod tidy
```

## Try it

1. Start the provider in a second terminal, and the app with it:

   ```bash
   go run ./cmd/provider
   ```

   ```bash
   PRACTICE_PROVIDER=http://localhost:4001 go run .
   ```

2. On your account page, connect the account. Look at the address while the provider asks you, and find the state.
3. Open the developer tools, and connect again. You see the steps 1 and 2 there, but not the steps 3 and 4. Why?

Read more: [OAuth 2.0, simplified](https://aaronparecki.com/oauth-2-simplified/).

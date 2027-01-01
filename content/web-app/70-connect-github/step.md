---
title: Connect a real account
slug: connect-github
section: oauth
summary: Use GitHub, and sign in with a connected account.
---

## What you build

Users connect their GitHub account. From then on, they can sign in with it, without their password.

## Build it

### GitHub instead of practice

```go file=internal/oauth/oauth.go change
```

GitHub works like your own provider, only the addresses differ. Without scopes, the token can read only what everybody can see on GitHub anyway.

```go file=settings.go change
```

```properties file=.env.example change
```

```yaml file=compose.production.yaml change
```

### Two reasons for a journey

Signing in is the same journey with another end. So the cookie also remembers the **purpose**:

```go file=internal/handlers/connect.go change
```

`signInWith` finds the user through the connection, and nothing else. It may be tempting to compare the email addresses of both accounts instead. But Pigura has never checked whether an address really belongs to its user. Budi could sign up with Dewi's address, and wait until Dewi comes with GitHub. Then both would have the same account.

```go file=internal/models/connections.go change
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/signin.go change
```

```go file=internal/handlers/routes.go change
```

```go file=internal/handlers/notice.go change
```

```html file=templates/sign-in.html change
```

### A new way in, also for thieves

If somebody has stolen a session, they could connect their own GitHub account. Then they could come back, even after a new password. So a new password now also removes the connection:

```go file=internal/models/resets.go change
```

Whenever you add a new way to sign in, look at everything that is supposed to lock people out.

### With Spring

Spring Security already knows GitHub, and does the whole journey, with state and PKCE:

```java spring=GitHubLogin.java region=github
```

The id and the secret are settings, such as `spring.security.oauth2.client.registration.github.client-id`. But be careful: `oauth2Login` alone lets in **everybody** who has a GitHub account. Which of them you know is your own rule here, too.

### The tests

```go file=internal/oauth/oauth_test.go change
```

```go file=internal/handlers/connect_test.go change
```

```go file=internal/handlers/stores_test.go change
```

```go file=internal/models/connections_test.go change
```

```go file=internal/models/resets_test.go change
```

```go file=settings_test.go change
```

## Try it

1. With the practice provider, connect the account, sign out, and choose "Sign in with Practice".
2. If you have a GitHub account, open [your developer settings](https://github.com/settings/developers), and create an OAuth app. The homepage is `http://localhost:4000`, and the callback URL is `http://localhost:4000/oauth/callback`. Write the id and a new secret into your `.env`, and start the app with it (chapter 49).
3. For your server, create a second OAuth app with your domain. So the secret of the server is never on your computer.

The tests of this course never ask GitHub itself. What they check is the address that leads there, and the whole journey with the practice provider.

Read more: [GitHub about OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps).

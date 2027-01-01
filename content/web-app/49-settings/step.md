---
title: An email service, and settings from the environment
slug: settings
section: email
summary: Send through a real mail server, without a password in the code.
---

## What you build

Pigura can send through the mail server of a provider. Which one, and with which password, stands outside of the code.

## Build it

### Settings from the environment

The same program runs on your computer and on a server, only its settings differ. Environment variables are made for that, as with `DATABASE_URL`. A **secret**, such as a password, must never be in the code: everybody who can read the project would have it, also in ten years, because Git forgets nothing.

```go file=internal/email/send.go
```

- **`FromEnvironment`** receives a function, not the environment itself. So the test can use a map.
- **Wrong settings** stop the program at the start, with the name of the variable. The message never contains the password.
- **`STARTTLS`** switches to an encrypted connection.
- **`PlainAuth`** refuses to send the password without encryption, except to your own computer.
- **The context** limits the time. `smtp.SendMail` from the last chapter could wait for a very long time if a server says nothing. `context.AfterFunc` closes the connection when the time is up, and every step returns an error. That error only says that the connection is closed. So `Send` puts the reason in front, and `errors.Is(err, context.DeadlineExceeded)` works.

Providers offer several ports. This code needs the one with `STARTTLS`, usually 587. Port 465 encrypts from the first byte, and doesn't work here.

### A file for your settings

```properties file=.env.example
```

The example belongs into the project, and shows which settings exist. Your own copy, `.env`, doesn't:

```gitignore file=.gitignore change
```

Write that line **before** you create the file. Go doesn't read `.env` by itself, but your shell can:

```bash
cp .env.example .env
```

```bash
set -a && . ./.env && set +a
```

`set -a` turns every variable of the file into an environment variable. It holds for this terminal.

### Send with a sender

```go file=cmd/email/main.go change
```

### The tests

```go file=internal/email/send_test.go
```

One test sends to Mailpit, and asks it what arrived. The others use a fake server that hangs or refuses, because a real one doesn't do that on command. To run them all:

```bash
TEST_SMTP_ADDRESS=localhost:1025 TEST_MAILPIT_URL=http://localhost:8025 go test ./internal/email
```

### A real provider

You don't need one for this course. If you want to try it, use a provider's test mode or your own address as the receiver, and put the password only into `.env`. To reach other people, you also need a domain, and records in it (SPF, DKIM and DMARC) that prove who may send for it. Your provider tells you which ones.

## Try it

1. Send an email with `go run ./cmd/email dewi@mail.example`. Without settings, it still goes to Mailpit.
2. Forget the port, and read the message:

   ```bash
   SMTP_SERVER=localhost go run ./cmd/email dewi@mail.example
   ```

3. Create `.env`, and run `git status`. Git doesn't show the file.

Read more: [the twelve-factor app about settings](https://12factor.net/config).

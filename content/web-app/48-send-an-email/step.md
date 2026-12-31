---
title: Send an email to a test mailbox
slug: send-an-email
section: email
summary: Write an email, and catch it before it reaches anybody.
---

## What you build

A small program sends an email. It doesn't reach a real person: a mail server on your computer catches it, and shows it in the browser.

## Build it

### A mailbox for tests

```yaml file=compose.yaml change
```

[Mailpit](https://mailpit.axllent.org/) accepts every email, and never sends one on. So a mistake in your code can't write to strangers. Start it next to the database:

```bash
docker compose up -d --wait
```

### What an email looks like

An email is text: headers, an empty line, and the body. It looks like a request in HTTP, because HTTP borrowed the format. This function writes it:

```go file=internal/email/message.go
```

- **`mail.ParseAddress`** refuses everything that isn't an address.
- **`mime.QEncoding`** writes letters such as `é` with plain ASCII, because headers allow nothing else.
- **`quotedprintable`** does the same for the body, and breaks long lines. Mail servers may refuse them.
- **`Date` and `Message-ID`** are expected in every email. Without them, it looks like spam.

### Headers from strangers

Imagine a subject that comes from a form, and contains a line break and then `Bcc: everybody@mail.example`. If your program copies it, it sends spam for somebody else. This is called **header injection**. The functions above encode or refuse line breaks, and the test tries it:

```go file=internal/email/message_test.go
```

### Send it

Servers pass on emails with the protocol **SMTP**. Go has a package for it:

```go file=internal/email/send.go
```

```go file=cmd/email/main.go
```

Go calls its package `net/smtp` finished: it gets no new features. For emails with plain text, it's enough. For attachments or HTML, use a library.

## Try it

1. Send an email, and open <http://localhost:8025>:

   ```bash
   go run ./cmd/email dewi@mail.example
   ```

2. Choose "Raw" in Mailpit, and find the subject. What happened to the picture?
3. Stop Mailpit with `docker compose stop mail`, and send again. Then start it again with `docker compose up -d --wait`.

Read more: [`net/mail`](https://pkg.go.dev/net/mail), and [`net/smtp`](https://pkg.go.dev/net/smtp).

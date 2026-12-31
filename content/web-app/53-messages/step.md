---
title: Messages on the page
slug: messages
section: better-errors
summary: Tell people what has just happened, exactly once.
---

## What you build

After signing out, or choosing a new password, the next page shows a short message. When you reload it, the message is gone.

## Build it

### From one request to the next

A form ends with a redirect, so the message belongs to the **next** request. It travels in a cookie. In Spring, you may know this as flash attributes, which wait in the session. Pigura needs them also for people without a session.

```go file=internal/handlers/notice.go
```

- **The cookie contains only a name**, such as `signed-out`. The text is in the program. Otherwise, somebody could make your page say anything, for example "Call this number".
- **`takeNotice`** deletes the cookie, so that the message appears once. An unknown name gives an empty text, and the page shows nothing.
- **One minute** is enough. If the next page never comes, the message disappears.

### In every page

```go file=internal/handlers/user.go change
```

```go file=internal/views/render.go change
```

```html file=templates/layout.html change
```

`role="status"` tells screen readers that this is a message, and not a part of the content.

### Say something

```go file=internal/handlers/session.go change
```

```go file=internal/handlers/signup.go change
```

```go file=internal/handlers/reset.go change
```

### The tests

```go file=internal/handlers/notice_test.go
```

```go file=internal/handlers/session_test.go change
```

The old test took the first cookie of an answer. Now an answer can have two, so it uses the helper that sends all of them.

## Try it

1. Sign out, read the message, and reload the page.
2. Set a message of your own, and look whether the page shows it:

   ```bash
   curl -s -b "notice=You won" http://localhost:4000/ | grep "You won"
   ```

Read more: [the role `status`](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Roles/status_role).

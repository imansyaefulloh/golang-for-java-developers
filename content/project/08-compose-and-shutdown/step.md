---
title: Docker Compose and a clean shutdown
slug: compose-and-shutdown
summary: Start everything with one command, and stop without cutting off requests.
---

## What you build

One command starts the app and its database. When the app has to stop, it finishes the requests that are running.

## Build it

### Start and stop

```go file=main.go
```

```properties spring=application.properties
```

`run` does the work and returns an error, and `main` only prints it. This matters because `os.Exit` doesn't run any `defer`, while `run` closes the database before it returns.

This is how the app stops:

1. Docker sends the signal `SIGTERM`. `NotifyContext` turns it into a canceled context.
2. `select` waits for that, or for a server that can't continue.
3. `Shutdown` takes no new requests and waits for the running ones, at most 8 seconds. After 10 seconds, Docker would end the app the hard way.
4. `store.Close()` closes the connections to the database.

The server now also has time limits. Without them, a visitor who sends one byte per minute would keep a connection open for a very long time.

The settings come from environment variables. `BASE_URL` is the start of the short URLs, and `ADDR` the address that the app listens on.

### The image

```dockerfile file=Dockerfile
```

The first part compiles the app. The second one starts from `scratch`, an empty image, and contains only the program. There is no JVM and no shell. With `CGO_ENABLED=0`, the program doesn't need the system's C library, which is missing there.

`go.mod` and `go.sum` are copied first, so Docker downloads the dependencies again only when they change.

The Go version in the first line must not be older than the one in your `go.mod`. If `go.mod` says `go 1.28.0`, for example, write `golang:1.28-alpine`. Otherwise the build stops with `go.mod requires go >= 1.28.0`.

### Compose

```yaml file=compose.yaml
```

`service_healthy` makes the app wait until the database is ready.

## Try it

Remove the database from step 5, because this one has its own:

```bash
docker rm --force links-db
```

```bash
docker compose up --build
```

If port 8080 is in use, start it with `PORT=8095 docker compose up --build`.

If the build says that `go.mod` requires a newer Go, although the first two numbers are the same, your copy of the image is old. `docker compose build --pull` gets the current one.

Shorten a URL and follow it. Then press Ctrl+C and look at the last lines: the app says `stopping` and ends with code 0. Start it again, and your links are still there.

`docker compose down` removes the containers and keeps the links. With `--volumes`, it deletes them too.

### Don't put it on the internet

Anyone could use this app to hide dangerous links behind your address. A public URL shortener needs accounts, limits, and a way to block links.

### Where to go from here

- Let people choose their own codes, and answer `409` if one is taken.
- Give links an expiry date.
- Keep popular links in memory, so that they don't need a query. How do you still count their visits?

The finished app is in the [repository of this site](https://github.com/imansyaefulloh/golang-for-java-developers/tree/main/projects/url-shortener). Congratulations, you have built a web service in Go!

Read more: [`Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown).

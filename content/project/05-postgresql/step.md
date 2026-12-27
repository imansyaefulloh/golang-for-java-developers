---
title: PostgreSQL
slug: postgresql
summary: Keep the links in a database, with the same interface as before.
---

## What you build

A second store keeps the links in PostgreSQL. Only `main.go` decides which store the app uses, so the routes stay as they are. The app also gets a health check, and a time limit for its queries.

## Build it

Start a database with Docker:

```bash
docker run --name links-db -d \
  -e POSTGRES_USER=links -e POSTGRES_PASSWORD=links \
  -p 127.0.0.1:5432:5432 postgres:18-alpine
```

Add the app's only dependency, the library `pgx`:

```bash
go get github.com/jackc/pgx/v5@v5.14.1
```

This changes `go.mod` and creates `go.sum`, which contains checksums. Both belong in Git.

### The table

```sql file=internal/postgres/schema.sql
```

### The store

```go file=internal/postgres/postgres.go
```

```java spring=JdbcLinkStore.java region=add
```

Now that the code imports `pgx`, let Go add what the library itself needs:

```bash
go mod tidy
```

- **`//go:embed`** puts the SQL file into the program when it is compiled. There must be no space after `//`.
- **`pgxpool`** is a pool of connections, like HikariCP. Many goroutines can use it at the same time.
- **`$1` and `$2`** are parameters, like `?` in JDBC. Never build SQL from text that contains input.
- **`Scan`** copies the columns into variables, in their order. It takes pointers, because it has to change them.
- **`visits = visits + 1`** happens inside the database, so no visit gets lost if two arrive together. Reading, adding and writing back would lose some.

The app creates its table at the start. Larger projects use a tool for this, such as goose or golang-migrate, which are similar to Flyway.

### The health check

The interface gets one more method:

```go file=internal/link/link.go
```

If you now run `go vet ./...`, the compiler tells you that the store in memory is no longer a `link.Store`. Add the method there too:

```go file=internal/memory/memory.go
```

The routes get `GET /healthz`. `limitTime` gives every request 5 seconds. The time limit is part of the context, and `pgx` stops a query when its context ends:

```go file=internal/web/web.go
```

### The start

```go file=main.go
```

## Try it

```bash
DATABASE_URL=postgres://links:links@localhost:5432/links go run .
```

Shorten a URL as in step 4. Stop the server, start it again, and open your short URL. It still works.

Then stop the database and ask for the app's health:

```bash
docker stop links-db
curl -i http://localhost:8080/healthz
```

You get status `503`. After `docker start links-db`, the app recovers without a restart, because the pool opens new connections.

Read more: [`pgx`](https://pkg.go.dev/github.com/jackc/pgx/v5) and [`embed`](https://pkg.go.dev/embed).

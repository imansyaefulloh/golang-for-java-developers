---
title: Connect, and check the connection
slug: connect
section: postgresql-from-go
summary: Let the app connect at the start, and tell others whether it can work.
---

## What you build

The app connects to the database when it starts, and creates the table itself. If the database is missing, it says so and stops. At `/health`, other programs can ask whether the app can work.

## Build it

### Open the database

Java programs use JDBC with a driver, and a pool such as HikariCP. In Go, `pgx` is both: a driver for PostgreSQL, and a pool of connections.

```go file=internal/models/database.go
```

- **`pgxpool.New`** only reads the address. It doesn't notice yet if nobody answers there.
- **`Ping`** really connects. It gets at most five seconds, because the context ends then (lesson 25).
- **`Exec`** runs the file from chapter 24, which is now embedded in the program.

Many goroutines can use the pool at the same time. Each query borrows a connection and gives it back. So the app needs only one pool.

### Use it in main

```go file=main.go change
```

`cmp.Or` returns the first value that isn't empty. On a server, the address comes from the environment, because it contains a real password. On your computer, you don't have to set anything.

`models.Users` still keeps its users in memory. The next chapter changes that.

### A page for other programs

The database can also disappear later. `/health` finds out:

```go file=internal/handlers/health.go
```

```go file=internal/handlers/app.go change
```

```go file=internal/handlers/routes.go change
```

`503 Service Unavailable` means that the problem may pass. The reason goes to the log only, because it can contain names and addresses of your servers.

In Spring Boot, the dependency Actuator adds such a page, at `/actuator/health`.

### Tests with a real database

A copy of PostgreSQL in memory would behave differently from the real one. So the tests use the real one, but never your data. Each test gets a **schema** of its own, which is like a folder for tables:

```go file=internal/testdb/testdb.go
```

`search_path` tells PostgreSQL in which schema to look for tables. `t.Cleanup` deletes it after the test.

```go file=internal/models/database_test.go
```

Without the variable `TEST_DATABASE_URL`, these tests are skipped. So `go test ./...` still works for somebody without a database.

The handlers don't need PostgreSQL for their tests, because `Database` is an interface:

```go file=internal/handlers/health_test.go
```

### Add the module

```bash
go get github.com/jackc/pgx/v5@v5.14.1
go mod tidy
```

## Try it

1. Run the tests with the database:

   ```bash
   TEST_DATABASE_URL=postgres://pigura:pigura@localhost:5432/pigura go test ./...
   ```

2. Start the app, and open <http://localhost:4000/health>. Then stop the database with `docker compose stop`, and reload the page. After `docker compose start`, it works again without a restart of the app.
3. Stop the database, and start the app. What does it say?

Read more: [`pgxpool`](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool).

---
title: Read one row or many
slug: read-rows
section: postgresql-from-go
summary: Turn rows into structs, and list all users with a small tool.
---

## What you build

You get a command that lists the users. It's a second program in the same project, and uses the same code for the database.

## Build it

### Rows become structs

```go file=internal/models/users.go change
```

For one row:

- **`Scan`** fills the variables in the order of the columns.
- **`pgx.ErrNoRows`** says that there is no such row. `ByEmail` turns it into its own `ErrNotFound`. So the rest of the app doesn't need to know `pgx`.

For many rows:

- **`Query`** returns the rows one after the other, while they arrive.
- **`pgx.CollectRows`** makes a slice of them, and closes the rows at the end.
- **`pgx.RowToStructByName[User]`** fills each field from the column with the same name. `created_at` fits `CreatedAt`. If a column is missing, it returns an error.

### A second program

A folder with a `package main` becomes a program. By convention, additional programs are in `cmd`:

```go file=cmd/users/main.go
```

`log.SetFlags(0)` leaves out the date, which a command line tool doesn't need.

```bash
go run ./cmd/users
```

```bash
go run ./cmd/users dewi@mail.example
```

### In Spring

`JdbcClient` is close to `pgx`. You write the SQL, and it fills a record:

```java spring=JdbcUsers.java region=jdbc
```

Spring Data JPA goes further. It writes the SQL itself, from the name of the method:

```java spring=UserRepository.java region=jpa
```

That's short, and it also manages the objects after loading them. Go has similar libraries, but many projects write the SQL themselves. You then see which queries the app sends.

### The tests

```go file=internal/models/users_test.go change
```

## Try it

1. Sign up a few times, and list the users.
2. Ask for an address that doesn't exist. The tool prints `not found`, and ends with the exit code 1.
3. In `All`, remove `created_at` from the command, and run the tool. Read the message, and change it back.

Read more: [`pgx.CollectRows`](https://pkg.go.dev/github.com/jackc/pgx/v5#CollectRows).

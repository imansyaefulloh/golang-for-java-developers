---
title: Migrations inside the program
slug: embedded-migrations
section: migrations
summary: Let Pigura bring its database up to date when it starts.
deletes: internal/models/schema.sql
---

## What you build

Pigura carries its migrations inside the program, and runs the missing ones when it starts. Nobody can forget the command any more.

## Build it

### Get goose

```bash
go get github.com/pressly/goose/v3@v3.30.2
```

goose is a tool, and also a package that your code can use.

### Put the files into the program

```go file=migrations/embed.go
```

You know `//go:embed` from the templates. It can only reach files in its own folder and below, so this small package lives next to the files.

### Run them at the start

```go file=internal/models/database.go change
```

- **`provider.Up`** runs what is missing, in order. It returns what it has done, and `log.Print` shows it.
- **`stdlib.OpenDBFromPool`** gives goose a `*sql.DB`. That's the type of Go's standard library, like `DataSource` in Java. It uses the connections of your pool.
- **If a migration fails**, the app doesn't start. That's better than an app that doesn't fit its tables. goose runs each file in a transaction, so half of a file never stays.

Delete `internal/models/schema.sql`. The migrations replace it.

Then tidy up the list of packages:

```bash
go mod tidy
```

### A new step

The last chapter of section 15 said that a foreign key has no index. Pigura will soon delete all sessions of one user, so it searches by `user_id`:

```sql file=migrations/00003_sessions_by_user.sql
```

### The test

```go file=internal/models/database_test.go change
```

`TestMigrationsGoUpAndDown` goes back to an empty database, and forward again. So the way back is tested as well.

### With Spring

Spring Boot does the same with Flyway. It finds files such as `db/migration/V1__users.sql`, and runs them before the app starts. The free edition of Flyway has no way back.

### Several copies of an app

If two copies of Pigura start at the same moment, both would run the migrations. goose has a lock for that, `goose.WithSessionLocker`. Pigura runs once, so it doesn't need it.

## Try it

1. Start the app. It runs only the new migration:

   ```text
   migration OK    up 00003_sessions_by_user.sql (3.88ms)
   ```

2. Start it again. Now there is nothing to do.
3. Add a file `00004_broken.sql` with `-- +goose Up` and a spelling mistake. What does the app say? Delete the file afterwards.

Read more: [goose as a package](https://pkg.go.dev/github.com/pressly/goose/v3#Provider).

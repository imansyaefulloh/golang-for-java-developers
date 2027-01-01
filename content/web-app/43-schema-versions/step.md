---
title: Versions of a schema
slug: schema-versions
section: migrations
summary: Write each change of the tables into a file, and run it once.
---

## What you build

Pigura's tables will change often. You put each change into a file with a number, and a tool remembers which ones your database already has.

## Build it

### The problem

`schema.sql` says `CREATE TABLE IF NOT EXISTS`. That works for new tables. But if you add a column to the file, nothing happens to a table that already exists. In chapter 31, you deleted the whole database to change it. With real users, you can't do that.

### Migrations

A **migration** is one step from an old schema to a new one. The first two steps create the tables that you know:

```sql file=migrations/00001_users.sql
```

```sql file=migrations/00002_sessions.sql
```

- **The number** in the name gives the order.
- **`-- +goose Up`** starts the way forward. [goose](https://github.com/pressly/goose) is the tool that reads these files. In Java, you may know Flyway or Liquibase.
- **`-- +goose Down`** starts the way back. It's useful while you develop. With real data, be careful: `DROP TABLE` also deletes what is in the table.

`IF NOT EXISTS` is gone. A migration runs once, and should fail if the database isn't in the state that it expects.

### Run them

Stop the app. Then delete the database **one last time**, because its tables were created without goose. Your test users disappear:

```bash
docker compose down --volumes
```

```bash
docker compose up -d --wait
```

`go run` can also run a program that isn't part of your project:

```bash
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 -dir migrations postgres "postgres://pigura:pigura@localhost:5432/pigura" up
```

The first time may take a minute, because Go compiles goose with the drivers for many databases. Then you see:

```text
OK   00001_users.sql (8.43ms)
OK   00002_sessions.sql (5.78ms)
goose: successfully migrated database to version: 2
```

goose keeps a table of its own, `goose_db_version`, with the numbers that are done. Run the command again, and nothing happens.

### One rule

**Never change a migration that has run anywhere else.** Other databases have the number in their list, and won't run the file again. Write a new migration instead.

## Try it

1. Replace `up` with `status`, then with `down`, and look at `status` again. Bring everything back with `up`.
2. Look at the list of goose:

   ```bash
   docker compose exec db psql -U pigura -c 'SELECT * FROM goose_db_version'
   ```

3. Start the app, and sign up. It still runs its `schema.sql`, which finds the tables and does nothing. The next chapter removes it.

Read more: [goose](https://pressly.github.io/goose/).

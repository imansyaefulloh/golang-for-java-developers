---
title: Tables, types and constraints
slug: tables
section: postgresql
summary: Create the table for users, and let it refuse wrong data.
---

## What you build

You create the first table, `users`. It has rules that hold whatever program writes to it, now and later.

## Build it

### The table

```sql file=internal/models/schema.sql
```

Every column has a name, a type and rules:

- **`bigint GENERATED ALWAYS AS IDENTITY`** is a number that the database counts itself. It has the same size as a `long` in Java and an `int64` in Go.
- **`PRIMARY KEY`** makes the number the name of the row. No two rows have the same.
- **`text`** has no maximum length. In PostgreSQL, `varchar(255)` isn't faster.
- **`timestamptz`** is a moment in time, like `Instant` in Java. PostgreSQL shows it in the time zone that you ask for.
- **`DEFAULT now()`** fills the column if you leave it out.

### Rules for the data

A rule is called a **constraint**:

- **`NOT NULL`** refuses a missing value.
- **`UNIQUE`** refuses a second row with the same email address.
- **`CHECK`** refuses addresses with capital letters. Otherwise, `Dewi@mail.example` and `dewi@mail.example` would be two users.

Your Go code also checks the form. But two people can send the same address at the same moment, and only the database sees both.

### Create it

The file is part of the project, so you can create the table again whenever you need it:

```bash
docker compose exec -T db psql -U pigura < internal/models/schema.sql
```

Run it twice. The second time, PostgreSQL only says that the table exists. `IF NOT EXISTS` does that.

## Try it

Open `psql` as in the last chapter, and look at your table with `\d users`. Then try to break its rules, one line at a time:

```sql
INSERT INTO users (email) VALUES ('dewi@mail.example');
INSERT INTO users (email) VALUES ('dewi@mail.example');
INSERT INTO users (email) VALUES (NULL);
INSERT INTO users (email) VALUES ('Budi@mail.example');
INSERT INTO users (id, email) VALUES (7, 'budi@mail.example');
```

Only the first one works. Read the messages of the others. Each one names the rule, for example `users_email_key`.

Read more: [data types](https://www.postgresql.org/docs/18/datatype.html), and [constraints](https://www.postgresql.org/docs/18/ddl-constraints.html).

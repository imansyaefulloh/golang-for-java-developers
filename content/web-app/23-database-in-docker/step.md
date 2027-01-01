---
title: A database in Docker
slug: database-in-docker
section: postgresql
summary: Start PostgreSQL with one command, and talk to it.
---

## What you build

Pigura forgets its users when it stops. In this section, you get a database that remembers them. You start PostgreSQL in Docker, and send it your first commands. The app doesn't use it yet.

## Build it

### Describe the database

You need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose. Then nothing else must be installed. Put this file into the folder of the project:

```yaml file=compose.yaml
```

- **`environment`** creates a user with this password, and a database with the same name. The password may be in the file, because the database only exists on your computer. A real one never belongs there.
- **`ports`** makes the database reachable at `localhost:5432`. Without `127.0.0.1`, other computers in your network could reach it too.
- **`volumes`** keeps the data outside of the container. You can delete the container, and the data stays.
- **`healthcheck`** asks every two seconds whether the database is ready.

### Start it

```bash
docker compose up -d --wait
```

`-d` runs it in the background, and `--wait` waits for the health check. The first time takes longer, because Docker downloads PostgreSQL.

If the port is already in use, choose another one, for example with `DB_PORT=5433 docker compose up -d --wait`.

### Talk to it

`psql` is PostgreSQL's command line, and is already in the container:

```bash
docker compose exec db psql -U pigura
```

Now you can write SQL. Every command ends with a semicolon:

```sql
SELECT version();
SELECT 6 * 7 AS answer;
```

Commands that start with `\` belong to `psql` itself. `\dt` lists the tables, of which there are none yet. `\q` leaves `psql`.

## Try it

1. Forget the semicolon. `psql` waits for the rest, and shows `pigura-#` instead of `pigura=#`. Type `;` to finish.
2. Stop the database with `docker compose down`, and start it again.
3. Look at the messages of the database with `docker compose logs db`.

Read more: [`psql`](https://www.postgresql.org/docs/18/app-psql.html).

# URL shortener

The finished app of the guided project in "Golang for Java Developers". It shortens URLs and stores them in PostgreSQL.

## Start it

You need Docker.

```bash
docker compose up --build
```

```bash
curl -i -d '{"url": "https://go.dev/doc"}' http://localhost:8080/api/links
```

Open the `shortUrl` from the answer in a browser. `http://localhost:8080/api/links/<code>` shows how often it was used.

`docker compose down` stops the app and keeps the links. With `--volumes`, it deletes them too.

## Settings

| Variable | Meaning | If missing |
|---|---|---|
| `DATABASE_URL` | Address of the database | The app doesn't start |
| `ADDR` | Where the app listens | `localhost:8080` |
| `BASE_URL` | Start of the short URLs | `http://localhost:8080` |

## Tests

```bash
go test ./...
```

The tests with a real database need `TEST_DATABASE_URL`, and are skipped without it. `./check.sh` tries the whole app with Docker, on port 8099 and with a database of its own.

## Don't put it on the internet

Anyone could use it to hide dangerous links behind your address. A public URL shortener needs accounts, limits and a way to block links.

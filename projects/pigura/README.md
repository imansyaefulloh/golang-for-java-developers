# Pigura

The photo gallery from "Build a web app" in "Golang for Java Developers", as it is after the last chapter that is written.

You need Go 1.27 or newer, and Docker with Compose. This starts the database, and then the app on <http://localhost:4000>:

```bash
docker compose up -d --wait
go run .
```

This runs its tests:

```bash
TEST_DATABASE_URL=postgres://pigura:pigura@localhost:5432/pigura go test ./...
```

Without the variable, the tests that need a database are skipped. They work in a place of their own, and never touch your data.

This uses the app in a browser, from the folder `web` of the repository. It needs port 4000, and leaves a few invented accounts in the database:

```bash
npm run e2e:pigura
```

Don't change the files here. They come from the chapters in `content/web-app`, and `../check-steps.sh --write` writes them again.

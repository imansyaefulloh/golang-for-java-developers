# Pigura

The photo gallery from "Build a web app" in "Golang for Java Developers", as it is after the last chapter.

You need Go 1.27 or newer, and Docker with Compose. This starts the database and a test mailbox, and then the app on <http://localhost:4000>:

```bash
docker compose up -d --wait
../pigura-styles.sh
go run .
```

The second line creates the styles with the image of the app. Without Go, `docker compose --profile app up -d --build` starts everything in containers.

The app never sends a real email without other settings. You find its emails at <http://localhost:8025>. Photos are in the folder `uploads`. `.env.example` lists all settings.

To connect accounts, start the provider to practice with, `go run ./cmd/provider`, and the app with `PRACTICE_PROVIDER=http://localhost:4001`.

`compose.production.yaml` and the folder `deploy` are for a server. Chapters 65 to 68 explain them.

This runs its tests:

```bash
export TEST_DATABASE_URL=postgres://pigura:pigura@localhost:5432/pigura
export TEST_SMTP_ADDRESS=localhost:1025 TEST_MAILPIT_URL=http://localhost:8025
go test ./...
```

Without the variables, the tests that need a database or a mailbox are skipped. Those with a database work in a place of their own, and never touch your data.

This uses the app in a browser, from the folder `web` of the repository. It needs the ports 4000 and 4001, and leaves a few invented accounts in the database, and emails in the test mailbox:

```bash
npm run e2e:pigura
```

Don't change the files here, except `.env` and `uploads`. They come from the chapters in `content/web-app`, and `../check-steps.sh --write` writes them again.

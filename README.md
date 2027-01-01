# Golang for Java Developers

A website that teaches Go to people who already know Java. Each lesson explains one topic and solves the same task in both languages, side by side. You can edit and run both versions in the browser and compare their output.

After the lessons, there are three guided projects that you follow on your own computer: a URL shortener in 8 steps, Pigura, a photo gallery with its own server, and Resi, a course about testing with bug hunts.

**Status:** all 28 lessons, the URL shortener, the photo gallery and the testing course with its 51 chapters are written. The site is at <https://golang-for-java-developers.imans.dev>, and it also runs on your own computer.

## Run it on your computer

You need Docker with Compose, and [gVisor](https://gvisor.dev/docs/user_guide/install/) added to Docker as `runsc`. Without gVisor, set `RUNNER_RUNTIME=runc` in `.env`. Do that only on your own computer, for code that you trust.

```bash
cp .env.example .env
docker compose -f compose.yaml -f compose.dev.yaml up --build --wait
```

Then open <http://127.0.0.1:3300>. Changes in `web/src` and `content` appear at once. After changing the server, packages or settings, repeat the second command. The first build takes a few minutes.

If a port is taken, set `WEB_PORT` or `API_PORT` in `.env`. To stop everything:

```bash
docker compose -f compose.yaml -f compose.dev.yaml down
```

### Lessons

Each folder in `content/lessons` is one lesson, with its text, both programs and their expected output. The [lesson guide](docs/lesson-guide.md) explains how to write one. This compiles and runs all of them:

```bash
cd server && go run ./cmd/lessoncheck ../content/lessons
```

### Guided projects

The steps of the URL shortener are in `content/project`, the chapters of the photo gallery in `content/web-app`, and those of the testing course in `content/testing`. The [lesson guide](docs/lesson-guide.md#chapters-of-the-web-app) explains the format of the chapters. The finished apps are in `projects`, with the Spring code that the texts show.

This follows the projects like a reader, and compiles and tests the code after every step. It needs Go 1.27:

```bash
projects/check-steps.sh
```

The name of a project, such as `projects/check-steps.sh pigura`, checks only that one. After a change to a chapter, `projects/check-steps.sh --write` updates `projects/pigura`, and `projects/resi`. With `TEST_DATABASE_URL`, both commands also run the tests that need PostgreSQL, and with `TEST_SMTP_ADDRESS` and `TEST_MAILPIT_URL` those that send emails to a test mailbox. [`projects/pigura/README.md`](projects/pigura/README.md) says how to start both, and how to test the app in a browser. `projects/check-production.sh` starts it as on a server, with nginx and a certificate of its own.

## Tests

The web app's tests need Node.js 24 or newer:

```bash
cd web && npm ci && npm run lint && npm run typecheck && npm test -- --run
```

The end-to-end tests use the running site in a real browser, and check its accessibility. `E2E_BASE_URL` points them at another address than <http://127.0.0.1:3300>:

```bash
cd web && npx playwright install chromium && npm run e2e
```

The server's tests need Go 1.27 and a JDK 21:

```bash
cd server && go test -race ./...
```

`tests/smoke.sh` sends real programs to the running api on port 3301, and needs `jq`. This attacks the sandbox in containers of its own, in about two minutes. [Decision 001](docs/decisions/001-sandbox.md) explains the protection and the risks that remain:

```bash
tests/sandbox/check.sh
```

### Bug hunts

Each section of the testing course ends with a hunt: readers write tests, and a command tries them on versions of the code with bugs. [`projects/resi-workshop/README.md`](projects/resi-workshop/README.md) says how to play. This checks that our solutions find every bug, and the one of hunt 15 only with `TEST_DATABASE_URL`:

```bash
cd projects/resi-workshop && go test ./hunt
```

## Production

The production setup runs the images behind a web server that you already have. It needs gVisor and the settings from `.env.example`. [Deployment](docs/deployment.md) describes all of it.

## Documentation

- [Intent](docs/intent/golang-for-java-developers.md): why this project exists
- [Spec](docs/SPEC.md): what is being built, and the rules it follows
- [Spec of the web app course](docs/SPEC-web-app.md): the sections and chapters of the photo gallery
- [Spec of the testing course](docs/SPEC-testing.md): its sections, chapters and bug hunts
- [Deployment](docs/deployment.md): how the site gets onto the server, and what to do there
- [Plan](docs/tasks/plan.md) and [tasks](docs/tasks/todo.md): the order of the work, and what is done

## Branches

Each task gets a `feature/` branch from `dev` and is merged back into `dev` when it is done. Merging `dev` into `main` releases the site, once deployment is switched on.

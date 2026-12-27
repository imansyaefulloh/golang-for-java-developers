# Golang for Java Developers

A website that teaches Go to people who already know Java. Each lesson explains one topic and solves the same task in both languages, side by side. You can edit and run both versions in the browser and compare their output.

**Status:** in development. Java and Go programs run through the api. There are no lessons or pages yet.

## Run it on your computer

You need Docker with Compose, and [gVisor](https://gvisor.dev/docs/user_guide/install/) added to Docker as `runsc`. Without gVisor, set `RUNNER_RUNTIME=runc` in `.env`. Do that only on your own computer, for code that you trust.

```bash
cp .env.example .env
docker compose -f compose.yaml -f compose.dev.yaml up --build --wait
tests/smoke.sh
```

The api answers on `http://127.0.0.1:3301`. To stop everything:

```bash
docker compose -f compose.yaml -f compose.dev.yaml down
```

## Tests

The server's tests need Go 1.27 and a JDK 21:

```bash
cd server && go test -race ./...
```

`tests/smoke.sh` sends real programs to the running api, and needs `jq`. This attacks the sandbox in containers of its own, in about two minutes. [Decision 001](docs/decisions/001-sandbox.md) explains the protection and the risks that remain:

```bash
tests/sandbox/check.sh
```

## Documentation

- [Intent](docs/intent/golang-for-java-developers.md): why this project exists
- [Spec](docs/SPEC.md): what is being built, and the rules it follows
- [Plan](docs/tasks/plan.md) and [tasks](docs/tasks/todo.md): the order of the work, and what is done

## Branches

Each task gets a `feature/` branch from `dev` and is merged back into `dev` when it is done. Merging `dev` into `main` releases the site, once deployment is switched on.

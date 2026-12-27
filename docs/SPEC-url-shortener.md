# Spec: URL shortener, the guided project (M3)

**Status:** approved by the owner on 2026-12-27. The rules of the [main spec](SPEC.md) apply here too, and this document only adds to them.

## Objective

After the 28 lessons, the reader builds one real Go service in eight steps: an API that shortens URLs and stores them in PostgreSQL. It is done when the owner has built and run it by following the steps.

The reader knows the lessons and has worked with web services and SQL in Java. New here is how the pieces fit together in Go: folders, a database, tests, configuration and a clean shutdown.

## The app

| Request | Success | Errors |
|---|---|---|
| `POST /api/links` with `{"url": "https://go.dev/doc"}` | `201` with `{"code": "k3X9aQz", "shortUrl": "http://localhost:8080/k3X9aQz", "url": "https://go.dev/doc"}`, and the header `Location` | `400` for broken JSON, `413` above 8 KB, `422` for a URL that isn't allowed |
| `GET /{code}` | `302` to the URL. The visit is counted | `404` |
| `GET /api/links/{code}` | `200` with the link, `createdAt` and `visits` | `404` |
| `GET /healthz` | `200` if the database answers | `503` |

- **Errors** use `application/problem+json`, like the site's own API.
- **URLs** must start with `http` or `https`, name a host, and have at most 2,048 characters.
- **Codes** have 7 characters from `a–z`, `A–Z` and `0–9`, chosen with `crypto/rand`. If a code is already taken, the app tries again, at most 5 times.
- **The same URL twice** gives two codes. That's simpler, and each link keeps its own count.
- **`302` instead of `301`,** because browsers remember a `301` and later visits would not be counted.

### Database

```sql
CREATE TABLE links (
    code       text        PRIMARY KEY,
    url        text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    visits     bigint      NOT NULL DEFAULT 0
);
```

The app creates the table at the start with `CREATE TABLE IF NOT EXISTS`, from an embedded SQL file. A tool for migrations would be one more thing to learn, and one table doesn't need it. The text names the usual tools.

### Technology

- Go's standard library for HTTP, JSON, logs and tests.
- `github.com/jackc/pgx/v5` with its `pgxpool`, as the only direct dependency.
- PostgreSQL 18 from the official image, with its data in a named volume.
- Settings from environment variables: `DATABASE_URL`, `ADDR` and `BASE_URL`.

### Layout

```
projects/url-shortener/
  main.go                 settings, start and shutdown
  internal/link/          codes, checking URLs, and the Store interface
  internal/memory/        a Store in memory, for steps 3 and 4 and the tests
  internal/postgres/      the Store that uses the database
  internal/web/           routes and handlers
  Dockerfile, compose.yaml, README.md
projects/url-shortener-spring/   the Spring code that the steps show. CI compiles it
```

It is a Go module of its own, so the site's server doesn't get its dependencies.

## The eight steps

| Step | The reader builds | Java next to it | Run button |
|---|---|---|---|
| 1. Project setup and layout | A module, a folder structure, and a server that says hello | Maven project | no |
| 2. Generating short codes | `NewCode`, with letters and digits from `crypto/rand` | `SecureRandom` | yes |
| 3. Storage behind an interface | `Store`, and a version in memory with a mutex | A Spring Data repository | yes |
| 4. HTTP routes and JSON | The three routes for links, with the store in memory | A Spring `@RestController` | no |
| 5. PostgreSQL | The same interface with a database, and the health check | JDBC | no |
| 6. Validation and error responses | Checked URLs, and errors as problem+json | Bean Validation, `@ExceptionHandler` | yes, for checking URLs |
| 7. Tests | Table tests, handler tests with `httptest`, and a database test | JUnit, MockMvc | yes, for the table tests |
| 8. Docker Compose and a clean shutdown | A small image, Compose, and `signal.NotifyContext` | A Spring Boot image | no |

After each step, the program compiles and does something new that the reader can try with `curl`.

### On the site

- The project has its own section after the lessons, at `/project/<step>`. Steps have previous and next links and a "done" mark, like lessons.
- Without a Run button, a step uses one wide column: text and code blocks with a file name and a Copy button. Java stands in a block that can be opened, because Spring code can't run here and shouldn't take the space.
- With a Run button, a step uses the lesson page as it is.
- Texts are in `content/project/NN-name/step.md`. Code blocks name a file instead of repeating the code. Go files are always shown whole, so that readers can copy them. Spring code can be a part, between the comments `// region create` and `// endregion`:

  ````
  ```go file=internal/link/code.go
  ```
  ```java spring=LinkController.java region=create
  ```
  ````

  A missing file or region fails the build, so the text can't drift away from the code.

The project folder shows the finished app. If a file changes in a later step, its earlier version is in `content/project/NN-name/files/`. `projects/check-steps.sh` follows all steps like a reader, compiles after each one, and compares the result with the finished app.

## Testing

- **Unit tests** for codes, URLs and handlers, with the store in memory.
- **Database test:** the same tests run against both stores. The database part needs `TEST_DATABASE_URL`, and is skipped with a message if it is missing. CI sets it.
- **Whole app in CI:** `docker compose up`, shorten a URL, follow it, restart the app and the database, and follow it again.
- **Steps:** each step's code compiles, and steps with a Run button pass the lesson check.

## Boundaries

- **Always:** use parameters in SQL, limit the size of requests, and set time limits for the server and for queries.
- **Ask first:** any second dependency, and putting the app itself on the public server.
- **Never:** run this app on the VPS as part of the site. An open URL shortener attracts abuse, and the text says so.

## Success criteria

From the main spec:

- [x] `docker compose up` in `projects/url-shortener/` starts the app and its database.
- [x] A shortened URL redirects, and still does after a restart.
- [ ] The owner has built the app by following the steps.

In addition:

- [x] All eight steps are on the site, and each one's code compiles.
- [x] `docker compose stop` ends the app within 10 seconds, and running requests are finished.
- [x] The accessibility checks cover the project's pages.

## Not included

Accounts, own codes, expiry dates, statistics beyond a count, a web page for the shortener, caching, and rate limits. The last step suggests some of them as exercises.

## Answers from the owner

From 2026-12-27:

1. **Database access:** `pgx` directly.
2. **Java:** Spring, with the three rules below.
3. **Visit counts:** they stay.

### Rules for the Spring code

It stands in a block that can be opened, as above.

- It shows only the part that matches the Go code, in at most about 25 lines.
- It says that this code doesn't run on the site.
- It comes from a small Spring project in this repository, which CI compiles. Code that nobody compiles soon contains mistakes.

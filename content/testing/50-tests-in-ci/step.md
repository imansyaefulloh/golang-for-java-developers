---
title: Tests in CI
slug: tests-in-ci
section: whole-app
summary: Let a server run all tests after each push, and let it skip none of them.
---

## What you build

Tests that nobody runs find nothing. So a server should run them after each push. That is called continuous integration, or CI. This chapter uses GitHub Actions. Other services need the same steps in another form.

## Build it

```yaml file=.github/workflows/test.yml
```

- **`services`** starts PostgreSQL next to the tests. The steps wait until it answers. The password protects nothing, because this database lives for a minute.
- **`gofmt` and `go vet`** come first. They take seconds.
- **`-race`** looks for data races, which is worth it on a server that has time. It also needs a C compiler, and this machine has one.
- **`-shuffle=on`** changes the order, so tests that depend on each other are found. If it fails, the output has the number with which you can repeat the order.
- **The fuzz test** runs for ten seconds with new inputs. If it finds one, run it on your computer too, and commit the file that it writes.
- **`permissions`** allows the job only to read. It needs no more.

### Green, but empty

One danger remains. Suppose that somebody renames the variable `TEST_DATABASE_URL` in this file. Then nine tests are skipped, and everything is green. For years, nobody would test the SQL.

On your computer, skipping is friendly. In CI, it is a lie. GitHub sets the variable `CI`, so the helper can tell the difference:

```go file=shop/database_test.go change
```

### What about a test that fails only sometimes?

Don't let CI simply run it again until it passes. Chapter 31 shows how to find the reason. If you can't do it today, skip the test with a link to a ticket. Then everybody sees that it is missing.

## Try it

1. In a terminal without `TEST_DATABASE_URL`, run `CI=true go test ./shop`, and then the same without `CI`.
2. Put your project on GitHub, and push a mistake on purpose, on a branch. Look at how the failure is shown. A check that has never been red proves nothing, just like a test.

Read more: [PostgreSQL in GitHub Actions](https://docs.github.com/en/actions/tutorials/use-containerized-services/create-postgresql-service-containers).

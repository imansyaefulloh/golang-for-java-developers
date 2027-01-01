# Resi

The program from "Test a Go program" in "Golang for Java Developers", as it is after the last chapter that is written. You need Go 1.27 or newer. With `TEST_DATABASE_URL`, the tests that need PostgreSQL run too.

```bash
go test ./...
```

Don't change the files here. They come from the chapters in `content/testing`, and `../check-steps.sh --write resi` writes them again. The bug hunts are in [`../resi-workshop`](../resi-workshop/README.md).

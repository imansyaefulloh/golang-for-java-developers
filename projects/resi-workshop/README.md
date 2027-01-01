# Workshop for "Test a Go program"

Bug hunts for the course in "Golang for Java Developers". You need Go 1.27 or newer.

Each folder in `hunts` has a small, correct program. Write its tests in the same folder, in a file that ends in `_test.go`. Then let the command try them on versions with bugs:

```bash
go run ./hunt 1
```

It says which bugs your tests find. The bugs are in `bugs`, and our tests in `_solutions`. Look at them only afterwards.

This checks that every hunt can be solved:

```bash
go test ./hunt
```

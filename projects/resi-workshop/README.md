# Workshop for "Test a Go program"

Bug hunts and a courier for the course in "Golang for Java Developers". You need Go 1.27 or newer.

Each folder in `hunts` has a small, correct program. Write its tests in the same folder, in a file that ends in `_test.go`. Then let the command try them on versions with bugs:

```bash
go run ./hunt 1
```

It says which bugs your tests find. The bugs are in `bugs`, and our tests in `_solutions`. Look at them only afterwards.

This checks that every hunt can be solved:

```bash
go test ./hunt
```

## The courier

Since chapter 22, the course asks the computer of a made-up courier. This starts it, and prints its address and its key:

```bash
go run ./courier
```

With `-delay 300ms` it is slow, and with `-busy` it refuses every other request. It forgets its parcels at the end.

## The printer

Chapter 34 needs a label printer. This one writes each label into `labels.txt` in the folder where the app runs, and fails if `PRINTER_IS_EMPTY` is set:

```bash
go install ./printer
```

## Hunt 15 needs a database

Set `TEST_DATABASE_URL` to the address of a PostgreSQL database, as in chapter 35. Each test uses a schema of its own there, and removes it again.

---
title: Record real answers
slug: record-answers
section: recorded-answers
summary: Save what the real service says, instead of guessing it.
---

## What you build

In chapter 17, you wrote the courier's answer by hand, from its documentation. Documentation can be old, and people mistype. A better source is the courier itself. You ask it once, and save what it says.

## Build it

```go file=courier/recorded_test.go
```

- **`recorder`** is a `Transport`, as in chapter 19. It sits between the client and the network, passes everything on, and writes it down. The client doesn't notice.
- **The bodies** can be read only once. So the recorder reads them, and puts a new reader in their place.
- **`-record`** is a flag like `-update` in chapter 11. Without it, nothing is recorded, and nobody needs the courier.

Create the folder `courier/testdata/recorded`. Start the courier as in the last chapter, and record:

```bash
COURIER_URL=http://127.0.0.1:4010 COURIER_KEY=only-for-practice go test -run 'TestRecord$' -v ./courier -record
```

The file looks like this. Your dates and cookies are different:

```json file=courier/testdata/recorded/answers.json
```

Read it, as you read a golden file. **Don't commit it yet.** One line in it doesn't belong into a repository. Do you find it?

WireMock has a recorder, too:

```java java=RecorderTest.java region=record
```

### What to record

Few answers, one of each kind: a parcel, an unknown number, a refused label. Choose things that stay the same. The number `RSI409173267` is an example parcel of this courier and never moves. A new parcel would have another number each time.

## Try it

1. Run `go test ./courier` without the flag. `TestRecord` is skipped.
2. Stop the courier, and record again. The test fails, and the old file stays. Why is that important?

Read more: [`http.RoundTripper`](https://pkg.go.dev/net/http#RoundTripper).

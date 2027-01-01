---
title: Replay answers without secrets
slug: replay-answers
section: recorded-answers
summary: Test against real answers without the service, and keep keys out of the repository.
---

## What you build

The other half: a transport that gives the saved answers. And a check that no secret ever gets into the repository this way.

Did you find the line? It is `Set-Cookie`. With this session, somebody could act as your shop.

## Build it

```go file=courier/recorded_test.go change
```

- **`player`** gives one answer after the other. It also compares the request. If the client sends something else than before, the saved answer doesn't fit, and the test says so.
- **Unused answers** are reported at the end. Otherwise a client that stops too early would pass.
- **`recordedClient`** records with `-record`, and plays without. So the same test does both, and there is no second list of requests.

### Secrets

The request's headers were never saved, because they contain the key. For the answers, `safe` keeps two headers that it knows. The other way, to remove what looks secret, is weaker: the next version of the courier may have a new header, and nobody thinks of it.

`TestRecordingsHaveNoSecrets` is the second line of defence. Run it with your old file, and it fails:

```
testdata/recorded/answers.json contains "cookie"
testdata/recorded/answers.json contains "session"
```

Now record again with the courier:

```bash
COURIER_URL=http://127.0.0.1:4010 COURIER_KEY=only-for-practice go test -run TestRecordedAnswers ./courier -record
```

```json file=courier/testdata/recorded/answers.json change
```

Answers of real services also contain names, addresses and phone numbers. Record only with invented customers. If a secret was ever committed, deleting the file isn't enough, because Git keeps the old version. Then the key must be replaced.

### Which one to use when

- **A handler in the test** is good for errors, and for answers that you design. But you may be wrong about the service.
- **Recorded answers** show what the service really says. But they get old, and they can't tell a story.
- **A fake** is good for code that uses the client. But it needs contract tests.

Record again from time to time, and read the differences in Git. That is how you notice that a service changed.

## Try it

1. Change `/v1/parcels/` to `/v2/parcels/` in `Track`. The player names both requests. Undo it.
2. In the recording, change `"on the way"` to `"lost"`. Which tests notice it? Undo it.

Read more: [removing sensitive data from a repository](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository).

## Bug hunt

The package `clean` removes secrets before something is saved. `Header` returns a copy of some headers in which no value of `Authorization`, `Cookie` and `Set-Cookie` can be read. `Address` does the same for the parameter `key` of an address. Everything else stays, and the original headers don't change.

The code is in `hunts/09-recorded-answers`, with four bugs. In `projects/resi-workshop`, run:

```bash
go run ./hunt 9
```

The description doesn't say whether a secret is removed or replaced. So don't expect one of them.

```go solution=09-recorded-answers/clean_test.go
```

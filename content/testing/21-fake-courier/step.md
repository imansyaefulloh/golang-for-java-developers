---
title: A courier that remembers
slug: fake-courier
section: stand-ins
summary: Write a fake, and use it to tell a whole story in one test.
---

## What you build

A stub gives one answer. But the interesting part of a parcel is its way: announced, on the way, delivered. With stubs, you would prepare each answer by hand. A **fake** is a small courier that remembers its parcels.

## Build it

```go file=courier/couriertest/courier.go
```

- **The package** is named after the one that it replaces, with `test` at the end, like `httptest`. It isn't in a file with `_test.go`, because other packages need it in their tests.
- **`Create` and `Track`** have the same form as the client's methods. So the fake fits wherever an interface asks for them.
- **`Move`** exists only here. In reality, a driver moves the parcel. In a test, you do it.
- **`Track` copies the events.** A slice shares its memory. Without `slices.Clone`, a test that sorts its answer would change the courier, too.
- **The mutex** is there because tests may use the fake from several goroutines.

Now a test can tell a story:

```go file=notice/story_test.go
```

You don't see which calls the service makes. You see what happens to a parcel, and what its customer hears.

### When is a fake worth it?

It costs more than a stub: this one has about 90 lines. It pays off if many tests need the same neighbour, and if the neighbour **remembers** something. For a single error, a stub is still better, as in the last chapter.

A fake also has a danger. It may be wrong, and then your tests check your code against a courier that doesn't exist. This one **is** wrong in one point. The next chapter finds it.

## Try it

1. Run `go test ./...`.
2. Remove the check `s.told[number] == p.Status` in `notice.go`. The story fails with one message too many. Undo it.
3. Create a label with 50 kg in the story. What should happen, and what does?

Read more: [Know your test doubles, from Google](https://testing.googleblog.com/2013/07/testing-on-toilet-know-your-test-doubles.html).

---
title: Check what was sent
slug: check-requests
section: client
summary: Look at the request too, because the courier will.
---

## What you build

Two things: the client sends a key and can announce new parcels, and the tests check the requests.

## Build it

Both methods now share `send`, which adds the key and handles JSON:

```go file=courier/client.go change
```

`address(l.From)` converts a `parcel.Address` into a type with other JSON names. Go allows it, because the fields are the same. So the package `parcel` doesn't need to know how a courier writes them.

```go file=courier/client_test.go change
```

- **Check what the courier cares about:** method, path, key and body. Other headers, such as `User-Agent`, are none of this test's business.
- **The body** is compared as decoded JSON. So the order of the fields and the spaces don't matter.
- **The expected body** is written by hand. If the test created it with the client's own types, a wrong name would be wrong on both sides, and the test would pass.
- **`a/b?c`** isn't a tracking number. It shows that no input can change the path. Without `url.PathEscape`, the client would ask for something else.

### Errorf, not Fatalf

A handler runs in another goroutine. There, `t.Fatal` is forbidden, because it ends only the goroutine that calls it. `t.Errorf` is fine. So `checkRequest` reports problems, and the handler still answers.

## Try it

1. Remove `"Bearer "+` from `send`, and run the tests. Each test with `checkRequest` fails.
2. Swap `l.From` and `l.To`. Which test notices it? In production, all parcels would go back to the shop. Undo both.
3. Change the JSON name `grams` to `weight`. The Go code is still correct, and only the written-out body disagrees. Undo it.

Read more: [`testing.T.FailNow`](https://pkg.go.dev/testing#T.FailNow).

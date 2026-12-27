---
title: "JSON"
slug: json
section: web-service
summary: Read an order from JSON, and write a receipt.
---

## The task

An order arrives as JSON. Add up the prices, and write a receipt, again as JSON.

## How Go does it

Java has no JSON support in its standard library. Real projects use a library such as Jackson or Gson. This site offers only the standard library, so the Java program searches the text with regular expressions. That's enough to compare the output, but don't copy it.

In Go, JSON is part of the standard library. You describe the data as structs, and the package does the rest:

- `json.Unmarshal` reads JSON into a variable. It needs a pointer, because it changes the variable.
- `json.Marshal` turns a value into JSON, as a slice of bytes.

The text after a field's type is a **struct tag**. It plays the role of an annotation such as `@JsonProperty`, and gives the name in the JSON. You need it here because the package uses only exported fields, and these start with a capital letter.

`omitzero` leaves out a field that has its zero value. The receipt has no note, so the output doesn't mention one.

What if the JSON doesn't match the struct?

- Unknown names are ignored.
- Missing names leave the field as it is, which usually means the zero value.
- A value of the wrong type is an error.

The program imports `encoding/json/v2`, which is new in Go 1.27. Most existing code imports `encoding/json`. Both have `Marshal` and `Unmarshal`, but `MarshalIndent`, `NewEncoder` and `NewDecoder` exist only in the old one. The new version is stricter: for example, it distinguishes `"Name"` from `"name"`, and refuses an object that has the same name twice.

## Watch out for

- **Lowercase fields don't take part.** Without a tag, they are silently skipped. With a tag, `encoding/json/v2` returns an error, and the old version skips them, too.
- **A missing number looks like 0.** If you must know the difference, use a pointer such as `*int`. It stays `nil` if the name is missing.
- **Tags are only text.** The compiler doesn't notice a mistake in them. The tool `go vet` finds many of them.
- **The old version writes a `nil` slice as `null`,** and the new one writes `[]`.
- **`omitempty` has changed.** You will see it in many older structs. The new version no longer leaves out `0` and `false` with it, so use `omitzero` for them.

## Try this

1. Remove the tag of `Total`. How does the receipt change?
2. In the input, write `"price": "4"` with quotes around the number. Read the error.
3. Set a `Note` in the receipt.

Read more: [the package `encoding/json/v2`](https://pkg.go.dev/encoding/json/v2) and [JSON and Go](https://go.dev/blog/json), which explains the older version.

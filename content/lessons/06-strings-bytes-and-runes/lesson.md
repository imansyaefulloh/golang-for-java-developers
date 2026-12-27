---
title: "Strings, bytes and runes"
slug: strings-bytes-and-runes
section: basics
summary: Count the characters on a café's sign, and see what a string contains.
---

## The task

A café's sign says "Café 🍰". Print how many bytes and characters that is, write it in capitals, and find its first word.

## How Go does it

A Go string is a sequence of **bytes** that can't be changed. Text in Go source code is UTF-8, where a character takes one to four bytes. So `len(sign)` counts bytes, not characters: `é` has two and `🍰` has four.

Java counts differently. Its strings consist of 16-bit units, so `"Café 🍰".length()` is 7, because the cake takes two units. Both languages surprise you here, only with different characters.

For a single character, Go has the type **`rune`**, another name for `int32`. It holds the number of the character in Unicode, like a code point in Java. You write one in single quotes, such as `'é'`.

`range` over a string gives one rune at a time:

```go
for i, r := range sign {
	fmt.Println(i, string(r))
}
```

`i` is the position of the rune's first byte, so it can jump by more than one.

Strings have no methods. The functions are in the package `strings`: `strings.ToUpper(sign)`, `strings.Contains(sign, "é")`, `strings.Split(sign, " ")`. To turn numbers into text and back, use the package `strconv`, or `fmt.Sprintf`.

`==` compares the contents. There is no `equals`, and a string is never `nil`.

To build a long text in a loop, use a `strings.Builder`, like a `StringBuilder` in Java.

## Watch out for

- **`sign[3]` is a byte, not a character.** Here it is `195`, the first half of `é`.
- **Cutting can split a character.** `sign[:4]` ends in the middle of `é`. Cut only at positions that come from `range` or from functions such as `strings.Index`.
- **`"Table " + 5` doesn't compile.** Go doesn't turn numbers into text for you. Use `fmt.Sprint("Table ", 5)` or `strconv.Itoa(5)`.

## Try this

1. Print `sign[3]`, and then `sign[:4]`. The site shows � for the broken character.
2. Print `i` and `string(r)` for every rune of the sign. Which numbers are missing?
3. Convert the sign with `letters := []rune(sign)`. Now `len(letters)` counts characters, and `string(letters[3])` is `é`.

Read more: [strings, bytes, runes and characters in Go](https://go.dev/blog/strings) and [the `strings` package](https://pkg.go.dev/strings).

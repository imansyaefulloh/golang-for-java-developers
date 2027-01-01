// Package phone is old code. Nobody knows who wrote it.
package phone

import "strings"

// Clean is used for every customer of the shop. Other programs rely on what it
// does today, so that must stay:
//
//   - Spaces, dots, dashes and brackets disappear: "(0812) 34-56" is the same as "08123456".
//   - A 0 at the start becomes +62, the code of Indonesia.
//   - A number that starts with 62 only gets its +.
//   - Any other number keeps its start, such as "+65" or "112".
//   - A text with a letter isn't a number. It comes back as it is.
func Clean(text string) string {
	if strings.ContainsFunc(text, isLetter) {
		return text
	}
	number := unwanted.Replace(text)
	if rest, found := strings.CutPrefix(number, "0"); found {
		return "+62" + rest
	}
	if strings.HasPrefix(number, "62") {
		return "+" + number
	}
	return number
}

var unwanted = strings.NewReplacer(" ", "", ".", "", "-", "", "(", "", ")", "")

func isLetter(c rune) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

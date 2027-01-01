package parcel_test

import (
	"testing"
	"unicode"

	"example.com/resi/parcel"
)

// Of all characters there are, only S and s can be the second letter of RSI.
func TestParseAcceptsOnlyItsLetters(t *testing.T) {
	for c := rune(0); c <= unicode.MaxRune; c++ {
		text := "R" + string(c) + "I123456782"
		_, err := parcel.Parse(text)
		if accepted, want := err == nil, c == 'S' || c == 's'; accepted != want {
			t.Errorf("Parse(%q): accepted %t, want %t", text, accepted, want)
		}
	}
}

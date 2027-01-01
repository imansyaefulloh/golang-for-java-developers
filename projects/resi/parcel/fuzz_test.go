package parcel_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

// An address that is written and read again stays the same.
func FuzzReadAddress(f *testing.F) {
	f.Add("Sari Dewi\nJalan Kenanga 5\nYogyakarta")
	f.Add("\n  Zoë \r\n\n Café 1 ")
	f.Fuzz(func(t *testing.T, text string) {
		address, err := parcel.ReadAddress(text)
		if err != nil {
			return // Not every text is an address.
		}
		again, err := parcel.ReadAddress(address.Name + "\n" + strings.Join(address.Lines, "\n"))
		if err != nil {
			t.Fatalf("%+v can't be read again: %v", address, err)
		}
		if diff := cmp.Diff(address, again); diff != "" {
			t.Errorf("the address changed (-first +second):\n%s", diff)
		}
	})
}

// No name makes a label wider than the paper, or damages a character.
func FuzzLabelText(f *testing.F) {
	f.Add("Sari Dewi")
	f.Add("Perpustakaan Daérah Kabupaten Gunungkidul")
	f.Fuzz(func(t *testing.T, name string) {
		if strings.Contains(name, "\n") || !utf8.ValidString(name) {
			return // ReadAddress returns no such names from a normal text.
		}
		label := newLabel(func(l *parcel.Label) { l.To.Name = name })
		text := label.Text()
		if !utf8.ValidString(text) {
			t.Errorf("the label has a damaged character:\n%q", text)
		}
		for line := range strings.Lines(text) {
			if n := utf8.RuneCountInString(strings.TrimSuffix(line, "\n")); n > 32 {
				t.Errorf("a line has %d characters, want at most 32: %q", n, line)
			}
		}
	})
}

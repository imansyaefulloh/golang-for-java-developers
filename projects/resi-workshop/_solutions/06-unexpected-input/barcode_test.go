package barcode

import (
	"slices"
	"testing"
)

func FuzzPack(f *testing.F) {
	f.Add("RSI123456782", "Sari Dewi")
	f.Add("", "")
	f.Add(`a;b`, `c\`)
	f.Add(`\;`, `;\`)
	f.Fuzz(func(t *testing.T, a, b string) {
		want := []string{a, b}
		text := Pack(want)
		got, err := Unpack(text)
		if err != nil {
			t.Fatalf("Unpack(%q) returned an error: %v", text, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("Unpack(Pack(%q)) = %q", want, got)
		}
	})
}

func FuzzUnpack(f *testing.F) {
	for _, text := range []string{"", ";", `\`, `a\`, `"`, "a;b"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		Unpack(text) // Must not panic. The result can be anything.
	})
}

func TestNoFields(t *testing.T) {
	if got, err := Unpack(Pack(nil)); err != nil || len(got) != 0 {
		t.Errorf("no fields came back as %q, error %v", got, err)
	}
}

package phone

import "testing"

func TestClean(t *testing.T) {
	for text, want := range map[string]string{
		"081234567890":             "+6281234567890",
		"(0812) 34.56-7890":        "+6281234567890",
		"0812 3000 7000":           "+6281230007000",
		"6281234567890":            "+6281234567890",
		"+62 812 3456 7890":        "+6281234567890",
		"+65 6123 4567":            "+6561234567",
		"112":                      "112",
		"call my sister - please.": "call my sister - please.",
		"0812 Budi":                "0812 Budi",
		"":                         "",
	} {
		if got := Clean(text); got != want {
			t.Errorf("Clean(%q) = %q, want %q", text, got, want)
		}
	}
}

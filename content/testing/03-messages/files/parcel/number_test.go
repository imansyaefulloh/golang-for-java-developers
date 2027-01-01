package parcel

import "testing"

func TestParse(t *testing.T) {
	text := "rsi 1234 5678 2"
	got, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q) returned an error: %v", text, err)
	}
	if want := "RSI123456782"; got != want {
		t.Errorf("Parse(%q) = %q, want %q", text, got, want)
	}
}

func TestParseRefuses(t *testing.T) {
	text := "ABC123456782"
	got, err := Parse(text)
	if err == nil {
		t.Errorf("Parse(%q) = %q, want an error", text, got)
	}
}

package parcel_test

import (
	"testing"

	"example.com/resi/parcel"
)

func TestParse(t *testing.T) {
	const want = "RSI123456782"
	tests := []struct{ name, text string }{
		{"already clean", "RSI123456782"},
		{"spaces", "RSI 1234 5678 2"},
		{"spaces around it", " RSI123456782 "},
		{"lowercase letters", "rsi123456782"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parcel.Parse(test.text)
			if err != nil {
				t.Fatalf("Parse(%q) returned an error: %v",
					test.text, err)
			}
			if got != want {
				t.Errorf("Parse(%q) = %q, want %q",
					test.text, got, want)
			}
		})
	}
}

func TestParseRefuses(t *testing.T) {
	tests := []struct{ name, text string }{
		{"empty", ""},
		{"no RSI", "123456782"},
		{"one digit missing", "RSI12345678"},
		{"one digit too many", "RSI1234567820"},
		// Without the check for letters, its last digit would be right.
		{"a letter", "RSIx23456783"},
		{"wrong check digit", "RSI123456783"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parcel.Parse(test.text)
			if err == nil {
				t.Errorf("Parse(%q) = %q, want an error",
					test.text, got)
			}
		})
	}
}

package parcel

import "testing"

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
			got, err := Parse(test.text)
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
		{"wrong start", "ABC123456782"},
		{"too short", "RSI1234"},
		{"a letter", "RSI1234x6782"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.text)
			if err == nil {
				t.Errorf("Parse(%q) = %q, want an error",
					test.text, got)
			}
		})
	}
}

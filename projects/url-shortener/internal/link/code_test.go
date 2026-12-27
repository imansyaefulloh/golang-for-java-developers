package link

import (
	"strings"
	"testing"
)

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	used := map[rune]int{}
	for range 10_000 {
		code := NewCode()
		if len(code) != codeLength {
			t.Fatalf("NewCode() = %q, want %d characters", code, codeLength)
		}
		if seen[code] {
			t.Fatalf("NewCode() returned %q twice", code)
		}
		seen[code] = true
		for _, r := range code {
			used[r]++
		}
	}
	// Each character is expected about 1,129 times.
	for _, r := range letters {
		if used[r] < 900 || used[r] > 1360 {
			t.Errorf("%q was used %d times, want about 1129", r, used[r])
		}
		delete(used, r)
	}
	if len(used) > 0 {
		t.Errorf("unexpected characters: %v", used)
	}
}

func TestIsCode(t *testing.T) {
	for text, want := range map[string]bool{
		"k3X9aQz": true, "": false, "k3X9aQ": false, "k3X9aQz1": false, "k3X-aQz": false, "k3X9a\x00z": false, "k3X9aé": false,
	} {
		if got := IsCode(text); got != want {
			t.Errorf("IsCode(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestCheckURL(t *testing.T) {
	long := "https://go.dev/" + strings.Repeat("é", maxURLLength-15)
	tests := []struct {
		name, url, want string
	}{
		{"https", "https://go.dev/doc?q=1#top", ""},
		{"http with a port", "http://localhost:8080", ""},
		{"capital letters", "HTTPS://GO.DEV", ""},
		{"longest", long, ""},
		{"too long", long + "x", "url is longer than 2048 characters"},
		{"empty", "", "url is missing"},
		{"no scheme", "go.dev/doc", "url must start with http:// or https://"},
		{"script", "javascript:alert(1)", "url must start with http:// or https://"},
		{"no host", "https:///doc", "url has no host"},
		{"only a port", "https://:80", "url has no host"},
		{"line break", "https://go.dev/\r\nSet-Cookie: a=b", "url can't be read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if err := CheckURL(tt.url); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("CheckURL(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

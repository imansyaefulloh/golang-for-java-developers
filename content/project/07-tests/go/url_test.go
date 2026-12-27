package link

import "testing"

func TestCheckURL(t *testing.T) {
	tests := []struct {
		name, url, want string
	}{
		{"https", "https://go.dev/doc", ""},
		{"empty", "", "url is missing"},
		{"no scheme", "go.dev/doc", "url must start with http:// or https://"},
		{"script", "javascript:alert(1)", "url must start with http:// or https://"},
		{"no host", "https:///doc", "url has no host"},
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

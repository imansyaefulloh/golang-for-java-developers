package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFormsFromOtherSites(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	tests := []struct {
		method, header, value string
		status                int
	}{
		{"POST", "Sec-Fetch-Site", "same-origin", http.StatusOK},
		{"POST", "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		{"POST", "Sec-Fetch-Site", "same-site", http.StatusForbidden},
		{"POST", "Origin", "http://example.com", http.StatusOK},
		{"POST", "Origin", "https://evil.example", http.StatusForbidden},
		{"POST", "Origin", "null", http.StatusForbidden},
		{"GET", "Sec-Fetch-Site", "cross-site", http.StatusOK},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(tt.method, "/", nil) // to example.com
		r.Header.Set(tt.header, tt.value)
		w := httptest.NewRecorder()
		sameOrigin(ok).ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Errorf("%s with %s %s: status %d, want %d", tt.method, tt.header, tt.value, w.Code, tt.status)
		}
	}
}

func TestSignInFromAnotherSite(t *testing.T) {
	r := httptest.NewRequest("POST", "/sign-in", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	newApp().Routes().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("status %d, want %d", w.Code, http.StatusForbidden)
	}
}

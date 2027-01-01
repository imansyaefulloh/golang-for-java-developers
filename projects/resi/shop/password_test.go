package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequirePassword(t *testing.T) {
	t.Parallel()
	page := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	for name, test := range map[string]struct {
		prepare func(*http.Request)
		want    int
	}{
		"right":       {func(r *http.Request) { r.SetBasicAuth("shop", "secret") }, http.StatusTeapot},
		"other name":  {func(r *http.Request) { r.SetBasicAuth("sari", "secret") }, http.StatusTeapot},
		"wrong":       {func(r *http.Request) { r.SetBasicAuth("shop", "Secret") }, http.StatusUnauthorized},
		"a part":      {func(r *http.Request) { r.SetBasicAuth("shop", "sec") }, http.StatusUnauthorized},
		"empty":       {func(r *http.Request) { r.SetBasicAuth("shop", "") }, http.StatusUnauthorized},
		"none":        {func(*http.Request) {}, http.StatusUnauthorized},
		"other field": {func(r *http.Request) { r.Header.Set("Authorization", "Bearer secret") }, http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest("GET", "/", nil)
			test.prepare(r)
			w := httptest.NewRecorder()
			requirePassword("secret", page).ServeHTTP(w, r)
			if w.Code != test.want {
				t.Errorf("status %d, want %d", w.Code, test.want)
			}
			// Without this field, a browser doesn't ask for the password.
			if asks := w.Header().Get("WWW-Authenticate") != ""; asks != (test.want == http.StatusUnauthorized) {
				t.Errorf("the browser asks for a password: %t", asks)
			}
		})
	}
}

// Every address needs the password, and even those that don't exist.
func TestEveryPageIsProtected(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	for _, test := range []struct{ method, path string }{
		{"GET", "/"},
		{"POST", "/parcels"},
		{"GET", "/parcels/RSI123456782"},
		{"POST", "/parcels/RSI123456782/print"},
		{"GET", "/late"},
		{"GET", "/a/new/page"},
	} {
		w := httptest.NewRecorder()
		a.routes().ServeHTTP(w, httptest.NewRequest(test.method, test.path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a password: status %d, want %d", test.method, test.path, w.Code, http.StatusUnauthorized)
		}
	}
}

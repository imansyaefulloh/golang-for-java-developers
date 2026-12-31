package handlers

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"example.com/pigura/static"
)

func TestStaticFiles(t *testing.T) {
	tests := []struct {
		path         string
		status       int
		kind, copies string
	}{
		{static.Path("icon.svg"), http.StatusOK, "image/svg+xml", "public, max-age=31536000, immutable"},
		{"/static/icon.svg", http.StatusOK, "image/svg+xml", "no-cache"},
		{"/static/icon.svg?v=old", http.StatusOK, "image/svg+xml", "no-cache"},
		{"/static/nope.css", http.StatusNotFound, "text/plain; charset=utf-8", ""},
		{"/static/", http.StatusNotFound, "text/html; charset=utf-8", ""},
		{"/static/..%2Fstatic.go", http.StatusNotFound, "text/plain; charset=utf-8", ""},
	}
	for _, tt := range tests {
		w := send("GET", tt.path)
		h := w.Header()
		if w.Code != tt.status || h.Get("Content-Type") != tt.kind || h.Get("Cache-Control") != tt.copies {
			t.Errorf("%s: got %d and header %v", tt.path, w.Code, h)
		}
	}
}

func TestStaticFilesNeedNoSession(t *testing.T) {
	app := newApp(dewi)
	user := signIn(t, app, "dewi@mail.example")
	app.Sessions.(*fakeSessions).err = errors.New("no database")
	if w := open(app, static.Path("icon.svg"), user); w.Code != http.StatusOK || w.Header().Get("Cache-Control") == "no-store" {
		t.Errorf("got %d and header %v", w.Code, w.Header())
	}
}

func TestPagesUseOnlyOurFiles(t *testing.T) {
	for _, path := range []string{"/", "/sign-in", "/nope"} {
		w := send("GET", path)
		if policy := w.Header().Get("Content-Security-Policy"); !strings.Contains(policy, "default-src 'none'") {
			t.Errorf("%s: policy %q", path, policy)
		}
		body := w.Body.String()
		if strings.Contains(body, "<script") || strings.Contains(body, "<style") || !strings.Contains(body, `href="/static/app.css?v=`) {
			t.Errorf("%s: got %q", path, body)
		}
	}
}

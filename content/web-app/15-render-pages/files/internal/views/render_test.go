package views

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRender(t *testing.T) {
	Folder = t.TempDir()
	files := map[string]string{
		"good.html":   "<h1>{{.}}</h1>",
		"broken.html": "<h1>{{.}}</h1>{{.Photos}}",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(Folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"good.html", http.StatusNotFound, "<h1>Fish &amp; chips</h1>"},
		{"broken.html", http.StatusInternalServerError, "Something went wrong.\n"},
		{"missing.html", http.StatusInternalServerError, "Something went wrong.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Render(w, http.StatusNotFound, tt.name, "Fish & chips")
			if w.Code != tt.status || w.Body.String() != tt.body {
				t.Errorf("got %d %q, want %d %q", w.Code, w.Body, tt.status, tt.body)
			}
		})
	}
}

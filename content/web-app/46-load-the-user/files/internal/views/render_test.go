package views

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestRender(t *testing.T) {
	pages = must(load(fstest.MapFS{
		"layout.html": file(`<h1>{{template "content" .Data}}{{if .SignedIn}}!{{end}}</h1>`),
		"good.html":   file(`{{define "content"}}{{.}}{{end}}`),
		"broken.html": file(`{{define "content"}}{{.Photos}}{{end}}`),
	}))
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"good.html", http.StatusNotFound, "<h1>Fish &amp; chips!</h1>"},
		{"broken.html", http.StatusInternalServerError, "Something went wrong.\n"},
		{"missing.html", http.StatusInternalServerError, "Something went wrong.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Render(w, http.StatusNotFound, tt.name, Page{SignedIn: true, Data: "Fish & chips"})
			if w.Code != tt.status || w.Body.String() != tt.body {
				t.Errorf("got %d %q, want %d %q", w.Code, w.Body, tt.status, tt.body)
			}
		})
	}
}

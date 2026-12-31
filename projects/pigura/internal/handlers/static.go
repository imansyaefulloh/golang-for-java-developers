package handlers

import (
	"bytes"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"example.com/pigura/static"
)

func showStatic(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	file, ok := static.Files[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	if r.URL.Query().Get("v") == file.Version {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // one year
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(file.Content))
}

// onlyOwnFiles tells browsers to use nothing in our pages that comes from another site, and no scripts at all.
func onlyOwnFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

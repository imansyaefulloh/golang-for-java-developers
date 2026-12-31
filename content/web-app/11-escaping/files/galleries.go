package main

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// gallery is what the page of a gallery shows.
type gallery struct {
	Title  string
	Photos []string
}

// examples are here until the app has a database.
var examples = map[int64]gallery{
	1: {"A day at the sea", []string{"Boats in the harbor", "Fish & chips"}},
	2: {"Birthday", nil},
}

func showGallery(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	g, ok := examples[id]
	if err != nil || !ok {
		notFound(w, r)
		return
	}
	render(w, http.StatusOK, "gallery.html", g)
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

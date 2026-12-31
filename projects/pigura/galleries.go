package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func showGallery(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		notFound.ServeHTTP(w, r)
		return
	}
	body := fmt.Sprintf("<h1>Gallery %d</h1><p>There are no photos yet.</p>", id)
	page{http.StatusOK, body}.ServeHTTP(w, r)
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

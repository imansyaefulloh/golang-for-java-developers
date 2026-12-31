package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

func showGallery(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	g, ok := models.FindGallery(id)
	if err != nil || !ok {
		notFound(w, r)
		return
	}
	views.Render(w, http.StatusOK, "gallery.html", g)
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

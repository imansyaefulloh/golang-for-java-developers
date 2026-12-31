package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"example.com/pigura/internal/models"
)

// findGallery returns the gallery with the number in the address, or ErrNotFound.
func (a App) findGallery(r *http.Request) (models.Gallery, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return models.Gallery{}, models.ErrNotFound
	}
	return a.Galleries.Find(r.Context(), id)
}

func (a App) showGallery(w http.ResponseWriter, r *http.Request) error {
	g, err := a.findGallery(r)
	if err != nil {
		return err
	}
	if !g.Published {
		return models.ErrNotFound
	}
	render(w, r, http.StatusOK, "gallery.html", g)
	return nil
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

package handlers

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

// photoName returns the name of the photo in the address.
func photoName(r *http.Request) (string, error) {
	name := chi.URLParam(r, "name")
	if r.URL.RawPath == "" {
		return name, nil
	}
	name, err := url.PathUnescape(name) // In this case, chi leaves signs such as %28 as they are.
	if err != nil {
		return "", models.ErrNotFound
	}
	return name, nil
}

func (a App) showPhoto(w http.ResponseWriter, r *http.Request) error {
	g, err := a.findGallery(r)
	if err != nil {
		return err
	}
	if !g.VisibleTo(currentUser(r)) {
		return models.ErrNotFound
	}
	name, err := photoName(r)
	if err != nil {
		return err
	}
	file, err := a.Photos.Open(g.ID, name)
	if errors.Is(err, fs.ErrNotExist) {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", photos.Type(name))
	w.Header().Set("X-Content-Type-Options", "nosniff") // Browsers must not guess another type.
	if g.Published {
		w.Header().Set("Cache-Control", "no-cache") // Keep a copy, but ask each time whether it's still good.
	}
	http.ServeContent(w, r, "", info.ModTime(), file)
	return nil
}

func (a App) deletePhoto(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	name, err := photoName(r)
	if err != nil {
		return err
	}
	err = a.Photos.Delete(g.ID, name)
	if errors.Is(err, fs.ErrNotExist) {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	a.notify(w, "photo-deleted")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

// galleryForm is what the pages with the form of a gallery show.
type galleryForm struct {
	Gallery models.Gallery
	Problem string
}

func newGallery(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "new-gallery.html", galleryForm{})
}

func (a App) createGallery(w http.ResponseWriter, r *http.Request) error {
	if err := readForm(w, r); err != nil {
		return err
	}
	title := strings.TrimSpace(r.PostForm.Get("title"))
	if problem := models.TitleProblem(title); problem != "" {
		render(w, r, http.StatusUnprocessableEntity, "new-gallery.html", galleryForm{models.Gallery{Title: title}, problem})
		return nil
	}
	g, err := a.Galleries.Create(r.Context(), currentUser(r).ID, title)
	if err != nil {
		return err
	}
	a.notify(w, "gallery-created")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

func (a App) editGallery(w http.ResponseWriter, r *http.Request) error {
	g, err := a.findGallery(r)
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "edit-gallery.html", galleryForm{Gallery: g})
	return nil
}

func (a App) updateGallery(w http.ResponseWriter, r *http.Request) error {
	g, err := a.findGallery(r)
	if err != nil {
		return err
	}
	if err := readForm(w, r); err != nil {
		return err
	}
	g.Title = strings.TrimSpace(r.PostForm.Get("title"))
	if problem := models.TitleProblem(g.Title); problem != "" {
		render(w, r, http.StatusUnprocessableEntity, "edit-gallery.html", galleryForm{g, problem})
		return nil
	}
	if err := a.Galleries.Update(r.Context(), g); err != nil {
		return err
	}
	a.notify(w, "gallery-saved")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

// findGallery returns the gallery with the number in the address, or ErrNotFound.
func (a App) findGallery(r *http.Request) (models.Gallery, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return models.Gallery{}, models.ErrNotFound
	}
	return a.Galleries.Find(r.Context(), id)
}

// forOwner finds the gallery in the address, and calls f only for its owner.
func (a App) forOwner(f func(w http.ResponseWriter, r *http.Request, g models.Gallery) error) http.HandlerFunc {
	return handle(func(w http.ResponseWriter, r *http.Request) error {
		g, err := a.findGallery(r)
		if err != nil {
			return err
		}
		if !g.BelongsTo(currentUser(r)) {
			return models.ErrNotFound
		}
		return f(w, r, g)
	})
}

// galleryPage is what the page of a gallery shows.
type galleryPage struct {
	Gallery models.Gallery
	Mine    bool
	Photos  []photos.Photo
}

func (a App) showGallery(w http.ResponseWriter, r *http.Request) error {
	g, err := a.findGallery(r)
	if err != nil {
		return err
	}
	if !g.VisibleTo(currentUser(r)) {
		return models.ErrNotFound // It is a secret that this gallery exists.
	}
	photos, err := a.Photos.List(g.ID)
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "gallery.html", galleryPage{g, g.BelongsTo(currentUser(r)), photos})
	return nil
}

func (a App) listPublished(w http.ResponseWriter, r *http.Request) error {
	galleries, err := a.Galleries.Published(r.Context(), 50)
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "galleries.html", galleries)
	return nil
}

func (a App) listMine(w http.ResponseWriter, r *http.Request) error {
	galleries, err := a.Galleries.ByUser(r.Context(), currentUser(r).ID)
	if err != nil {
		return err
	}
	render(w, r, http.StatusOK, "your-galleries.html", galleries)
	return nil
}

// galleryForm is what the pages with the form of a gallery show.
type galleryForm struct {
	Gallery       models.Gallery
	Problem       string // with the title
	Photos        []photos.Photo
	PhotoProblem  string
	Address       string // of a photo on the web
	ImportProblem string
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
		render(w, r, http.StatusUnprocessableEntity, "new-gallery.html", galleryForm{Gallery: models.Gallery{Title: title}, Problem: problem})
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

func (a App) editGallery(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	return a.showForm(w, r, http.StatusOK, galleryForm{Gallery: g})
}

// showForm answers with the page for editing, and adds the photos.
func (a App) showForm(w http.ResponseWriter, r *http.Request, status int, form galleryForm) error {
	photos, err := a.Photos.List(form.Gallery.ID)
	if err != nil {
		return err
	}
	form.Photos = photos
	render(w, r, status, "edit-gallery.html", form)
	return nil
}

func (a App) updateGallery(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	if err := readForm(w, r); err != nil {
		return err
	}
	g.Title = strings.TrimSpace(r.PostForm.Get("title"))
	g.Published = r.PostForm.Get("published") == "yes"
	if problem := models.TitleProblem(g.Title); problem != "" {
		return a.showForm(w, r, http.StatusUnprocessableEntity, galleryForm{Gallery: g, Problem: problem})
	}
	if err := a.Galleries.Update(r.Context(), g); err != nil {
		return err
	}
	a.notify(w, "gallery-saved")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

// askBeforeDeleting shows a page, because a deleted gallery doesn't come back.
func (a App) askBeforeDeleting(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	render(w, r, http.StatusOK, "delete-gallery.html", g)
	return nil
}

func (a App) deleteGallery(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	if err := a.Galleries.Delete(r.Context(), g.ID); err != nil {
		return err
	}
	if err := a.Photos.DeleteAll(g.ID); err != nil {
		log.Print(err) // Nobody can see these files any more, so the visitor needn't know.
	}
	a.notify(w, "gallery-deleted")
	http.Redirect(w, r, "/account/galleries", http.StatusSeeOther)
	return nil
}

// noStore tells browsers not to keep a copy, because galleries can be private.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"example.com/pigura/internal/download"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

// importPhoto downloads a photo from the web.
func (a App) importPhoto(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	if err := readForm(w, r); err != nil {
		return err
	}
	address := strings.TrimSpace(r.PostForm.Get("address"))
	if err := a.saveFrom(r.Context(), g.ID, address); err != nil {
		problem := importProblem(address, err)
		if problem == "" {
			return err
		}
		log.Print(err)
		return a.showForm(w, r, http.StatusUnprocessableEntity, galleryForm{Gallery: g, Address: address, ImportProblem: problem})
	}
	a.notify(w, "photos-saved")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

// saveFrom saves the photo at this address.
func (a App) saveFrom(ctx context.Context, galleryID int64, address string) error {
	file, err := a.Downloads.Open(ctx, address)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = a.Photos.Save(galleryID, file)
	return err
}

// importProblem returns what the visitor may know about the error, or "" if it isn't their fault.
func importProblem(address string, err error) string {
	switch {
	case errors.Is(err, download.ErrFailed):
		return fmt.Sprintf("We can't load “%s”.", address) // Why is only for the log.
	case errors.Is(err, photos.ErrType):
		return fmt.Sprintf("“%s” isn't a photo. Use JPEG, PNG, GIF or WebP.", address)
	case errors.Is(err, photos.ErrTooBig):
		return fmt.Sprintf("“%s” is larger than %d MB.", address, photos.MaxSize>>20)
	}
	return ""
}

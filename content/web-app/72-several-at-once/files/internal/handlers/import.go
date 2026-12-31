package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"example.com/pigura/internal/download"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

const (
	maxImports = 10               // addresses in one form
	atOnce     = 3                // downloads at the same time
	importTime = 45 * time.Second // for all together
)

// importPhotos downloads all photos of the form, or none.
func (a App) importPhotos(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	if err := readForm(w, r); err != nil {
		return err
	}
	text := r.PostForm.Get("addresses")
	refuse := func(problem string) error {
		return a.showForm(w, r, http.StatusUnprocessableEntity, galleryForm{Gallery: g, Addresses: text, ImportProblem: problem})
	}
	addresses := strings.Fields(text)
	if len(addresses) == 0 || len(addresses) > maxImports {
		return refuse(fmt.Sprintf("Write 1 to %d addresses, each on its own line.", maxImports))
	}
	if err := a.saveAll(r.Context(), g.ID, addresses); err != nil {
		if failed, ok := errors.AsType[*importError](err); ok {
			if problem := importProblem(failed.address, failed.cause); problem != "" {
				log.Print(err)
				return refuse(problem)
			}
		}
		return err
	}
	a.notify(w, "photos-saved")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

// importError says which address has failed.
type importError struct {
	address string
	cause   error
}

func (e *importError) Error() string { return "import a photo: " + e.cause.Error() }
func (e *importError) Unwrap() error { return e.cause }

// saveAll saves the photos at these addresses. After the first error, it stops the others, and deletes what it has saved.
func (a App) saveAll(ctx context.Context, galleryID int64, addresses []string) error {
	ctx, cancel := context.WithTimeout(ctx, importTime)
	defer cancel()
	downloads, ctx := errgroup.WithContext(ctx)
	downloads.SetLimit(atOnce)
	saved := make([]string, len(addresses)) // Each download writes only to its own place.
	for i, address := range addresses {
		downloads.Go(func() error {
			name, err := a.saveFrom(ctx, galleryID, address)
			if err != nil {
				return &importError{address, err}
			}
			saved[i] = name
			return nil
		})
	}
	err := downloads.Wait()
	if err == nil {
		return nil
	}
	for _, name := range saved {
		if name != "" {
			err = errors.Join(err, a.Photos.Delete(galleryID, name))
		}
	}
	return err
}

// saveFrom saves the photo at this address, and returns its new name.
func (a App) saveFrom(ctx context.Context, galleryID int64, address string) (string, error) {
	file, err := a.Downloads.Open(ctx, address)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return a.Photos.Save(galleryID, file)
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

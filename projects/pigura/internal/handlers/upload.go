package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

// maxUpload is the size of all photos of one form together, in bytes.
const maxUpload = 100 << 20

// uploadTime is how long an upload may take. All other requests have only the ReadTimeout of the server.
const uploadTime = 15 * time.Minute

// uploadPhotos saves all photos of the form, or none.
func (a App) uploadPhotos(w http.ResponseWriter, r *http.Request, g models.Gallery) error {
	err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(uploadTime))
	if err != nil && !errors.Is(err, http.ErrNotSupported) { // The recorder of the tests has no time limits.
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	saved, problem, err := a.savePhotos(r, g.ID)
	if err != nil || problem != "" {
		for _, name := range saved {
			err = errors.Join(err, a.Photos.Delete(g.ID, name))
		}
	}
	if err != nil {
		return err
	}
	if problem != "" {
		// Many browsers show an answer only after they have sent everything.
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			return uploadError(err)
		}
		return a.showForm(w, r, http.StatusUnprocessableEntity, galleryForm{Gallery: g, PhotoProblem: problem})
	}
	a.notify(w, "photos-saved")
	http.Redirect(w, r, fmt.Sprintf("/galleries/%d/edit", g.ID), http.StatusSeeOther)
	return nil
}

// savePhotos reads one photo after the other. The problem is for the visitor.
func (a App) savePhotos(r *http.Request, galleryID int64) (saved []string, problem string, err error) {
	form, err := r.MultipartReader()
	if err != nil {
		return nil, "", uploadError(err)
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return saved, "", uploadError(err)
		}
		if part.FormName() != "photos" || part.FileName() == "" {
			continue // Without a chosen file, browsers send an empty one.
		}
		name, err := a.Photos.Save(galleryID, part)
		switch {
		case errors.Is(err, photos.ErrType):
			return saved, fmt.Sprintf("“%s” isn't a photo. Use JPEG, PNG, GIF or WebP.", part.FileName()), nil
		case errors.Is(err, photos.ErrTooBig):
			return saved, fmt.Sprintf("“%s” is larger than %d MB.", part.FileName(), photos.MaxSize>>20), nil
		case err != nil:
			return saved, "", uploadError(err)
		}
		saved = append(saved, name)
	}
	if len(saved) == 0 {
		return nil, "Choose at least one photo.", nil
	}
	return saved, "", nil
}

// uploadError finds out whether the visitor can do something about an error.
func uploadError(err error) error {
	if tooBig, ok := errors.AsType[*http.MaxBytesError](err); ok {
		message := fmt.Sprintf("Upload at most %d MB at once.", tooBig.Limit>>20)
		return &visitorError{http.StatusRequestEntityTooLarge, message, err}
	}
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return &visitorError{http.StatusRequestTimeout, "The upload took too long. Try fewer photos at once.", err}
	}
	if errors.Is(err, http.ErrNotMultipart) || errors.Is(err, http.ErrMissingBoundary) || errors.Is(err, io.ErrUnexpectedEOF) {
		return &visitorError{http.StatusBadRequest, "This form can't be read.", err}
	}
	return err
}

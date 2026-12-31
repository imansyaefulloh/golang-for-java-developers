package handlers

import (
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
)

// signInPage is what the page with the form shows.
type signInPage struct {
	Email string
	Wrong bool
}

func showSignIn(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "sign-in.html", signInPage{})
}

func (a App) signIn(w http.ResponseWriter, r *http.Request) error {
	email, password, err := readLogin(w, r)
	if err != nil {
		return err
	}
	user, err := a.Users.Authenticate(r.Context(), email, password)
	if errors.Is(err, models.ErrWrongLogin) {
		render(w, r, http.StatusUnprocessableEntity, "sign-in.html", signInPage{email, true})
		return nil
	}
	if err != nil {
		return err
	}
	return a.startSession(w, r, user)
}

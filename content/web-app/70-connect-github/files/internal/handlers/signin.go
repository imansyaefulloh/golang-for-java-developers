package handlers

import (
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
)

// signInPage is what the page with the form shows.
type signInPage struct {
	Email   string
	Wrong   bool
	Service string // "" if there is none to sign in with
}

func (a App) showSignIn(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "sign-in.html", signInPage{Service: a.serviceName()})
}

// serviceName returns the name of the service that users can connect, or "".
func (a App) serviceName() string {
	if a.OAuth == nil {
		return ""
	}
	return a.OAuth.Name
}

func (a App) signIn(w http.ResponseWriter, r *http.Request) error {
	email, password, err := readLogin(w, r)
	if err != nil {
		return err
	}
	user, err := a.Users.Authenticate(r.Context(), email, password)
	if errors.Is(err, models.ErrWrongLogin) {
		render(w, r, http.StatusUnprocessableEntity, "sign-in.html", signInPage{email, true, a.serviceName()})
		return nil
	}
	if err != nil {
		return err
	}
	return a.startSession(w, r, user)
}

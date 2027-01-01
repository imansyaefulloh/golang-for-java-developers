package handlers

import (
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

// signInPage is what the page with the form shows.
type signInPage struct {
	Email string
	Wrong bool
}

func showSignIn(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, "sign-in.html", signInPage{})
}

func (a App) signIn(w http.ResponseWriter, r *http.Request) {
	email, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	user, err := a.Users.Authenticate(r.Context(), email, password)
	if errors.Is(err, models.ErrWrongLogin) {
		views.Render(w, http.StatusUnprocessableEntity, "sign-in.html", signInPage{email, true})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "user", Value: user.Email, Path: "/"})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

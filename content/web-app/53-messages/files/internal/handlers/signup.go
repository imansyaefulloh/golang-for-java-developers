package handlers

import (
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
)

// signUpPage is what the page with the form shows.
type signUpPage struct {
	Email    string
	Problems map[string]string
}

func showSignUp(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "sign-up.html", signUpPage{})
}

func (a App) signUp(w http.ResponseWriter, r *http.Request) {
	email, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	form := models.SignUp{Email: email, Password: password}
	if problems := form.Check(); len(problems) > 0 {
		render(w, r, http.StatusUnprocessableEntity, "sign-up.html", signUpPage{form.Email, problems})
		return
	}
	user, err := a.Users.Create(r.Context(), form.Email, form.Password)
	if errors.Is(err, models.ErrEmailTaken) {
		problems := map[string]string{"email": "This email address already has an account."}
		render(w, r, http.StatusUnprocessableEntity, "sign-up.html", signUpPage{form.Email, problems})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	a.notify(w, "welcome")
	a.startSession(w, r, user)
}

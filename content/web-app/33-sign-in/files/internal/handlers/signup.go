package handlers

import (
	"net/http"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

// signUpPage is what the page with the form shows.
type signUpPage struct {
	Email    string
	Problems map[string]string
}

const signedUp page = "signed-up.html"

func showSignUp(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, "sign-up.html", signUpPage{})
}

func (a App) signUp(w http.ResponseWriter, r *http.Request) {
	email, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	form := models.SignUp{Email: email, Password: password}
	if problems := form.Check(); len(problems) > 0 {
		views.Render(w, http.StatusUnprocessableEntity, "sign-up.html", signUpPage{form.Email, problems})
		return
	}
	if _, err := a.Users.Create(r.Context(), form.Email, form.Password); err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, "/signed-up", http.StatusSeeOther)
}

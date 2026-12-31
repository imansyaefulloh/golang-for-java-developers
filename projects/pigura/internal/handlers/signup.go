package handlers

import (
	"log"
	"net/http"
	"strings"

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
	r.Body = http.MaxBytesReader(w, r.Body, 10_000)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "This form can't be read.", http.StatusBadRequest)
		return
	}
	form := models.SignUp{
		Email:    strings.TrimSpace(r.PostForm.Get("email")),
		Password: r.PostForm.Get("password"),
	}
	if problems := form.Check(); len(problems) > 0 {
		views.Render(w, http.StatusUnprocessableEntity, "sign-up.html", signUpPage{form.Email, problems})
		return
	}
	if err := a.Users.Add(form.Email); err != nil {
		log.Print(err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/signed-up", http.StatusSeeOther)
}

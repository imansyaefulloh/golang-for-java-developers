package handlers

import (
	"log"
	"net/http"

	"example.com/pigura/internal/views"
)

const signUpForm page = "sign-up.html"

func (a App) signUp(w http.ResponseWriter, r *http.Request) {
	email := r.PostFormValue("email")
	if err := a.Users.Add(email); err != nil {
		log.Print(err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	views.Render(w, http.StatusOK, "signed-up.html", email)
}

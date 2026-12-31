package handlers

import (
	"net/http"

	"example.com/pigura/internal/views"
)

const signUpForm page = "sign-up.html"

func signUp(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, "signed-up.html", r.PostFormValue("email"))
}

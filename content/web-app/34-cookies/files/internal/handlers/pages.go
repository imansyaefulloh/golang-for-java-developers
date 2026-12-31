package handlers

import (
	"net/http"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

// page is the name of a template that needs no data.
type page string

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, string(p), nil)
}

const contact page = "contact.html"

// showHome greets the visitor by the cookie. Don't trust it: chapter 38 replaces it.
func showHome(w http.ResponseWriter, r *http.Request) {
	email := ""
	if cookie, err := r.Cookie("user"); err == nil {
		email = cookie.Value
	}
	views.Render(w, http.StatusOK, "home.html", email)
}

func showQuestions(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, "questions.html", models.Questions())
}

// notFound shows the address, so that visitors can find a typing mistake.
func notFound(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusNotFound, "not-found.html", r.URL.Path)
}

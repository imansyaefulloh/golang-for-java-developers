package handlers

import (
	"net/http"

	"example.com/pigura/internal/models"
)

// page is the name of a template that needs no data.
type page string

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, string(p), nil)
}

const contact page = "contact.html"

func showHome(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "home.html", currentUser(r))
}

func showQuestions(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "questions.html", models.Questions())
}

// notFound shows the address, so that visitors can find a typing mistake.
func notFound(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusNotFound, "not-found.html", r.URL.Path)
}

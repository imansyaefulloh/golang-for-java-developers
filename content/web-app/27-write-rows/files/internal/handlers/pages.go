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

func (a App) showHome(w http.ResponseWriter, r *http.Request) {
	n, err := a.Users.Count(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	views.Render(w, http.StatusOK, "home.html", n)
}

func showQuestions(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusOK, "questions.html", models.Questions())
}

// notFound shows the address, so that visitors can find a typing mistake.
func notFound(w http.ResponseWriter, r *http.Request) {
	views.Render(w, http.StatusNotFound, "not-found.html", r.URL.Path)
}

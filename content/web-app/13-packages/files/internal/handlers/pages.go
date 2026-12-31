package handlers

import "net/http"

// page is the name of a template that needs no data.
type page string

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, string(p), nil)
}

const (
	home      page = "home.html"
	contact   page = "contact.html"
	questions page = "questions.html"
)

// notFound shows the address, so that visitors can find a typing mistake.
func notFound(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusNotFound, "not-found.html", r.URL.Path)
}

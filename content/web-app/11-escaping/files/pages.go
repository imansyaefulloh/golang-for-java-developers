package main

import (
	"fmt"
	"net/http"
)

// page is a handler that always answers with the same HTML.
type page struct {
	status int
	body   string
}

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(p.status)
	fmt.Fprint(w, p.body)
}

var (
	home      = page{http.StatusOK, "<h1>Pigura</h1><p>A home for your photos.</p>"}
	contact   = page{http.StatusOK, `Questions? Write to <a href="mailto:hello@pigura.example">hello@pigura.example</a>.`}
	questions = page{http.StatusOK, "<h1>Questions</h1><p>Is Pigura free? Yes. You run it yourself.</p>"}
)

// notFound shows the address, so that visitors can find a typing mistake.
func notFound(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusNotFound, "not-found.html", r.URL.Path)
}

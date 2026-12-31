package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// newRouter returns all routes of the app.
func newRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(logRequests, middleware.Recoverer, middleware.GetHead)
	r.NotFound(notFound.ServeHTTP)
	r.Get("/", home.ServeHTTP)
	r.Get("/contact", contact.ServeHTTP)
	r.Get("/questions", questions.ServeHTTP)
	r.Route("/galleries", func(r chi.Router) {
		r.Use(noStore)
		r.Get("/{id}", showGallery)
	})
	return r
}

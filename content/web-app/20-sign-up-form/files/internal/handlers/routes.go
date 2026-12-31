// Package handlers answers the requests of the browser.
package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Routes returns all routes of the app.
func Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(logRequests, middleware.Recoverer, middleware.GetHead)
	r.NotFound(notFound)
	r.Get("/", home.ServeHTTP)
	r.Get("/contact", contact.ServeHTTP)
	r.Get("/questions", showQuestions)
	r.Get("/sign-up", signUpForm.ServeHTTP)
	r.Post("/sign-up", signUp)
	r.Route("/galleries", func(r chi.Router) {
		r.Use(noStore)
		r.Get("/{id}", showGallery)
	})
	return r
}

// Package handlers answers the requests of the browser.
package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Routes returns all routes of the app.
func (a App) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(logRequests, middleware.Recoverer, middleware.GetHead, sameOrigin, a.loadUser)
	r.NotFound(notFound)
	r.Get("/", showHome)
	r.Get("/health", a.showHealth)
	r.Get("/contact", contact.ServeHTTP)
	r.Get("/questions", showQuestions)
	r.Get("/sign-up", showSignUp)
	r.Post("/sign-up", a.signUp)
	r.Get("/sign-in", showSignIn)
	r.Post("/sign-in", a.signIn)
	r.Post("/sign-out", a.signOut)
	r.With(noStore).Get("/account", showAccount)
	r.Route("/galleries", func(r chi.Router) {
		r.Use(noStore)
		r.Get("/{id}", showGallery)
	})
	return r
}

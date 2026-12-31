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
	r.Use(logRequests, middleware.Recoverer, middleware.GetHead)
	r.Get("/health", a.showHealth)
	r.Get("/static/{name}", showStatic)
	r.Mount("/", a.pages())
	return r
}

// pages returns the routes that know the user.
func (a App) pages() http.Handler {
	r := chi.NewRouter()
	r.Use(onlyOwnFiles, sameOrigin, a.loadUser)
	r.NotFound(notFound)
	r.Get("/", showHome)
	r.Get("/contact", contact.ServeHTTP)
	r.Get("/questions", showQuestions)
	r.Post("/sign-out", handle(a.signOut))
	r.With(noStore).Get("/reset-password", showNewPassword)
	r.With(noStore).Post("/reset-password", handle(a.changePassword))
	r.Group(func(r chi.Router) {
		r.Use(strangersOnly)
		r.Get("/sign-up", showSignUp)
		r.Post("/sign-up", handle(a.signUp))
		r.Get("/sign-in", a.showSignIn)
		r.Post("/sign-in", handle(a.signIn))
		r.Post("/sign-in/service", a.visitService(toSignIn))
		r.Get("/forgot-password", forgotPassword.ServeHTTP)
		r.Post("/forgot-password", handle(a.askForReset))
		r.Get("/reset-sent", resetSent.ServeHTTP)
	})
	r.Route("/account", func(r chi.Router) {
		r.Use(noStore, requireUser)
		r.Get("/", handle(a.showAccount))
		r.Get("/galleries", handle(a.listMine))
		r.Post("/sign-out-everywhere", handle(a.signOutEverywhere))
		r.Post("/connect", a.visitService(toConnect))
		r.Post("/disconnect", handle(a.disconnect))
	})
	r.With(noStore).Get("/oauth/callback", handle(a.comeBack))
	r.Route("/galleries", func(r chi.Router) {
		r.Use(noStore)
		r.Get("/", handle(a.listPublished))
		r.Get("/{id}", handle(a.showGallery))
		r.Get("/{id}/photos/{name}", handle(a.showPhoto))
		r.Group(func(r chi.Router) {
			r.Use(requireUser)
			r.Get("/new", newGallery)
			r.Post("/", handle(a.createGallery))
			r.Get("/{id}/edit", a.forOwner(a.editGallery))
			r.Post("/{id}", a.forOwner(a.updateGallery))
			r.Post("/{id}/photos", a.forOwner(a.uploadPhotos))
			r.Post("/{id}/import", a.forOwner(a.importPhotos))
			r.Post("/{id}/photos/{name}/delete", a.forOwner(a.deletePhoto))
			r.Get("/{id}/delete", a.forOwner(a.askBeforeDeleting))
			r.Post("/{id}/delete", a.forOwner(a.deleteGallery))
		})
	})
	return r
}

package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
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

	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", r))
}

package handlers

import (
	"crypto/rand"
	"errors"
	"log"
	"net/http"

	"example.com/pigura/internal/models"
)

// visitorError is a problem that the visitor may read about. The cause is only for the log.
type visitorError struct {
	status  int
	message string
	cause   error
}

func (e *visitorError) Error() string { return e.message }
func (e *visitorError) Unwrap() error { return e.cause }

// errorPage is what the page about an error shows.
type errorPage struct {
	Message string
	Number  string // empty if there is nothing to look for in the log
}

// handle turns a function that can fail into a handler. It decides what visitors read, and what goes to the log.
func handle(f func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := f(w, r)
		if err == nil {
			return
		}
		if errors.Is(err, models.ErrNotFound) {
			notFound(w, r)
			return
		}
		if problem, ok := errors.AsType[*visitorError](err); ok {
			log.Printf("%s: %v", problem.message, problem.cause)
			render(w, r, problem.status, "error.html", errorPage{Message: problem.message})
			return
		}
		number := rand.Text()[:8]
		log.Printf("error %s: %v", number, err)
		render(w, r, http.StatusInternalServerError, "error.html", errorPage{"Something went wrong.", number})
	}
}

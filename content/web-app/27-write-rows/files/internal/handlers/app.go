package handlers

import (
	"context"
	"log"
	"net/http"
)

// App has everything that the handlers need.
type App struct {
	DB    Database
	Users UserStore
}

// UserStore keeps the users.
type UserStore interface {
	Add(ctx context.Context, email string) error
	Count(ctx context.Context) (int, error)
}

// fail writes the details to the log, and tells the visitor only that something is wrong.
func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

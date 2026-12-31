package handlers

import (
	"context"
	"log"
	"net/http"

	"example.com/pigura/internal/models"
)

// App has everything that the handlers need.
type App struct {
	DB       Database
	Users    UserStore
	Sessions SessionStore
	// SecureCookies must be true on a server with HTTPS.
	SecureCookies bool
}

// UserStore keeps the users.
type UserStore interface {
	Create(ctx context.Context, email, password string) (models.User, error)
	Authenticate(ctx context.Context, email, password string) (models.User, error)
}

// SessionStore remembers who is signed in.
type SessionStore interface {
	Create(ctx context.Context, userID int64) (token string, err error)
	User(ctx context.Context, token string) (models.User, error)
	Delete(ctx context.Context, token string) error
	DeleteAll(ctx context.Context, userID int64) error
}

// fail writes the details to the log, and tells the visitor only that something is wrong.
func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

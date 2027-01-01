package handlers

import (
	"context"
	"log"
	"net/http"

	"example.com/pigura/internal/email"
	"example.com/pigura/internal/models"
)

// App has everything that the handlers need.
type App struct {
	DB       Database
	Users    UserStore
	Sessions SessionStore
	Resets   ResetStore
	Mailer   Mailer
	Jobs     *Jobs
	// BaseURL is the address of the app, for links in emails.
	BaseURL string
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

// ResetStore remembers who may choose a new password.
type ResetStore interface {
	Create(ctx context.Context, email string) (token string, err error)
	ChangePassword(ctx context.Context, token, password string) error
}

// Mailer sends emails.
type Mailer interface {
	Send(ctx context.Context, m email.Message) error
}

// fail writes the details to the log, and tells the visitor only that something is wrong.
func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

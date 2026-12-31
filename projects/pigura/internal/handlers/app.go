package handlers

import (
	"context"

	"example.com/pigura/internal/download"
	"example.com/pigura/internal/email"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/oauth"
	"example.com/pigura/internal/photos"
)

// App has everything that the handlers need.
type App struct {
	DB        Database
	Users     UserStore
	Sessions  SessionStore
	Resets    ResetStore
	Galleries GalleryStore
	Photos    photos.Store
	Downloads *download.Client
	Mailer    Mailer
	Jobs      *Jobs
	// OAuth is nil if users can't connect an account.
	OAuth       *oauth.Service
	Connections ConnectionStore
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

// GalleryStore keeps the galleries.
type GalleryStore interface {
	Create(ctx context.Context, userID int64, title string) (models.Gallery, error)
	Find(ctx context.Context, id int64) (models.Gallery, error)
	Update(ctx context.Context, g models.Gallery) error
	Delete(ctx context.Context, id int64) error
	ByUser(ctx context.Context, userID int64) ([]models.Gallery, error)
	Published(ctx context.Context, limit int) ([]models.Gallery, error)
}

// ConnectionStore remembers the accounts of our users at other services.
type ConnectionStore interface {
	Save(ctx context.Context, userID int64, service, accountID, name string) error
	User(ctx context.Context, service, accountID string) (models.User, error)
	Name(ctx context.Context, userID int64, service string) (string, error)
	Delete(ctx context.Context, userID int64, service string) error
}

// Mailer sends emails.
type Mailer interface {
	Send(ctx context.Context, m email.Message) error
}

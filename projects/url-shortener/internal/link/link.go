// Package link contains what the app knows about links. It knows nothing
// about HTTP or databases.
package link

import (
	"context"
	"errors"
	"time"
)

// Link is a short code and the URL that it stands for.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
	Visits    int64
}

var (
	ErrNotFound  = errors.New("link not found")
	ErrCodeTaken = errors.New("code is already taken")
)

// Store keeps links. All methods can be called at the same time.
type Store interface {
	// Add saves a new link. It returns ErrCodeTaken if the code exists.
	Add(ctx context.Context, code, url string) (Link, error)
	// Get returns a link, or ErrNotFound.
	Get(ctx context.Context, code string) (Link, error)
	// Visit counts a visit and returns the link, or ErrNotFound.
	Visit(ctx context.Context, code string) (Link, error)
	// Ping reports whether the store can be used.
	Ping(ctx context.Context) error
}

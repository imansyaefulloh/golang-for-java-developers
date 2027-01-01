package models

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Gallery is a gallery without its photos.
type Gallery struct {
	ID        int64
	UserID    int64 // the owner
	Title     string
	Published bool // Everybody may see it.
	CreatedAt time.Time
}

// BelongsTo reports whether this user is the owner. Nobody is nil.
func (g Gallery) BelongsTo(user *User) bool {
	return user != nil && g.UserID == user.ID
}

// VisibleTo reports whether this user may see the gallery.
func (g Gallery) VisibleTo(user *User) bool {
	return g.Published || g.BelongsTo(user)
}

// TitleProblem says what is wrong with the title of a gallery, or returns "".
func TitleProblem(title string) string {
	switch {
	case title == "":
		return "Enter a title."
	case utf8.RuneCountInString(title) > 100:
		return "Use at most 100 characters."
	case !utf8.ValidString(title) || strings.ContainsFunc(title, unicode.IsControl):
		return "This title contains characters that can't be shown."
	}
	return ""
}

// Galleries keeps the galleries in the database.
type Galleries struct {
	DB *pgxpool.Pool
}

// Create stores a new gallery, which only its owner can see.
func (s Galleries) Create(ctx context.Context, userID int64, title string) (Gallery, error) {
	rows, err := s.DB.Query(ctx, "INSERT INTO galleries (user_id, title) VALUES ($1, $2) RETURNING id, user_id, title, published, created_at", userID, title)
	if err != nil {
		return Gallery{}, fmt.Errorf("create a gallery: %w", err)
	}
	g, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Gallery])
	if err != nil {
		return Gallery{}, fmt.Errorf("create a gallery: %w", err)
	}
	return g, nil
}

// Find returns one gallery, or ErrNotFound.
func (s Galleries) Find(ctx context.Context, id int64) (Gallery, error) {
	rows, err := s.DB.Query(ctx, "SELECT id, user_id, title, published, created_at FROM galleries WHERE id = $1", id)
	if err != nil {
		return Gallery{}, fmt.Errorf("find a gallery: %w", err)
	}
	g, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Gallery])
	if errors.Is(err, pgx.ErrNoRows) {
		return Gallery{}, ErrNotFound
	}
	if err != nil {
		return Gallery{}, fmt.Errorf("find a gallery: %w", err)
	}
	return g, nil
}

// Update stores the title of a gallery, and whether it is published.
func (s Galleries) Update(ctx context.Context, g Gallery) error {
	done, err := s.DB.Exec(ctx, "UPDATE galleries SET title = $1, published = $2 WHERE id = $3", g.Title, g.Published, g.ID)
	if err != nil {
		return fmt.Errorf("change a gallery: %w", err)
	}
	if done.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ByUser returns all galleries of a user, the newest first.
func (s Galleries) ByUser(ctx context.Context, userID int64) ([]Gallery, error) {
	return s.list(ctx, "WHERE user_id = $1 ORDER BY id DESC", userID)
}

// Published returns the newest published galleries of all users.
func (s Galleries) Published(ctx context.Context, limit int) ([]Gallery, error) {
	return s.list(ctx, "WHERE published ORDER BY id DESC LIMIT $1", limit)
}

// list reads galleries. The condition is a part of the SQL, so it must never come from a visitor.
func (s Galleries) list(ctx context.Context, condition string, args ...any) ([]Gallery, error) {
	rows, err := s.DB.Query(ctx, "SELECT id, user_id, title, published, created_at FROM galleries "+condition, args...)
	if err != nil {
		return nil, fmt.Errorf("list galleries: %w", err)
	}
	galleries, err := pgx.CollectRows(rows, pgx.RowToStructByName[Gallery])
	if err != nil {
		return nil, fmt.Errorf("list galleries: %w", err)
	}
	return galleries, nil
}

// Delete removes a gallery. It is no error if there is none.
func (s Galleries) Delete(ctx context.Context, id int64) error {
	if _, err := s.DB.Exec(ctx, "DELETE FROM galleries WHERE id = $1", id); err != nil {
		return fmt.Errorf("delete a gallery: %w", err)
	}
	return nil
}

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

// Update stores the title of a gallery.
func (s Galleries) Update(ctx context.Context, g Gallery) error {
	done, err := s.DB.Exec(ctx, "UPDATE galleries SET title = $1 WHERE id = $2", g.Title, g.ID)
	if err != nil {
		return fmt.Errorf("change a gallery: %w", err)
	}
	if done.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

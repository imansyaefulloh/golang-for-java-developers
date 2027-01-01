package models

import (
	"context"
	"errors"
	"fmt"
	"time"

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

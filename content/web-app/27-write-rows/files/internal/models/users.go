package models

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Users keeps the users in the database.
type Users struct {
	DB *pgxpool.Pool
}

// Add stores a new user.
func (u Users) Add(ctx context.Context, email string) error {
	_, err := u.DB.Exec(ctx, "INSERT INTO users (email) VALUES ($1)", email)
	if err != nil {
		return fmt.Errorf("add a user: %w", err)
	}
	return nil
}

// Count returns the number of users.
func (u Users) Count(ctx context.Context) (int, error) {
	var n int
	if err := u.DB.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
		return 0, fmt.Errorf("count the users: %w", err)
	}
	return n, nil
}

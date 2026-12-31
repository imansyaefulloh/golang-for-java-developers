package models

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound means that there is no such row.
var ErrNotFound = errors.New("not found")

// User is somebody with an account.
type User struct {
	ID        int64
	Email     string
	CreatedAt time.Time
}

// Users keeps the users in the database.
type Users struct {
	DB *pgxpool.Pool
}

// Create stores a new user with the hash of the password.
func (u Users) Create(ctx context.Context, email, password string) (User, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	user := User{Email: email}
	err = u.DB.QueryRow(ctx, `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
		RETURNING id, created_at`, email, hash).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return User{}, fmt.Errorf("create a user: %w", err)
	}
	return user, nil
}

// Count returns the number of users.
func (u Users) Count(ctx context.Context) (int, error) {
	var n int
	if err := u.DB.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
		return 0, fmt.Errorf("count the users: %w", err)
	}
	return n, nil
}

// ByEmail returns one user, or ErrNotFound.
func (u Users) ByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := u.DB.QueryRow(ctx, "SELECT id, email, created_at FROM users WHERE email = $1", email).
		Scan(&user.ID, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find a user: %w", err)
	}
	return user, nil
}

// All returns every user, the newest first.
func (u Users) All(ctx context.Context) ([]User, error) {
	rows, err := u.DB.Query(ctx, "SELECT id, email, created_at FROM users ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("list the users: %w", err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if err != nil {
		return nil, fmt.Errorf("list the users: %w", err)
	}
	return users, nil
}

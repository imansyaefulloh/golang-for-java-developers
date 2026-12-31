package models

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionLife is how long somebody stays signed in.
const SessionLife = 30 * 24 * time.Hour

// Sessions remembers in the database who is signed in.
type Sessions struct {
	DB *pgxpool.Pool
}

// Create starts a session, and returns the token for the browser. It also deletes sessions that have ended.
func (s Sessions) Create(ctx context.Context, userID int64) (string, error) {
	if _, err := s.DB.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= now()"); err != nil {
		return "", fmt.Errorf("delete old sessions: %w", err)
	}
	token, hash := newToken()
	_, err := s.DB.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		hash, userID, time.Now().Add(SessionLife))
	if err != nil {
		return "", fmt.Errorf("create a session: %w", err)
	}
	return token, nil
}

// User returns the user of a session, or ErrNotFound if there is no such session or it has ended.
func (s Sessions) User(ctx context.Context, token string) (User, error) {
	var user User
	err := s.DB.QueryRow(ctx, `
		SELECT users.id, users.email, users.created_at
		FROM sessions JOIN users ON users.id = sessions.user_id
		WHERE sessions.token_hash = $1 AND sessions.expires_at > now()`, hashToken(token)).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find the user of a session: %w", err)
	}
	return user, nil
}

// Delete ends a session. It is no error if there is none.
func (s Sessions) Delete(ctx context.Context, token string) error {
	if _, err := s.DB.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", hashToken(token)); err != nil {
		return fmt.Errorf("delete a session: %w", err)
	}
	return nil
}

// DeleteAll ends all sessions of a user.
func (s Sessions) DeleteAll(ctx context.Context, userID int64) error {
	if _, err := s.DB.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
		return fmt.Errorf("delete the sessions of a user: %w", err)
	}
	return nil
}

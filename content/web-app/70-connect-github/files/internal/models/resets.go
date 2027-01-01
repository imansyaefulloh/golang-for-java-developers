package models

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ResetLife is how long somebody can use the link in the email.
const ResetLife = time.Hour

// Resets lets people choose a new password.
type Resets struct {
	DB *pgxpool.Pool
}

// Create returns a token for the user with this email address. An older one no longer works.
// It returns ErrNotFound if there is no such user, or if they got a token within the last minute.
func (s Resets) Create(ctx context.Context, email string) (string, error) {
	if !storable(email) {
		return "", ErrNotFound
	}
	token, hash := newToken()
	done, err := s.DB.Exec(ctx, `
		INSERT INTO password_resets (token_hash, user_id, expires_at)
		SELECT $1, id, $2 FROM users WHERE email = $3
		ON CONFLICT (user_id) DO UPDATE
		SET token_hash = excluded.token_hash, expires_at = excluded.expires_at
		WHERE password_resets.expires_at < excluded.expires_at - interval '1 minute'`,
		hash, time.Now().Add(ResetLife), email)
	if err != nil {
		return "", fmt.Errorf("create a password reset: %w", err)
	}
	if done.RowsAffected() == 0 {
		return "", ErrNotFound
	}
	return token, nil
}

// ChangePassword uses up the token, stores the new password, signs the user out everywhere, and disconnects their accounts.
// It returns ErrNotFound if the token is unknown, used or too old.
func (s Resets) ChangePassword(ctx context.Context, token, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var userID int64
		err := tx.QueryRow(ctx, `
			DELETE FROM password_resets WHERE token_hash = $1 AND expires_at > now()
			RETURNING user_id`, hashToken(token)).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE users SET password_hash = $1 WHERE id = $2", hash, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM connections WHERE user_id = $1", userID)
		return err
	})
	if err != nil {
		return fmt.Errorf("change a password: %w", err)
	}
	return nil
}

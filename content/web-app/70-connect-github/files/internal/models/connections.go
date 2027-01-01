package models

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrConnected means that the account belongs to another user already.
var ErrConnected = errors.New("account is connected to another user")

// Connections remembers which accounts at other services belong to our users.
type Connections struct {
	DB *pgxpool.Pool
}

// Save connects an account. A user has at most one per service, so it replaces an older one.
func (c Connections) Save(ctx context.Context, userID int64, service, accountID, name string) error {
	_, err := c.DB.Exec(ctx, `
		INSERT INTO connections (user_id, service, account_id, name) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, service) DO UPDATE SET account_id = excluded.account_id, name = excluded.name`,
		userID, service, accountID, name)
	if problem, ok := errors.AsType[*pgconn.PgError](err); ok && problem.ConstraintName == "connections_service_account_id_key" {
		return ErrConnected
	}
	if err != nil {
		return fmt.Errorf("connect an account: %w", err)
	}
	return nil
}

// User returns who has connected this account, or ErrNotFound.
func (c Connections) User(ctx context.Context, service, accountID string) (User, error) {
	var user User
	err := c.DB.QueryRow(ctx, `
		SELECT users.id, users.email, users.created_at
		FROM connections JOIN users ON users.id = connections.user_id
		WHERE connections.service = $1 AND connections.account_id = $2`, service, accountID).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find the user of an account: %w", err)
	}
	return user, nil
}

// Name returns the name of the connected account, or "" if there is none.
func (c Connections) Name(ctx context.Context, userID int64, service string) (string, error) {
	var name string
	err := c.DB.QueryRow(ctx, "SELECT name FROM connections WHERE user_id = $1 AND service = $2", userID, service).Scan(&name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("find a connection: %w", err)
	}
	return name, nil
}

// Delete disconnects an account. It is no error if there is none.
func (c Connections) Delete(ctx context.Context, userID int64, service string) error {
	if _, err := c.DB.Exec(ctx, "DELETE FROM connections WHERE user_id = $1 AND service = $2", userID, service); err != nil {
		return fmt.Errorf("delete a connection: %w", err)
	}
	return nil
}

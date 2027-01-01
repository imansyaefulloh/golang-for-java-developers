package models

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound means that there is no such row.
var ErrNotFound = errors.New("not found")

// ErrEmailTaken means that another user has this email address.
var ErrEmailTaken = errors.New("email address is taken")

// ErrWrongLogin means that the email address or the password is wrong.
var ErrWrongLogin = errors.New("wrong email address or password")

// nobodysHash is compared if there is no user, so that both cases take the same time.
const nobodysHash = "$2a$10$A0qCZ2z63cyJn5lawntvWuIrQvl.1RGOtA5ThMns77daiz8YQiwmG"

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
	if problem, ok := errors.AsType[*pgconn.PgError](err); ok && problem.ConstraintName == "users_email_key" {
		return User{}, ErrEmailTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("create a user: %w", err)
	}
	return user, nil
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

// storable reports whether PostgreSQL can keep this text. If it can't, no row contains it.
func storable(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

// Authenticate returns the user with this email address and password, or ErrWrongLogin.
func (u Users) Authenticate(ctx context.Context, email, password string) (User, error) {
	if !storable(email) {
		return User{}, ErrWrongLogin
	}
	user, hash := User{}, nobodysHash
	err := u.DB.QueryRow(ctx, "SELECT id, email, created_at, password_hash FROM users WHERE email = $1", email).
		Scan(&user.ID, &user.Email, &user.CreatedAt, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, fmt.Errorf("find a user to sign in: %w", err)
	}
	ok, err := CheckPassword(hash, password)
	if err != nil {
		return User{}, err
	}
	if !ok || user.ID == 0 {
		return User{}, ErrWrongLogin
	}
	return user, nil
}

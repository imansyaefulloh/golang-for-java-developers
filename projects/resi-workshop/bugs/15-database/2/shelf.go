// Package shelf knows which parcels wait in the shop for their customers.
package shelf

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrTaken means that a parcel is already on the shelf.
	ErrTaken = errors.New("this parcel is already on the shelf")
	// ErrUnknown means that a parcel isn't on the shelf.
	ErrUnknown = errors.New("this parcel isn't on the shelf")
)

// Shelf keeps its parcels in PostgreSQL. Open it with Open.
type Shelf struct {
	db *pgxpool.Pool
}

// Open creates the table if it is missing.
func Open(ctx context.Context, db *pgxpool.Pool) (*Shelf, error) {
	_, err := db.Exec(ctx, "CREATE TABLE IF NOT EXISTS shelf (number text PRIMARY KEY, customer text NOT NULL)")
	return &Shelf{db}, err
}

// Put puts parcels on the shelf, all for the same customer. If one of them is
// already there, it returns ErrTaken, and the shelf stays as it was.
func (s *Shelf) Put(ctx context.Context, customer string, numbers ...string) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		for _, number := range numbers {
			if _, err := tx.Exec(ctx, "INSERT INTO shelf (number, customer) VALUES ($1, $2) ON CONFLICT DO NOTHING", number, customer); err != nil {
				return err
			}
		}
		return nil
	})
	const duplicate = "23505" // the code of PostgreSQL
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == duplicate {
		return ErrTaken
	}
	return err
}

// Take removes a parcel from the shelf, and returns its customer. If it isn't
// there, it returns ErrUnknown.
func (s *Shelf) Take(ctx context.Context, number string) (string, error) {
	var customer string
	err := s.db.QueryRow(ctx, "DELETE FROM shelf WHERE number = $1 RETURNING customer", number).Scan(&customer)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUnknown
	}
	return customer, err
}

// Waiting returns the numbers of a customer's parcels in alphabetical order.
// A name can contain any character.
func (s *Shelf) Waiting(ctx context.Context, customer string) ([]string, error) {
	rows, _ := s.db.Query(ctx, "SELECT number FROM shelf WHERE customer = $1 ORDER BY number", customer)
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

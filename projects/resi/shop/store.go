package main

import (
	"context"
	_ "embed"
	"errors"
	"strings"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

// shipment is a parcel that the shop has sent.
type shipment struct {
	Number  string
	To      parcel.Address
	Grams   int
	Express bool
	Status  string
	Created time.Time
}

var errUnknown = errors.New("there is no such parcel")

// store keeps the shipments in PostgreSQL.
type store struct {
	db *pgxpool.Pool
}

// openStore connects to a database, and creates its tables if they are missing.
func openStore(ctx context.Context, address string) (*store, error) {
	db, err := pgxpool.New(ctx, address)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &store{db}, nil
}

func (s *store) Close() { s.db.Close() }

// Add saves a new shipment.
func (s *store) Add(ctx context.Context, p shipment) error {
	_, err := s.db.Exec(ctx, "INSERT INTO parcels (number, name, address, grams, express, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		p.Number, p.To.Name, strings.Join(p.To.Lines, "\n"), p.Grams, p.Express, p.Status, p.Created)
	return err
}

const columns = "number, name, address, grams, express, status, created_at"

// All returns all shipments, the newest first.
func (s *store) All(ctx context.Context) ([]shipment, error) {
	rows, _ := s.db.Query(ctx, "SELECT "+columns+" FROM parcels ORDER BY created_at DESC, number")
	return pgx.CollectRows(rows, readShipment) // It also returns the error of Query.
}

// Undelivered returns the shipments that haven't arrived yet, the oldest first.
func (s *store) Undelivered(ctx context.Context) ([]shipment, error) {
	rows, _ := s.db.Query(ctx, "SELECT "+columns+" FROM parcels WHERE status <> 'delivered' ORDER BY created_at, number")
	return pgx.CollectRows(rows, readShipment)
}

// Find returns a shipment, or errUnknown.
func (s *store) Find(ctx context.Context, number string) (shipment, error) {
	rows, _ := s.db.Query(ctx, "SELECT "+columns+" FROM parcels WHERE number = $1", number)
	p, err := pgx.CollectExactlyOneRow(rows, readShipment)
	if errors.Is(err, pgx.ErrNoRows) {
		return shipment{}, errUnknown
	}
	return p, err
}

func readShipment(row pgx.CollectableRow) (shipment, error) {
	var p shipment
	var address string
	err := row.Scan(&p.Number, &p.To.Name, &address, &p.Grams, &p.Express, &p.Status, &p.Created)
	p.To.Lines = strings.Split(address, "\n")
	return p, err
}

// Update saves what the courier says about a parcel. Events that are already
// there aren't saved again.
func (s *store) Update(ctx context.Context, p courier.Parcel) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx, "UPDATE parcels SET status = $1 WHERE number = $2", p.Status, p.Number)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return errUnknown
		}
		for _, e := range p.Events {
			_, err := tx.Exec(ctx, "INSERT INTO events (number, at, place, status) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING", p.Number, e.At, e.Place, e.Status)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// Events returns what happened to a parcel, the oldest first.
func (s *store) Events(ctx context.Context, number string) ([]courier.Event, error) {
	rows, _ := s.db.Query(ctx, "SELECT at, place, status FROM events WHERE number = $1 ORDER BY at", number)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[courier.Event])
}

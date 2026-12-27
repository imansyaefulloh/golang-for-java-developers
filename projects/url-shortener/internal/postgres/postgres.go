// Package postgres keeps links in a PostgreSQL database.
package postgres

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/url-shortener/internal/link"
)

//go:embed schema.sql
var schema string

type Store struct {
	pool *pgxpool.Pool
}

// Open connects to the database and creates the table if it is missing.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("reading the database settings: %w", err)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("creating the table: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close waits for running queries and closes all connections.
func (s *Store) Close() { s.pool.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func (s *Store) Add(ctx context.Context, code, url string) (link.Link, error) {
	l, err := s.one(ctx, `
		INSERT INTO links (code, url) VALUES ($1, $2)
		ON CONFLICT (code) DO NOTHING
		RETURNING code, url, created_at, visits`, code, url)
	if errors.Is(err, link.ErrNotFound) { // No new row, so the code exists.
		return link.Link{}, link.ErrCodeTaken
	}
	return l, err
}

func (s *Store) Get(ctx context.Context, code string) (link.Link, error) {
	return s.one(ctx, `
		SELECT code, url, created_at, visits FROM links
		WHERE code = $1`, code)
}

func (s *Store) Visit(ctx context.Context, code string) (link.Link, error) {
	return s.one(ctx, `
		UPDATE links SET visits = visits + 1
		WHERE code = $1
		RETURNING code, url, created_at, visits`, code)
}

// one runs a query that returns one link or nothing.
func (s *Store) one(ctx context.Context, sql string, args ...any) (link.Link, error) {
	var l link.Link
	err := s.pool.QueryRow(ctx, sql, args...).Scan(&l.Code, &l.URL, &l.CreatedAt, &l.Visits)
	if errors.Is(err, pgx.ErrNoRows) {
		return link.Link{}, link.ErrNotFound
	}
	return l, err
}

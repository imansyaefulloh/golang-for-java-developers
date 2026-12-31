package models

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// LocalDatabase is the address of the database in compose.yaml.
const LocalDatabase = "postgres://pigura:pigura@localhost:5432/pigura"

//go:embed schema.sql
var schema string

// Open connects to the database, and creates the tables that are missing.
func Open(ctx context.Context, address string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("read the address of the database: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to the database: %w", err)
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create the tables: %w", err)
	}
	return db, nil
}

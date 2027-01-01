package models

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"example.com/pigura/migrations"
)

// LocalDatabase is the address of the database in compose.yaml.
const LocalDatabase = "postgres://pigura:pigura@localhost:5432/pigura"

// Open connects to the database, and brings its tables up to date.
func Open(ctx context.Context, address string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("read the address of the database: %w", err)
	}
	if err := ping(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to the database: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("change the tables: %w", err)
	}
	return db, nil
}

func ping(ctx context.Context, db *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.Ping(ctx)
}

// migrate runs the migrations that this database hasn't seen yet.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	conn := stdlib.OpenDBFromPool(db) // goose needs the interface of the standard library.
	defer conn.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files)
	if err != nil {
		return err
	}
	done, err := provider.Up(ctx)
	for _, result := range done {
		log.Print("migration ", result)
	}
	return err
}

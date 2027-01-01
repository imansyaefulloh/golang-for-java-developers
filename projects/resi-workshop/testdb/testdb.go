// Package testdb gives each test an empty place in a real database.
package testdb

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New returns a connection to an empty schema, which disappears after the test.
// The address of the database comes from TEST_DATABASE_URL.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	config, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL must be the address of a database, as in chapter 35")
	}
	if err != nil {
		t.Fatal(err)
	}
	schema := "hunt_" + strings.ToLower(rand.Text())
	execute(t, config.ConnConfig, "CREATE SCHEMA "+schema)
	t.Cleanup(func() { execute(t, config.ConnConfig, "DROP SCHEMA "+schema+" CASCADE") })

	config = config.Copy()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func execute(t testing.TB, config *pgx.ConnConfig, sql string) {
	t.Helper()
	ctx := context.Background() // t.Context() has already ended during the cleanup.
	db, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	if _, err := db.Exec(ctx, sql); err != nil {
		t.Error(err)
	}
}

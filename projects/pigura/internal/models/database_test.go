package models

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"example.com/pigura/internal/testdb"
	"example.com/pigura/migrations"
)

// openTest connects to an empty database.
func openTest(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db, err := Open(t.Context(), testdb.Address(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestOpenTwice(t *testing.T) {
	address := testdb.Address(t)
	for range 2 { // The second time, the tables already exist.
		db, err := Open(t.Context(), address)
		if err != nil {
			t.Fatal(err)
		}
		db.Close()
	}
}

func TestMigrationsGoUpAndDown(t *testing.T) {
	conn := stdlib.OpenDBFromPool(openTest(t))
	defer conn.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 0); err != nil {
		t.Errorf("down: %v", err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Errorf("up again: %v", err)
	}
}

func TestOpenFails(t *testing.T) {
	tests := map[string]string{
		"not an address":                       "read the address of the database",
		"postgres://nobody@127.0.0.1:1/pigura": "connect to the database",
	}
	for address, want := range tests {
		db, err := Open(t.Context(), address)
		if err == nil {
			db.Close()
			t.Errorf("%s: no error", address)
		} else if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %q doesn't contain %q", address, err, want)
		}
	}
}

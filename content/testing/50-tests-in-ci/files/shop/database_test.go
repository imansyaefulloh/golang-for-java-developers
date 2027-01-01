package main

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// testDatabase returns the address of an empty database, which disappears after
// the test. Each test gets its own, so they can run in parallel.
func testDatabase(t *testing.T) string {
	t.Helper()
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is missing. In CI, no test may be skipped for that")
		}
		t.Skip("TEST_DATABASE_URL is the address of a database for this test")
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}

	// A schema is like a folder for tables. The ones of other programs are safe.
	name := "test_" + strings.ToLower(rand.Text())
	execute(t, address, "CREATE SCHEMA "+name)
	t.Cleanup(func() { execute(t, address, "DROP SCHEMA "+name+" CASCADE") })

	query := u.Query()
	query.Set("search_path", name)
	u.RawQuery = query.Encode()
	return u.String()
}

// execute runs SQL with a connection of its own.
func execute(t *testing.T, address, sql string) {
	t.Helper()
	ctx := context.Background() // t.Context() has already ended during the cleanup.
	db, err := pgx.Connect(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	if _, err := db.Exec(ctx, sql); err != nil {
		t.Error(err)
	}
}

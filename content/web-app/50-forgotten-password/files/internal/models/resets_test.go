package models

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// age makes everything in password_resets older.
func age(t *testing.T, db *pgxpool.Pool, interval string) {
	t.Helper()
	if _, err := db.Exec(t.Context(), "UPDATE password_resets SET expires_at = expires_at - $1::text::interval", interval); err != nil {
		t.Fatal(err)
	}
}

func TestCreateReset(t *testing.T) {
	db := openTest(t)
	resets := Resets{db}
	if _, err := (Users{db}).Create(t.Context(), "dewi@mail.example", "correct horse"); err != nil {
		t.Fatal(err)
	}
	for _, unknown := range []string{"nobody@mail.example", "dewi\x00@mail.example", "dewi\xff@mail.example"} {
		if _, err := resets.Create(t.Context(), unknown); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q: error %v", unknown, err)
		}
	}
	first, err := resets.Create(t.Context(), "dewi@mail.example")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resets.Create(t.Context(), "dewi@mail.example"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a second one at once: error %v", err)
	}
	age(t, db, "2 minutes")
	second, err := resets.Create(t.Context(), "dewi@mail.example")
	if err != nil {
		t.Fatalf("a second one after two minutes: %v", err)
	}
	var n int
	var stored []byte
	if err := db.QueryRow(t.Context(), "SELECT count(*) OVER (), token_hash FROM password_resets").Scan(&n, &stored); err != nil {
		t.Fatal(err)
	}
	if n != 1 || first == second || !bytes.Equal(stored, hashToken(second)) {
		t.Errorf("%d rows with %x", n, stored)
	}
	db.Close()
	if _, err := resets.Create(t.Context(), "dewi@mail.example"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("without a database: error %v", err)
	}
}

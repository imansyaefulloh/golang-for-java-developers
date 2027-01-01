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

func TestChangePassword(t *testing.T) {
	db := openTest(t)
	users, sessions, resets := Users{db}, Sessions{db}, Resets{db}
	dewi, err := users.Create(t.Context(), "dewi@mail.example", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	budi, err := users.Create(t.Context(), "budi@mail.example", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	stolen, err := sessions.Create(t.Context(), dewi.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := sessions.Create(t.Context(), budi.ID)
	if err != nil {
		t.Fatal(err)
	}
	// A thief may have connected an account, to come back later.
	if err := (Connections{db}).Save(t.Context(), dewi.ID, "Practice", "666", "thief"); err != nil {
		t.Fatal(err)
	}
	token, err := resets.Create(t.Context(), "dewi@mail.example")
	if err != nil {
		t.Fatal(err)
	}
	works := func(password string) bool {
		_, err := users.Authenticate(t.Context(), "dewi@mail.example", password)
		return err == nil
	}

	if err := resets.ChangePassword(t.Context(), "wrong", "battery staple"); !errors.Is(err, ErrNotFound) || !works("correct horse") {
		t.Errorf("wrong token: error %v", err)
	}
	// If a later step fails, the token must still work.
	if _, err := db.Exec(t.Context(), "ALTER TABLE sessions RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	if err := resets.ChangePassword(t.Context(), token, "battery staple"); err == nil || !works("correct horse") {
		t.Errorf("without the sessions: error %v", err)
	}
	if _, err := db.Exec(t.Context(), "ALTER TABLE gone RENAME TO sessions"); err != nil {
		t.Fatal(err)
	}

	if err := resets.ChangePassword(t.Context(), token, "battery staple"); err != nil || !works("battery staple") || works("correct horse") {
		t.Errorf("right token: error %v", err)
	}
	if _, err := sessions.User(t.Context(), stolen); !errors.Is(err, ErrNotFound) {
		t.Errorf("the old session: error %v", err)
	}
	if _, err := (Connections{db}).User(t.Context(), "Practice", "666"); !errors.Is(err, ErrNotFound) {
		t.Errorf("the account of the thief: error %v", err)
	}
	if _, err := sessions.User(t.Context(), other); err != nil {
		t.Errorf("the session of somebody else: %v", err)
	}
	if err := resets.ChangePassword(t.Context(), token, "third password"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a used token: error %v", err)
	}

	late, err := resets.Create(t.Context(), "dewi@mail.example")
	if err != nil {
		t.Fatal(err)
	}
	age(t, db, "1 hour")
	if err := resets.ChangePassword(t.Context(), late, "third password"); !errors.Is(err, ErrNotFound) || !works("battery staple") {
		t.Errorf("after an hour: error %v", err)
	}
}

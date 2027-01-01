package models

import (
	"bytes"
	"errors"
	"testing"
)

func TestSessions(t *testing.T) {
	db := openTest(t)
	sessions := Sessions{db}
	dewi, err := Users{db}.Create(t.Context(), "dewi@mail.example", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	token, err := sessions.Create(t.Context(), dewi.ID)
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err := db.QueryRow(t.Context(), "SELECT token_hash FROM sessions").Scan(&stored); err != nil || bytes.Contains(stored, []byte(token)) {
		t.Errorf("the database contains %q, with error %v", stored, err)
	}
	expect := func(when, token string, want User, wantErr error) {
		t.Helper()
		if got, err := sessions.User(t.Context(), token); got != want || !errors.Is(err, wantErr) {
			t.Errorf("%s: got %+v and error %v", when, got, err)
		}
	}
	expect("right token", token, dewi, nil)
	expect("no token", "", User{}, ErrNotFound)
	expect("the hash as a token", string(stored), User{}, ErrNotFound)

	if _, err := db.Exec(t.Context(), "UPDATE sessions SET expires_at = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	expect("after its end", token, User{}, ErrNotFound)

	second, err := sessions.Create(t.Context(), dewi.ID)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(t.Context(), "SELECT count(*) FROM sessions").Scan(&n); err != nil || n != 1 {
		t.Errorf("%d sessions and error %v, want only the new one", n, err)
	}
	if _, err := db.Exec(t.Context(), "DELETE FROM users"); err != nil {
		t.Fatal(err)
	}
	expect("after deleting the user", second, User{}, ErrNotFound)

	if _, err := sessions.Create(t.Context(), dewi.ID); err == nil {
		t.Error("a session without a user: no error")
	}
	db.Close()
	if _, err := sessions.User(t.Context(), second); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("without a database: error %v", err)
	}
	if _, err := sessions.Create(t.Context(), dewi.ID); err == nil {
		t.Error("without a database: no error")
	}
}

func TestDeleteSession(t *testing.T) {
	db := openTest(t)
	sessions := Sessions{db}
	dewi, err := Users{db}.Create(t.Context(), "dewi@mail.example", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	phone, err := sessions.Create(t.Context(), dewi.ID)
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := sessions.Create(t.Context(), dewi.ID)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // The second time, it is already gone.
		if err := sessions.Delete(t.Context(), phone); err != nil {
			t.Error(err)
		}
	}
	if _, err := sessions.User(t.Context(), phone); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted session: error %v", err)
	}
	if user, err := sessions.User(t.Context(), laptop); user != dewi || err != nil {
		t.Errorf("other session: got %+v and error %v", user, err)
	}
	if err := sessions.DeleteAll(t.Context(), dewi.ID+1); err != nil {
		t.Error(err)
	}
	if _, err := sessions.User(t.Context(), laptop); err != nil {
		t.Errorf("after deleting the sessions of somebody else: %v", err)
	}
	if err := sessions.DeleteAll(t.Context(), dewi.ID); err != nil {
		t.Error(err)
	}
	if _, err := sessions.User(t.Context(), laptop); !errors.Is(err, ErrNotFound) {
		t.Errorf("after deleting all sessions: error %v", err)
	}
	db.Close()
	if err := sessions.Delete(t.Context(), laptop); err == nil {
		t.Error("Delete without a database: no error")
	}
	if err := sessions.DeleteAll(t.Context(), dewi.ID); err == nil {
		t.Error("DeleteAll without a database: no error")
	}
}

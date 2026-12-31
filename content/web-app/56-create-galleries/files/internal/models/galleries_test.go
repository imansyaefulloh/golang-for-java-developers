package models

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newUser stores a user who can't sign in. That's faster than hashing a password.
func newUser(t *testing.T, db *pgxpool.Pool, email string) User {
	t.Helper()
	user := User{Email: email}
	err := db.QueryRow(t.Context(), "INSERT INTO users (email, password_hash) VALUES ($1, '') RETURNING id", email).Scan(&user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestCreateGallery(t *testing.T) {
	db := openTest(t)
	galleries, dewi := Galleries{db}, newUser(t, db, "dewi@mail.example")
	created, err := galleries.Create(t.Context(), dewi.ID, "A day at the sea")
	if err != nil {
		t.Fatal(err)
	}
	if created.UserID != dewi.ID || created.Title != "A day at the sea" || created.Published || time.Since(created.CreatedAt) > time.Minute {
		t.Errorf("created %+v", created)
	}
	if found, err := galleries.Find(t.Context(), created.ID); err != nil || !found.CreatedAt.Equal(created.CreatedAt) || found.Title != created.Title {
		t.Errorf("found %+v and error %v", found, err)
	}
	if _, err := galleries.Find(t.Context(), created.ID+1); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown gallery: error %v", err)
	}
}

func TestDatabaseRefusesGalleries(t *testing.T) {
	db := openTest(t)
	galleries, dewi := Galleries{db}, newUser(t, db, "dewi@mail.example")
	for name, tt := range map[string]struct {
		userID int64
		title  string
	}{
		"no title":     {dewi.ID, ""},
		"long title":   {dewi.ID, strings.Repeat("é", 101)},
		"unknown user": {dewi.ID + 1, "Birthday"},
	} {
		if _, err := galleries.Create(t.Context(), tt.userID, tt.title); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := galleries.Create(t.Context(), dewi.ID, strings.Repeat("é", 100)); err != nil {
		t.Errorf("100 letters: %v", err)
	}
}

func TestTitleProblem(t *testing.T) {
	for title, ok := range map[string]bool{
		"A day at the sea":       true,
		strings.Repeat("é", 100): true,
		strings.Repeat("é", 101): false,
		"":                       false,
		"two\nlines":             false,
		"zero\x00":               false,
		"\xff":                   false,
	} {
		if problem := TitleProblem(title); (problem == "") != ok {
			t.Errorf("%q: problem %q", title, problem)
		}
	}
}

func TestUpdateGallery(t *testing.T) {
	db := openTest(t)
	galleries, dewi := Galleries{db}, newUser(t, db, "dewi@mail.example")
	g, err := galleries.Create(t.Context(), dewi.ID, "A day at the sea")
	if err != nil {
		t.Fatal(err)
	}
	other, err := galleries.Create(t.Context(), dewi.ID, "Birthday")
	if err != nil {
		t.Fatal(err)
	}
	g.Title = "A week at the sea"
	if err := galleries.Update(t.Context(), g); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int64]string{g.ID: "A week at the sea", other.ID: "Birthday"} {
		if found, err := galleries.Find(t.Context(), id); found.Title != want || err != nil {
			t.Errorf("found %+v and error %v, want %s", found, err, want)
		}
	}
	if err := galleries.Update(t.Context(), Gallery{ID: 99, Title: "Nobody's"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown gallery: error %v", err)
	}
}

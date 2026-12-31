package models

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCreate(t *testing.T) {
	users := Users{openTest(t)}
	tests := []struct {
		name, email string
		ok          bool
	}{
		{"new", "dewi@mail.example", true},
		{"the same again", "dewi@mail.example", false},
		{"capital letters", "Dewi@mail.example", false},
		{"an apostrophe", "o'brien@mail.example", true},
		{"SQL", "x'); delete from users; --", true},
	}
	want := 0
	for _, tt := range tests {
		_, err := users.Create(t.Context(), tt.email, "correct horse")
		if (err == nil) != tt.ok {
			t.Errorf("%s: error %v", tt.name, err)
		}
		if tt.ok {
			want++
		}
		if all, err := users.All(t.Context()); len(all) != want || err != nil {
			t.Errorf("%s: %d users and error %v, want %d", tt.name, len(all), err, want)
		}
	}
}

func TestReadUsers(t *testing.T) {
	users := Users{openTest(t)}
	for _, email := range []string{"dewi@mail.example", "budi@mail.example"} {
		if _, err := users.Create(t.Context(), email, "correct horse"); err != nil {
			t.Fatal(err)
		}
	}
	dewi, err := users.ByEmail(t.Context(), "dewi@mail.example")
	if err != nil || dewi.ID == 0 || dewi.Email != "dewi@mail.example" || time.Since(dewi.CreatedAt).Abs() > time.Hour {
		t.Errorf("ByEmail returned %+v and error %v", dewi, err)
	}
	if _, err := users.ByEmail(t.Context(), "nobody@mail.example"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error %v, want ErrNotFound", err)
	}
	all, err := users.All(t.Context())
	if err != nil || len(all) != 2 || all[0].Email != "budi@mail.example" || all[1] != dewi {
		t.Errorf("All returned %+v and error %v", all, err)
	}
}

func TestClosedDatabase(t *testing.T) {
	users := Users{openTest(t)}
	users.DB.Close()
	if _, err := users.ByEmail(t.Context(), "dewi@mail.example"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("ByEmail returned error %v", err)
	}
	if _, err := users.All(t.Context()); err == nil {
		t.Error("All returned no error")
	}
}

func TestCreateStoresOnlyAHash(t *testing.T) {
	users := Users{openTest(t)}
	const password = "correct horse"
	created, err := users.Create(t.Context(), "dewi@mail.example", password)
	if err != nil {
		t.Fatal(err)
	}
	if found, err := users.ByEmail(t.Context(), "dewi@mail.example"); found != created || err != nil {
		t.Errorf("created %+v, but found %+v and error %v", created, found, err)
	}
	var hash string
	if err := users.DB.QueryRow(t.Context(), "SELECT password_hash FROM users").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if ok, err := CheckPassword(hash, password); !ok || err != nil {
		t.Errorf("the stored hash is %q, with error %v", hash, err)
	}
	if _, err := users.Create(t.Context(), "budi@mail.example", strings.Repeat("a", 73)); err == nil {
		t.Error("a password that is too long: no error")
	}
}

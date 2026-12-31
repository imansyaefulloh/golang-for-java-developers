package models

import (
	"errors"
	"testing"
)

func TestConnections(t *testing.T) {
	db := openTest(t)
	c := Connections{db}
	dewi, budi := newUser(t, db, "dewi@mail.example").ID, newUser(t, db, "budi@mail.example").ID
	name := func(userID int64) string {
		t.Helper()
		name, err := c.Name(t.Context(), userID, "Practice")
		if err != nil {
			t.Fatal(err)
		}
		return name
	}

	if got := name(dewi); got != "" {
		t.Errorf("before: %q", got)
	}
	if err := c.Save(t.Context(), dewi, "Practice", "501", "dewi"); err != nil || name(dewi) != "dewi" {
		t.Errorf("connect: name %q, error %v", name(dewi), err)
	}
	if user, err := c.User(t.Context(), "Practice", "501"); err != nil || user.ID != dewi || user.Email != "dewi@mail.example" {
		t.Errorf("whose account is it: got %+v and error %v", user, err)
	}
	for _, unknown := range [][2]string{{"Practice", "502"}, {"GitHub", "501"}} {
		if _, err := c.User(t.Context(), unknown[0], unknown[1]); !errors.Is(err, ErrNotFound) {
			t.Errorf("%v: error %v", unknown, err)
		}
	}
	if err := c.Save(t.Context(), budi, "Practice", "501", "dewi"); !errors.Is(err, ErrConnected) || name(budi) != "" {
		t.Errorf("the account of somebody else: name %q, error %v", name(budi), err)
	}
	if err := c.Save(t.Context(), dewi, "Practice", "503", "dewi-2"); err != nil || name(dewi) != "dewi-2" {
		t.Errorf("another account: name %q, error %v", name(dewi), err)
	}
	if err := c.Save(t.Context(), budi, "Practice", "501", "dewi"); err != nil {
		t.Errorf("an account that is free again: %v", err)
	}
	if err := c.Delete(t.Context(), dewi, "Practice"); err != nil || name(dewi) != "" || name(budi) != "dewi" {
		t.Errorf("disconnect: names %q and %q, error %v", name(dewi), name(budi), err)
	}

	db.Close()
	if err := c.Save(t.Context(), dewi, "Practice", "501", "dewi"); err == nil || errors.Is(err, ErrConnected) {
		t.Errorf("without a database: error %v", err)
	}
	if _, err := c.User(t.Context(), "Practice", "501"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("find a user without a database: error %v", err)
	}
	if _, err := c.Name(t.Context(), dewi, "Practice"); err == nil {
		t.Error("find without a database: no error")
	}
	if err := c.Delete(t.Context(), dewi, "Practice"); err == nil {
		t.Error("delete without a database: no error")
	}
}

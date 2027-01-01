package shelf

import (
	"errors"
	"slices"
	"testing"

	"resi-workshop/testdb"
)

func open(t *testing.T) *Shelf {
	t.Helper()
	s, err := Open(t.Context(), testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// waiting fails the test if the customer's parcels aren't these.
func (s *Shelf) waiting(t *testing.T, customer string, want ...string) {
	t.Helper()
	got, err := s.Waiting(t.Context(), customer)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%s waits for %q, error %v, want %q", customer, got, err, want)
	}
}

func TestShelf(t *testing.T) {
	t.Parallel()
	s := open(t)
	if err := errors.Join(s.Put(t.Context(), "Ni'mah", "b", "a"), s.Put(t.Context(), "Budi", "c")); err != nil {
		t.Fatal(err)
	}
	s.waiting(t, "Ni'mah", "a", "b")
	s.waiting(t, "Budi", "c")
	s.waiting(t, "Sari")

	customer, err := s.Take(t.Context(), "a")
	if err != nil || customer != "Ni'mah" {
		t.Errorf("a belongs to %q, error %v, want Ni'mah", customer, err)
	}
	s.waiting(t, "Ni'mah", "b")
	if _, err := s.Take(t.Context(), "a"); !errors.Is(err, ErrUnknown) {
		t.Errorf("a again: error %v, want %v", err, ErrUnknown)
	}
}

func TestPutAllOrNothing(t *testing.T) {
	t.Parallel()
	s := open(t)
	if err := s.Put(t.Context(), "Budi", "c"); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(t.Context(), "Sari", "a", "b", "c"); !errors.Is(err, ErrTaken) {
		t.Errorf("error %v, want %v", err, ErrTaken)
	}
	s.waiting(t, "Sari")
	s.waiting(t, "Budi", "c")
}

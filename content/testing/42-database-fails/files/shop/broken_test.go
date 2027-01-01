package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// brokenStore can't save anything. It has no other methods, so a test that
// needs one of them panics.
type brokenStore struct {
	storage
}

func (brokenStore) Add(context.Context, shipment) error {
	return errors.New("the disk is full")
}

func TestParcelThatIsNotSaved(t *testing.T) {
	t.Parallel()
	w := newAppWith(t, brokenStore{}).visit("POST", "/parcels", form)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want %d", w.Code, http.StatusInternalServerError)
	}
	// The courier has the parcel, so somebody must write down its number.
	if !strings.Contains(w.Body.String(), "RSI123456782") {
		t.Errorf("the page doesn't say the number:\n%s", w.Body)
	}
	if strings.Contains(w.Body.String(), "disk") {
		t.Errorf("the page shows the error of the database:\n%s", w.Body)
	}
}

// patientStore fails if nobody waits for it any more, as a database does.
type patientStore struct {
	storage
	added bool
}

func (s *patientStore) Add(ctx context.Context, _ shipment) error {
	s.added = ctx.Err() == nil
	return ctx.Err()
}

func TestVisitorLeavesEarly(t *testing.T) {
	t.Parallel()
	s := &patientStore{}
	a := newAppWith(t, s)
	ctx, leave := context.WithCancel(t.Context())
	a.client = &http.Client{Transport: answerThen{a.client.Transport, leave}}

	a.visitWith(ctx, "POST", "/parcels", form)
	if !s.added {
		t.Error("the courier has the parcel, but the shop didn't save it")
	}
}

// answerThen calls a function after each answer of the courier.
type answerThen struct {
	http.RoundTripper
	then func()
}

func (a answerThen) RoundTrip(r *http.Request) (*http.Response, error) {
	defer a.then()
	return a.RoundTripper.RoundTrip(r)
}
